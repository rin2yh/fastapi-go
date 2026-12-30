//go:build !arm64 && !amd64

package p119

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p118"
	"unsafe"
)

func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Z, c, aa, r, s, y, t, ab, ac, f, n, ad, ae, af, o int32
	var z, d, ag, A, ah, B, ai, p, aj, ak, al, C, D, am, b, an int32
	var E, ao, ap, aq, ar, g, u, F, G, as, H, at, au, av, aw, ax int32
	var I, ay, J, az, h, aA, v, aB, K, aC, aD, aE, i, w, L, N int32
	var aF, O, aG, aH, aI, aJ, aK, P, aL, Q, aM, j, aN, R, S, aO int32
	var aP, aQ, e, T, U, aR, aS, k, V, l, W, X, Y, q int32
	var aT int64
	_, _ = af, al
	x = 0
	Z = m.G0
	c = Z - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = x
	aa = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aT
	if l3 == x {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 43858
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 98896
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, p+98279, c)
	a = m.M
b:
	Y = m.G1
	Fn393(m, Y+43839, 3196, Y+1936)
	a = m.M
	q = 0
f:
	m.G0 = c + 80
	return q
k:
	if b == 0 {
		goto g
	}
	an = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	if b == E {
		e = 1
		goto a
	}
	ao = m.G5
	if b == ao {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = m.G17
	if ap != aq {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ar != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = g & 32
	F = int32(uint32(g)>>2) & 7
	if F == 1 {
		goto s
	}
	if F != 2 {
		goto t
	}
	if u == 0 {
		goto u
	}
	if g&64 != 0 {
		goto v
	}
	G = 28
w:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b+G))))
	h = as
c:
	if h != 110 {
		goto h
	}
	e = 1
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	aR = m.G30
	aS = m.G31
	if e != 0 {
		goto x
	}
	k = aR
y:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		l = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	l = k
m:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		q = l
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		q = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = l
	goto f
z:
	am = m.Env.PyObject_GetAttr(m, d, A)
	a = m.M
	b = am
	goto k
A:
	if f == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	ag = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if B == 0 {
		goto z
	}
	ai = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	b = ai
	goto k
i:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		d = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	d = o
	goto d
j:
	t = 0
	ab = m.G1
	ac = Fn529(m, l3, l1+l2<<2, c+64, t, c+76, l2, r, ab+43858, t)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ac < t {
		goto A
	}
	if l2 != 0 {
		d = f
		goto d
	}
	if f != 0 {
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n + 43858
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = n + 98896
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+98279, c+32)
	a = m.M
	goto b
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = s
	goto j
q:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[3])))
	aQ = m.G5
	e = base.B2i32(aP == aQ)
	goto a
g:
	Fn373(m, b)
	a = m.M
	S = m.G1
	Fn393(m, S+43839, 3198, S+1936)
	a = m.M
	l = 0
	goto m
h:
	aB = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[3])))
	if b == K {
		e = 1
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = m.G17
	if aC != aD {
		goto C
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aE != 1 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = i & 32
	L = int32(uint32(i)>>2) & 7
	if L == 1 {
		goto D
	}
	if L != 2 {
		goto E
	}
	if w == 0 {
		goto F
	}
	if i&64 != 0 {
		goto G
	}
	N = 28
H:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b+N))))
	j = aF
e:
	if j != 78 {
		goto n
	}
	e = 1
	goto a
r:
	aA = m.Env.PyObject_RichCompare(m, b, E, int32(2))
	a = m.M
	v = Fn428(m, aA)
	a = m.M
	if v < 0 {
		goto g
	}
	if v != 0 {
		e = v
		goto a
	}
	goto h
t:
	if u == 0 {
		goto I
	}
	if g&64 != 0 {
		goto J
	}
	I = 28
K:
	J = b + I
L:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	h = az
	goto c
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	h = ax
	goto c
s:
	if u == 0 {
		goto M
	}
	if g&64 != 0 {
		goto N
	}
	H = 28
O:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+H))))
	h = at
	goto c
v:
	G = 20
	goto w
M:
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	h = av
	goto c
N:
	H = 20
	goto O
I:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = ay
	goto L
J:
	I = 20
	goto K
C:
	aN = m.Env.PyObject_RichCompare(m, b, K, int32(2))
	a = m.M
	R = Fn428(m, aN)
	a = m.M
	if 0 <= R {
		e = R
		goto a
	}
	goto g
n:
	e = 0
	goto a
E:
	if w == 0 {
		goto P
	}
	if i&64 != 0 {
		goto Q
	}
	P = 28
R:
	Q = b + P
S:
	aM = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = aM
	goto e
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	j = aK
	goto e
D:
	if w == 0 {
		goto T
	}
	if i&64 != 0 {
		goto U
	}
	O = 28
V:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	j = aG
	goto e
G:
	N = 20
	goto H
T:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	j = aI
	goto e
U:
	O = 20
	goto V
P:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Q = aL
	goto S
Q:
	P = 20
	goto R
x:
	k = aS
	goto y
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, B, ai, k, C, r, D, s, E, t, aj, ak, u, F, v int32
	var G, l, al, am, an, w, ao, ap, H, x, y, I, aq, J, K, z int32
	var f, g, ar, as, at, au, L, av, N, h, c, aw, O, ax, ay, d int32
	var P, az, Q, aA, R, aB, aC, S, T, U, V, W, aD, n, A, X int32
	var e, Y, Z, aa, ab, i, o, aE, aF, aG, p, ac, ad, q, ae, af int32
	var ag, j int32
	var aH int64
	_, _ = an, aG
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aH = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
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
	C = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 53697
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn393(m, ag+53678, 4156, ag+1936)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 53697
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+98279, b+32)
	a = m.M
	goto b
p:
	i = f + 2
	goto a
q:
	i = f + 3
	goto a
e:
	av = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[6])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if O == 0 {
		goto r
	}
	ax = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = ax
s:
	if d != 0 {
		goto t
	}
	P = m.G1
	Fn393(m, P+53678, 4171, P+1936)
	a = m.M
	e = 0
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h == 0 {
		j = e
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = e
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = e
	goto d
k:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto u
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
v:
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if aq == 0 {
		i = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto v
	}
	z = J
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
w:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar == 0 {
		i = f
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if as != 0 {
		goto x
	}
	i = f + 1
	goto a
m:
	w = 0
	ao = m.G1
	ap = Fn529(m, l3, C, b+56, w, b+72, l2, k, ao+53697, w)
	a = m.M
	if ap < w {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	aj = m.G1
	ak = Fn529(m, l3, C, b+56, t, b+72, l2, k, aj+53697, t)
	a = m.M
	if ak < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
x:
	at = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if at == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if au == 0 {
		goto q
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto w
	}
	goto e
r:
	ay = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = ay
	goto s
t:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[6])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if R == 0 {
		goto C
	}
	aB = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, h)
	a = m.M
	S = aB
D:
	T = 0
	if S < T {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U <= 1073741823 {
		goto F
	}
	e = d
	goto f
C:
	aC = m.Env.PyObject_SetAttr(m, c, Q, h)
	a = m.M
	S = aC
	goto D
l:
	if 1073741823 < A {
		e = n
		goto f
	}
	X = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		e = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = n
	goto f
E:
	W = m.G1
	Fn393(m, W+53678, 4172, W+1936)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	n = T
	A = aD
	goto l
F:
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	n = d
	A = V
	goto l
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, C, ah, j, D, r, E, s, F, t, ai, aj, u, G, v int32
	var H, k, ak, al, am, w, an, ao, I, x, y, J, ap, K, L, z int32
	var f, g, aq, ar, as, at, N, h, d, O, au, av, c, P, Q, aw int32
	var ax, R, S, T, A, l, B, U, V, W, e, X, Y, Z, aa, i int32
	var n, ay, az, aA, o, ab, ac, p, ad, ae, af, q int32
	var aB int64
	_, _ = am, aA
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aB = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 2505
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+98279, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	af = m.G1
	Fn393(m, af+2486, 4252, af+1936)
	a = m.M
	q = 0
h:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 2505
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+98279, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G17
	if aw != ax {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= 1073741823 {
		goto v
	}
	e = c
f:
	if h == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		q = e
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		q = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = e
	goto h
m:
	I = (2 - l2) & 3
	if I == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	J = I
x:
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if ap == 0 {
		i = x
		goto a
	}
	K = x + 1
	L = J + -1
	if L != 0 {
		x = K
		y = y + 4
		J = L
		goto x
	}
	z = K
w:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = z
	g = b + 72 + z<<2
y:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if aq == 0 {
		i = f
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ar != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	w = 0
	an = m.G1
	ao = Fn529(m, l3, D, b+56, w, b+72, l2, j, an+2505, w)
	a = m.M
	if ao < w {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto d
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ai = m.G1
	aj = Fn529(m, l3, D, b+56, t, b+72, l2, j, ai+2505, t)
	a = m.M
	if aj < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto k
z:
	as = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if at == 0 {
		goto s
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto y
	}
	goto d
e:
	W = m.G1
	Fn393(m, W+2486, 4253, W+1936)
	a = m.M
	e = 0
	goto f
E:
	if 1073741823 < A {
		goto e
	}
	V = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
n:
	if 1073741823 < B {
		e = l
		goto f
	}
	U = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
	goto f
u:
	T = m.Env.PyObject_Str(m, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if T == 0 {
		goto E
	}
	l = T
	B = A
	goto n
v:
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	l = c
	B = S
	goto n
}
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, ar, b, d, as, at, D, au, av, aw, E, F, ax, ay, az, o int32
	var aA, G, H, I, aB, c, w, k, J, aC, aD, aE, K, aF, aG, aH int32
	var aI, x, p, L, N, aJ, aK, O, aL, aM, aN, e, P, aO, aP, h int32
	var y, Q, R, S, aQ, aR, aS, aT, aU, aV, aW, aX, T, U, aY, g int32
	var V, W, X, Y, Z, l, aZ, aa, ab, z, a0, ac, a1, a2, n, a3 int32
	var ad, ae, af, ag, ah, q, ai, aj, a4, a5, a6, a7, a8, r, i, j int32
	var s, t, ak, al, f, u, am, an, A, a9, ao, v, B int32
	var ba, bb, ap, aq int64
	var bc float64
	_, _, _ = az, aN, a8
	C = 0
	ar = m.G0
	b = ar - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto s
	case 1:
		goto t
	default:
		B = C
	}
j:
	m.G0 = b + 48
	return B
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn434(m, l0)
	a = m.M
	B = v
	goto j
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if u == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	A = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a9 == A {
		v = A
		goto d
	}
	ao = m.G1
	Fn800(m)
	a = m.M
	Fn393(m, ao+29334, f, ao+1936)
	a = m.M
	v = A
	goto d
k:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		f = s
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = s
	goto a
b:
	if j == 0 {
		f = i
		goto a
	}
	s = i
	t = j
	goto k
e:
	i = 6463
	j = r
	goto b
l:
	k = m.T0[w].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k != 0 {
		goto u
	}
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto m
	}
	aC = m.G22
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn445(m, J, aD)
	a = m.M
	if aE != 0 {
		goto v
	}
	i = 6464
	j = c
	goto b
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = I
	if l2 == I {
		r = H
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = H
	w = aB
	goto l
s:
	at = m.G5
	if l2 == at {
		goto w
	}
	D = 6463
	if l2 == 0 {
		f = D
		goto a
	}
	au = m.G1
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+30419)
	a = m.M
	f = D
	goto a
w:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = F + 91938
		ax = m.G27
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+11032, b)
		a = m.M
		f = 6464
		goto a
	}
	o = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if o == 0 {
		f = 6464
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	if G != 0 {
		c = o
		w = G
		goto l
	}
	s = 6464
	t = o
	goto k
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if z == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if a0 == 0 {
		goto o
	}
	ac = 6463
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = m.G5
	n = m.Env.PySlice_New(m, a1, l, a2)
	a = m.M
	if n == 0 {
		i = ac
		j = c
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ad = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, aa, n)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if ad == 0 {
		i = ac
		j = c
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = ad
	goto j
m:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		v = X
		goto d
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	v = Z
	goto d
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
u:
	K = m.G5
	if k == K {
		x = K
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = m.G36
	if aF == aG {
		x = k
		goto h
	}
	aH = Fn712(m, b+44)
	a = m.M
	if 0 <= aH {
		goto x
	}
	i = 6464
	j = c
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	if p == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if aK != 0 {
		goto y
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O + 9111
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, O+63452, b+16)
	a = m.M
	r = c
	goto e
x:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = aI
	goto h
y:
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G36
	aP = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[10])))
	if P != aO {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y&1 == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	l = h
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g != 0 {
		l = g
		goto n
	}
	r = c
	goto e
C:
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R != 0 {
		goto D
	}
	U = T
E:
	aY = m.Env.PyLong_FromLong(m, U+3)
	a = m.M
	g = aY
	goto c
z:
	aV = m.G35
	if P != aV {
		goto F
	}
	bc = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aW = m.Env.PyFloat_FromDouble(m, base.F64_add(bc, float64(3)))
	a = m.M
	g = aW
	goto c
A:
	R = y & 2
	S = int32(uint32(y) >> 3)
	if S == 1 {
		goto C
	}
	if S != 2 {
		goto G
	}
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	ap = ba<<30 | bb
	if R != 0 {
		goto H
	}
	aq = ap
I:
	aQ = m.Env.PyLong_FromLongLong(m, aq+3)
	a = m.M
	g = aQ
	goto c
G:
	aR = m.G36
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, e, h)
	a = m.M
	g = aU
	goto c
H:
	aq = 0 - ap
	goto I
F:
	aX = m.Env.PyNumber_Add(m, e, h)
	a = m.M
	g = aX
	goto c
D:
	U = 0 - T
	goto E
o:
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a4
	a5 = m.G1
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+67404, b+32)
	a = m.M
	r = c
	goto e
}
func Fn1126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, z, ad, l, A, s, B, t, C, ae, af, u, D, v, E int32
	var n, ag, ah, ai, aj, ak, F, w, x, G, al, H, I, y, e, f int32
	var am, an, ao, ap, J, h, c, K, aq, ar, d, L, N, O, o, P int32
	var as, at, i, Q, R, S, g, T, U, V, W, j, p, au, av, aw int32
	var q, X, Y, r, Z, aa, ab, k int32
	var ax int64
	_, _ = ai, aw
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ax = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 10078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	ab = m.G1
	Fn941(m, ab+10058, 141, ab+825)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 10078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+98279, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto f
	}
	O = m.Env.PyObject_Size(m, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if O == -1 {
		goto u
	}
	if 1073741823 < o {
		goto k
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	as = m.G31
	at = m.G30
	if O != 0 {
		goto v
	}
	i = as
w:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		g = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	g = i
l:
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
	if h == 0 {
		k = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		k = g
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto x
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
y:
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if al == 0 {
		j = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto y
	}
	y = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
z:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am == 0 {
		j = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if an != 0 {
		goto A
	}
	j = e + 1
	goto a
o:
	aj = m.G1
	ak = Fn1073(m, l3, A, b+56, b+72, l2, l, aj+10078)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ae = m.G1
	af = Fn1073(m, l3, A, b+56, b+72, l2, l, ae+10078)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
A:
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ap == 0 {
		goto s
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto z
	}
	goto e
f:
	S = m.G1
	Fn941(m, S+10058, 142, S+825)
	a = m.M
	g = 0
	goto l
u:
	if 1073741823 < o {
		goto f
	}
	R = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
v:
	i = at
	goto w
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, b, as, y, at, z, au, av, aw, d, A, B, ax, s, ay, i int32
	var C, D, az, aA, aB, E, e, aC, F, aD, G, aE, aF, c, H, I int32
	var g, J, t, aG, aH, j, K, L, aI, aJ, u, v, N, O, P, Q int32
	var k, h, R, S, l, T, U, V, W, X, Y, aK, aL, Z, aa, ab int32
	var ac, ad, p, ae, af, ag, ah, ai, aj, n, o, ak, al, am, an, q int32
	var ao, ap, f, w, aM, aq, r, x int32
	ar = m.G0
	b = ar - 16
	m.G0 = b
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto s
	case 1:
		goto t
	default:
		x = 0
	}
g:
	m.G0 = b + 16
	return x
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1386(m, l0)
	a = m.M
	x = r
	goto g
a:
	w = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aM == w {
		r = w
		goto b
	}
	aq = m.G1
	Fn1569(m)
	a = m.M
	Fn1375(m, aq+87610, f, aq+2201)
	a = m.M
	r = w
	goto b
h:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if o == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
c:
	q = 527
	if n == 0 {
		f = q
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		f = q
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = q
	goto a
j:
	n = 0
	o = aj
	goto h
d:
	aj = 0
	goto j
t:
	if l2 != 0 {
		goto u
	}
	f = 527
	goto a
s:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = m.G5
	if l2 == at {
		goto v
	}
	z = 526
	if l2 == 0 {
		f = z
		goto a
	}
	au = m.G1
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+30419)
	a = m.M
	f = z
	goto a
v:
	d = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
w:
	B = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	s = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ax, s, ay)
	a = m.M
	if i == 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		e = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	e = i
k:
	aC = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[16])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if G == 0 {
		goto y
	}
	aE = m.T0[G].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	c = aE
z:
	if c == 0 {
		aj = e
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	g = *(*int32)(unsafe.Add(a, uint32(y)+8))
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
A:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	j = m.Env.PyObject_VectorcallMethod(m, aH, b+8, int32(-2147483647), t)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if j == 0 {
		n = c
		o = t
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G43
	if aI == aJ {
		goto B
	}
	k = c
	h = 0
	R = b + 12
	S = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	l = Fn1367(m, k, R, S)
	a = m.M
	if h == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	Z = m.Env.PyObject_VectorcallMethod(m, aL, b+8, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if Z != 0 {
		goto D
	}
	f = 527
	goto a
x:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto E
	}
	az = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, D, aA)
	a = m.M
	if aB == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	E = Fn1378(m, s)
	a = m.M
	if E == 0 {
		goto d
	}
	e = E
	goto k
y:
	aF = m.Env.PyObject_GetAttr(m, e, F)
	a = m.M
	c = aF
	goto z
B:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
F:
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto r
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	k = u
	h = v
	R = b + 8
	S = 2
	goto C
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	x = Z
	goto g
u:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		r = ag
		goto b
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	r = ai
	goto b
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, am, b, an, w, x, E, y, ao, ap, d, r, aq, ar, as, s int32
	var F, k, G, at, z, au, l, H, av, t, aw, ax, ay, I, J, K int32
	var L, az, aA, aB, A, aC, B, n, N, aD, aE, O, aF, C, aG, o int32
	var P, Q, aH, aI, aJ, R, c, aK, S, aL, T, aM, aN, e, U, V int32
	var W, X, Y, Z, u, aO, aP, v, aQ, aR, p, f, aa, ab, g, h int32
	var ac, ad, ae, af, aS, ag, ah, ai, aj, i, j, ak, al, q int32
	var aT int64
	_, _ = as, ay
	D = 0
	am = m.G0
	b = am - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	an = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == D {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 14298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 98896
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, t+98279, b)
	a = m.M
a:
	ag = m.G1
	Fn1958(m, ag+14278, 204, ag+1003)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
f:
	if j == 0 {
		q = i
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		q = i
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		q = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = i
	goto c
d:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		i = ah
		j = k
		goto f
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	i = aj
	j = k
	goto f
k:
	Fn1910(m, ad)
	a = m.M
	Fn1910(m, ac)
	a = m.M
	af = m.G1
	Fn1958(m, af+14278, ae, af+1003)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i = 0
	j = aS
	goto f
b:
	ac = 0
	ad = g
	ae = h
	goto k
e:
	g = 0
	h = 205
	goto b
g:
	O = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[20])))
	C = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[21])))
	aG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aF, C, aG)
	a = m.M
	if o == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < P {
		c = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1
	c = o
l:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto t
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	e = aM
u:
	U = 205
	if e == 0 {
		g = c
		h = U
		goto b
	}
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
	X = m.Env.PyObject_IsInstance(m, k, e)
	a = m.M
	if X != -1 {
		goto v
	}
	ac = e
	ad = 0
	ae = U
	goto k
n:
	if 1073741823 < B {
		goto o
	}
	N = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aD = m.G5
	if n == aD {
		goto d
	}
	goto g
w:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto x
	}
	az = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, L, aA)
	a = m.M
	if aB == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	A = Fn1978(m, z)
	a = m.M
	if A == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	B = aC
	n = A
	goto n
y:
	K = H + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	B = K
	n = l
	goto n
z:
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
h:
	G = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	z = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	au = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, at, z, au)
	a = m.M
	if l == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if H < 1073741824 {
		goto y
	}
	av = m.G5
	if l != av {
		goto g
	}
	goto d
i:
	if l2 != 1 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	k = s
	goto h
j:
	y = 0
	ao = m.G1
	ap = Fn2256(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, ao+14298, y)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap < y {
		goto z
	}
	if l2 != 0 {
		k = d
		goto h
	}
	if d != 0 {
		k = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 14298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 98896
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, r+98279, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto j
o:
	aE = m.G5
	if n == aE {
		goto d
	}
	goto g
s:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto C
	}
	aH = m.G11
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, Q, aI)
	a = m.M
	if aJ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	R = Fn1978(m, C)
	a = m.M
	if R == 0 {
		goto e
	}
	c = R
	goto l
t:
	aN = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	e = aN
	goto u
v:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if X == 0 {
		goto d
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	v = 206
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	p = Fn1968(m, aR, b+60, -2147483647, u)
	a = m.M
	if p == u {
		g = u
		h = v
		goto b
	}
	f = 0
	Fn2007(m, p, f, f, f)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		g = f
		h = v
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		g = f
		h = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = f
	h = v
	goto b
}
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, C, ai, n, D, s, E, t, F, u, aj, ak, v, G, w int32
	var H, o, al, am, an, x, ao, ap, I, y, z, J, aq, K, L, A int32
	var f, g, ar, as, at, au, N, av, d, c, aw, ax, i, ay, az, aA int32
	var aB, j, B, O, P, Q, aC, R, aD, S, aE, aF, T, U, V, W int32
	var X, h, Y, Z, e, aa, ab, k, p, aG, aH, aI, q, ac, ad, r int32
	var ae, af, ag, l int32
	var aJ int64
	_, _ = an, aI
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aJ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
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
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+98279, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn1958(m, ag+227, 484, ag+1003)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, p+98279, b+32)
	a = m.M
	goto b
q:
	k = f + 2
	goto a
r:
	k = f + 3
	goto a
e:
	av = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == c {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+64))
	if ax != 0 {
		goto l
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	j = Fn1968(m, aB, b+60, -2147483647, i)
	a = m.M
	if j == i {
		goto h
	}
	B = 0
	Fn2007(m, j, B, B, B)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	Q = m.G1
	Fn1958(m, Q+227, 496, Q+1003)
	a = m.M
	if d != 0 {
		h = i
		goto f
	}
	e = i
i:
	if c == 0 {
		l = e
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		l = e
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = e
	goto d
m:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto s
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
t:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if aq == 0 {
		k = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto t
	}
	A = K
s:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = A
	g = b + 72 + A<<2
u:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if ar == 0 {
		k = f
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if as != 0 {
		goto v
	}
	k = f + 1
	goto a
n:
	x = 0
	ao = m.G1
	ap = Fn2256(m, l3, D, b+56, x, b+72, l2, n, ao+261, x)
	a = m.M
	if ap < x {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	aj = m.G1
	ak = Fn2256(m, l3, D, b+56, u, b+72, l2, n, aj+261, u)
	a = m.M
	if ak < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto k
v:
	at = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if at == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if au == 0 {
		goto r
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto u
	}
	goto e
f:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		e = h
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		e = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = h
	goto i
l:
	aC = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[27])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aD)+76))
	if S == 0 {
		goto A
	}
	aE = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, R, c)
	a = m.M
	T = aE
B:
	if -1 < T {
		goto C
	}
	U = m.G1
	Fn1958(m, U+227, 497, U+1003)
	a = m.M
	h = 0
	goto f
A:
	aF = m.Env.PyObject_SetAttr(m, d, R, c)
	a = m.M
	T = aF
	goto B
C:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto f
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto f
}
func Fn2404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, c, aB, F, aC, G, aD, aE, aF, H, aG, v, aH, k, I, J int32
	var aI, aJ, aK, K, f, aL, L, aM, N, aN, aO, b, O, P, aP, Q int32
	var w, aQ, r, aR, aS, aT, R, e, aU, S, aV, s, aW, aX, aY, T int32
	var g, x, aZ, a0, a1, U, a2, a3, V, W, X, Y, Z, l, aa, ab int32
	var ac, ad, a4, a5, y, z, ae, af, ag, ah, j, ai, aj, n, ak, o int32
	var al, am, an, ao, ap, aq, t, A, ar, as, B, C, u, D, E, at int32
	var au, p, q, av, aw, h, i, ax, ay, d, a6, az int32
	aA = m.G0
	c = aA - 48
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aB != 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = m.G5
	if l2 == aC {
		goto p
	}
	G = 963
	if l2 == 0 {
		d = G
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+64609)
	a = m.M
	d = G
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a6 == 0 {
		goto q
	}
	az = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, az+56815, d, az+1003)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1986(m, l0)
	a = m.M
o:
	m.G0 = c + 48
	return 0
p:
	H = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[28])))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aG, v, aH)
	a = m.M
	if k == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		f = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	f = k
d:
	aL = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[29])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if N == 0 {
		goto s
	}
	aN = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	b = aN
t:
	if b != 0 {
		goto u
	}
	B = f
	C = 966
e:
	u = B
	D = C
	E = 0
v:
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	if b == 0 {
		h = D
		i = E
		goto b
	}
	p = D
	q = E
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < av {
		h = p
		i = q
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	if aw != 0 {
		h = p
		i = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = p
	i = q
b:
	if i == 0 {
		d = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		d = h
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto a
r:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto h
	}
	aI = m.G11
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, J, aJ)
	a = m.M
	if aK != 0 {
		goto w
	}
	d = 966
	goto a
h:
	K = Fn1978(m, v)
	a = m.M
	if K != 0 {
		f = K
		goto d
	}
	d = 966
	goto a
w:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
s:
	aO = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	b = aO
	goto t
u:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aP = m.G1
	Q = 967
	w = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+24))
	r = m.Env.PyObject_Repr(m, aQ)
	a = m.M
	if r == w {
		p = Q
		q = w
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[30])))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aT = m.G17
	if aS == aT {
		e = r
		goto x
	}
	R = Fn2310(m, r, aR)
	a = m.M
	if R == 0 {
		p = Q
		q = w
		goto g
	}
	e = R
x:
	aU = m.G1
	S = 968
	aV = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.PyObject_Repr(m, aV)
	a = m.M
	if s == 0 {
		B = e
		C = S
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[30])))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aY = m.G17
	if aX == aY {
		g = s
		goto y
	}
	T = Fn2310(m, s, aW)
	a = m.M
	if T == 0 {
		B = e
		C = S
		goto e
	}
	g = T
y:
	x = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+16))
	W = 25
	X = 31
	Y = 2
	Z = 7
	l = Fn2311(m, c+16, 5, a2+a3+67, V<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(V)>>(uint(Y)%32))&Z|(U<<(uint(W)%32)>>(uint(X)%32)+int32(uint32(U)>>(uint(Y)%32))&Z))
	a = m.M
	if l == 0 {
		u = e
		D = 967
		E = g
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto j
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = m.G43
	if a4 == a5 {
		goto z
	}
	j = 0
	ai = -2147483647
	aj = c + 12
	n = b
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	ak = 0
	o = Fn1968(m, n, aj, ai, ak)
	a = m.M
	if j == ak {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	t = 966
	if o == 0 {
		d = t
		goto a
	}
	A = 0
	Fn2007(m, o, A, A, A)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		d = t
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = t
	goto a
z:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ae {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae + 1
B:
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
C:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	j = z
	ai = 2
	aj = c + 8
	n = y
	goto A
}
func Fn2919(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, av, b, e, aw, v, f, ax, F, w, G, x, H, ay, c, k int32
	var d, az, I, aA, J, aB, aC, h, aD, aE, aF, K, p, L, N, O int32
	var P, Q, R, y, i, S, aG, T, aH, aI, l, U, aJ, aK, aL, q int32
	var V, W, X, aM, Y, aN, z, Z, aa, A, ab, ac, B, ad, aO, ae int32
	var af, C, ag, ah, D, ai, aj, E, ak, al, am, an, n, aP, aQ, aR int32
	var aS, aT, aU, r, s, ao, ap, o, t, aq, ar, u, as, at, au, j int32
	g = 0
	av = m.G0
	b = av - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	e = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)+92))
	v = aw
n:
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
		goto o
	}
	ax = m.G5
	if f != ax {
		goto p
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if F != 0 {
		v = F
		goto n
	}
	w = 0
	c = w
	k = w
	d = w
q:
	az = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[34])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if J == 0 {
		goto r
	}
	aB = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, I)
	a = m.M
	h = aB
s:
	if h != 0 {
		goto t
	}
	Fn2856(m, 0)
	a = m.M
	aD = m.G4
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = Fn2921(m, e, aE)
	a = m.M
	if aF != 0 {
		goto u
	}
	Fn2922(m, e, c, k, d)
	a = m.M
	o = 76
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if u == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	au = m.G1
	Fn2867(m, au+53185, o, au+1585)
	a = m.M
	j = 0
a:
	m.G0 = b + 32
	return j
p:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
v:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
w:
	ay = m.Env.PyException_GetTraceback(m, f)
	a = m.M
	c = x
	k = f
	d = ay
	goto q
r:
	aC = m.Env.PyObject_GetAttr(m, l0, I)
	a = m.M
	h = aC
	goto s
u:
	y = m.G1
	Fn2867(m, y+53185, 76, y+1585)
	a = m.M
	Fn2923(m, e, b+28, b+24, b+20)
	a = m.M
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2924(m, i, b+16, b+12, b+8)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if T == 0 {
		goto x
	}
	aH = m.T0[T].(func(*base.Module, int32, int32) int32)(m, l0, S)
	a = m.M
	l = aH
y:
	if l != 0 {
		goto z
	}
	U = 0
	Fn2856(m, U)
	a = m.M
	aJ = m.G4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = Fn2921(m, i, aK)
	a = m.M
	if aL == U {
		goto A
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+88))
	V = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = V
	if q == V {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aM = m.G30
	Y = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < Y {
		goto B
	}
	aN = m.G30
	*(*int32)(unsafe.Add(a, uint32(aN))) = Y + 1
B:
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	aO = m.G30
	if 1073741823 < ad {
		n = aO
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	af = m.G30
	if ae == 0 {
		am = B
		an = af
		goto k
	}
	n = af
c:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2922(m, i, aP, aQ, aR)
	a = m.M
	Fn2922(m, e, c, k, d)
	a = m.M
	j = n
	goto a
t:
	K = *(*int32)(unsafe.Add(a, uint32(e)+92))
	p = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	if p == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	if c == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if d == 0 {
		j = h
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		j = h
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		j = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = h
	goto a
x:
	aI = m.Env.PyObject_GetAttr(m, l0, S)
	a = m.M
	l = aI
	goto y
A:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2922(m, i, aS, aT, aU)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2922(m, e, c, k, d)
	a = m.M
	s = 79
	if r == 0 {
		o = s
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		o = s
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		o = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	o = s
	goto b
k:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	n = an
	goto c
z:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		n = l
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = al
	if al != 0 {
		n = l
		goto c
	}
	am = E
	an = l
	goto k
}
func Fn3251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, z, al, t, u, A, v, B, am, an, C, ao, j, D, w int32
	var ap, k, aq, ar, as, l, E, F, n, G, x, y, H, at, o, I int32
	var d, au, e, J, av, K, f, aw, L, N, O, ax, ay, az, p, P int32
	var Q, R, S, aA, aB, q, aC, aD, h, T, U, V, aE, W, aF, X int32
	var aG, aH, aI, aJ, Y, aK, Z, aL, aa, aM, aN, ab, ac, ad, ae, c int32
	var af, g, r, ag, ah, s, ai, aj, i int32
	var aO int64
	_, _, _ = as, aw, az
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aO = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 81865
	aw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	L = f + 5792
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 1 {
		goto q
	}
	N = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	if l2 < 1 {
		goto s
	}
	O = f + 24710
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, f+98279, b)
	a = m.M
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	R = m.G1
	Fn3033(m, R+81641, 367, R+1449)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = g
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		i = g
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = g
	goto c
a:
	af = m.G1
	Fn3033(m, af+81641, c, af+1449)
	a = m.M
	g = J
	goto g
u:
	if K == 0 {
		goto v
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	q = 369
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = Fn3032(m, aD, b+60, -2147483647)
	a = m.M
	if h == S {
		c = q
		goto a
	}
	T = 0
	Fn3066(m, h, T, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		c = q
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = q
	goto a
d:
	au = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = 0
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[39])))
	K = Fn3252(m, d, av)
	a = m.M
	if J <= K {
		goto u
	}
	c = 368
	goto a
i:
	switch l2 + -1 {
	case 0:
		x = 0
		goto l
	case 1:
		goto w
	default:
		goto n
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	am = m.G1
	an = Fn3205(m, l3, l1+l2<<2, b+56, b+72, l2, t, am+81865)
	a = m.M
	if an < 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C != 0 {
		w = C
		goto x
	}
	ao = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[38])))
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	w = j
x:
	if l2 != 0 {
		d = w
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap != 0 {
		d = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+98279, b+32)
	a = m.M
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto j
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if x != 0 {
		d = x
		goto d
	}
	at = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[38])))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = n
	goto l
o:
	L = f + 6863
	goto p
q:
	N = 1
	goto r
s:
	O = f + 98896
	goto t
v:
	aE = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[40])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aF)+76))
	if X == 0 {
		goto E
	}
	aG = m.G5
	aH = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, e, W, aG)
	a = m.M
	Y = aH
F:
	if 0 <= Y {
		goto G
	}
	c = 370
	goto a
E:
	aI = m.G5
	aJ = m.Env.PyObject_SetAttr(m, e, W, aI)
	a = m.M
	Y = aJ
	goto F
G:
	aK = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[41])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if aa == 0 {
		goto H
	}
	aM = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, e, Z, d)
	a = m.M
	ab = aM
I:
	if 0 <= ab {
		goto J
	}
	c = 371
	goto a
H:
	aN = m.Env.PyObject_SetAttr(m, e, Z, d)
	a = m.M
	ab = aN
	goto I
J:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		g = ac
		goto g
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	g = ae
	goto g
}
func Fn3255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, e, aE, f, i, F, aF, aG, aH, aI, aJ, aK, aL, G, H, w int32
	var I, J, x, K, aM, aN, aO, L, N, O, P, Q, y, c, R, aP int32
	var aQ, S, T, U, p, aR, V, aS, z, q, r, s, W, t, b, k int32
	var g, aT, aU, X, aV, A, Y, B, Z, C, aa, D, ab, ac, aW, aX int32
	var aY, ad, ae, af, ag, ah, ai, aj, u, ak, al, j, am, an, aZ, a0 int32
	var d, ao, ap, a1, a2, a3, a4, aq, ar, as, at, a5, au, a6, av, a7 int32
	var aw, a8, a9, l, n, ax, ay, o, v, az, aA, E, ba, aB, h, aC int32
	_, _ = aH, aO
	aD = m.G0
	e = aD - 32
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aE != 0 {
		aC = 0
		goto s
	}
	if l2 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if i != 0 {
		goto t
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 91938
	aF = m.G27
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, F+11032, e)
	a = m.M
a:
	E = 0
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ba == E {
		h = E
		goto b
	}
	aB = m.G1
	Fn3213(m)
	a = m.M
	Fn3033(m, aB+29334, 384, aB+1449)
	a = m.M
	h = E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3044(m, l0)
	a = m.M
	aC = h
s:
	m.G0 = e + 32
	return aC
t:
	aI = m.G31
	if i == aI {
		goto h
	}
	aJ = m.G30
	if i == aJ {
		goto h
	}
	aK = m.G5
	if i != aK {
		goto u
	}
h:
	aL = m.G31
	H = base.B2i32(i == aL)
v:
	if H == 0 {
		goto w
	}
	w = f + 8
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J < 1073741824 {
		O = I
		P = w
		Q = J
		goto i
	}
	y = w
j:
	c = *(*int32)(unsafe.Add(a, uint32(y)))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G20
	if R == aP {
		goto x
	}
	aQ = m.G21
	if R != aQ {
		goto y
	}
x:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto z
	}
	t = 0
	b = c
	k = 0
e:
	g = t
A:
	if k != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = m.G20
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT != aU {
		goto C
	}
	if X <= g {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aV+g<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if Y < 1073741824 {
		C = A
		aa = Y
		goto k
	}
	D = A
l:
	ai = D
	aj = g + 1
D:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ai
	if u == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)+16))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
E:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	d = m.Env.PyObject_VectorcallMethod(m, a0, e+24, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if d == 0 {
		o = b
		goto d
	}
	a1 = m.G31
	if d == a1 {
		goto n
	}
	a2 = m.G30
	if d == a2 {
		goto n
	}
	a3 = m.G5
	if d != a3 {
		goto F
	}
n:
	a4 = m.G31
	ar = base.B2i32(d == a4)
G:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if ar != 0 {
		g = aj
		goto A
	}
	a5 = m.G31
	au = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < au {
		goto H
	}
	a6 = m.G31
	*(*int32)(unsafe.Add(a, uint32(a6))) = au + 1
H:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	a7 = m.G31
	if 1073741823 < av {
		h = a7
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	a8 = m.G31
	if aw != 0 {
		h = a8
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a9 = m.G31
	h = a9
	goto b
u:
	G = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if G < 0 {
		goto a
	}
	H = G
	goto v
i:
	*(*int32)(unsafe.Add(a, uint32(O))) = Q + 1
	y = P
	goto j
w:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = K + 91799
		aM = m.G27
		aN = *(*int32)(unsafe.Add(a, uint32(aM)))
		aO = m.Env.PyErr_Format(m, aN, K+11032, e+16)
		a = m.M
		goto a
	}
	L = f + 12
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		y = L
		goto j
	}
	O = x
	P = L
	Q = N
	goto i
p:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
d:
	if o == 0 {
		goto a
	}
	v = o
	goto p
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		o = n
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = n
	goto d
q:
	if 1073741823 < z {
		t = q
		b = r
		k = s
		goto e
	}
	W = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		t = q
		b = r
		k = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = q
	b = r
	k = s
	goto e
y:
	p = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if p != 0 {
		goto I
	}
	l = c
	n = 0
	goto g
z:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = 0
	z = T
	q = U
	r = c
	s = U
	goto q
I:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if V == 0 {
		l = c
		n = p
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aS
	q = -1
	r = p
	s = V
	goto q
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	af = m.G30
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto b
	}
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
	goto b
B:
	ab = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		ai = ab
		aj = g
		goto D
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto c
	}
	aW = m.G22
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = Fn3067(m, ac, aX)
	a = m.M
	if aY == 0 {
		v = b
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
	D = C
	goto l
C:
	if X <= g {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		D = B
		goto l
	}
	C = B
	aa = Z
	goto k
F:
	aq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aq < 0 {
		l = d
		n = b
		goto g
	}
	ar = aq
	goto G
}
func Fn3621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b, A, ag, k, B, t, C, u, D, ah, ai, v, E, w, F int32
	var l, aj, ak, al, am, an, G, x, y, H, ao, I, J, z, f, g int32
	var ap, aq, ar, as, K, d, n, c, at, L, au, N, av, aw, O, o int32
	var P, Q, R, S, T, U, V, h, W, X, e, p, Y, Z, i, q int32
	var ax, ay, az, r, aa, ab, s, ac, ad, ae, j int32
	var aA int64
	_, _ = al, az
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	aA = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 12165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, l+98279, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ae = m.G1
	Fn3470(m, ae+12078, 289, ae+1529)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+98279, b+32)
	a = m.M
	goto b
q:
	i = f + 2
	goto a
r:
	i = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = 0
	c = m.Env.PyList_New(m, n)
	a = m.M
	if c == n {
		goto s
	}
	at = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[46])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if N == 0 {
		goto t
	}
	av = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, d, L, c)
	a = m.M
	O = av
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if O < 0 {
		goto v
	}
	if 1073741823 < o {
		goto k
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		h = Q
		goto g
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	h = S
g:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		e = h
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		e = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = h
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = e
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = e
	goto d
l:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if ao == 0 {
		i = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto x
	}
	z = I
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
y:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap == 0 {
		i = f
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aq != 0 {
		goto z
	}
	i = f + 1
	goto a
n:
	am = m.G1
	an = Fn3576(m, l3, B, b+56, b+72, l2, k, am+12165)
	a = m.M
	if an < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ah = m.G1
	ai = Fn3576(m, l3, B, b+56, b+72, l2, k, ah+12165)
	a = m.M
	if ai < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
z:
	ar = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ar == 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if as == 0 {
		goto r
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto y
	}
	goto e
s:
	V = m.G1
	Fn3470(m, V+12078, 290, V+1529)
	a = m.M
	if d == 0 {
		e = n
		goto h
	}
	h = n
	goto g
t:
	aw = m.Env.PyObject_SetAttr(m, d, L, c)
	a = m.M
	O = aw
	goto u
v:
	if 1073741823 < o {
		goto m
	}
	T = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	U = m.G1
	Fn3470(m, U+12078, 290, U+1529)
	a = m.M
	h = 0
	goto g
}
func Fn4004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, j, y, q, z, r, A, af, ag, s, B, t, C int32
	var k, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, ar, as, l, J, K, L, N, O int32
	var at, au, P, Q, R, S, T, g, U, V, W, X, h, n, av, aw int32
	var ax, o, Y, Z, p, aa, ab, ac, i int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 35306
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+98279, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ac = m.G1
	Fn3792(m, ac+35260, 356, ac+969)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 35306
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+98279, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l != 0 {
		goto t
	}
	S = 358
u:
	T = m.G1
	Fn3792(m, T+35260, S, T+969)
	a = m.M
	g = 0
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
x:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto x
	}
	w = F
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn3958(m, l3, y, b+56, b+72, l2, j, ak+35306)
	a = m.M
	if al < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn3958(m, l3, y, b+56, b+72, l2, j, af+35306)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto y
	}
	goto e
t:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if P != 0 {
		g = P
		goto v
	}
	S = 359
	goto u
}
func Fn4006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, x, ae, j, y, q, z, r, A, af, ag, s, B, t, C int32
	var k, ah, ai, aj, ak, al, D, u, v, E, am, F, G, w, d, e int32
	var an, ao, ap, aq, H, f, c, I, ar, as, l, J, K, L, N, O int32
	var at, au, P, Q, R, S, T, g, U, V, W, X, h, n, av, aw int32
	var ax, o, Y, Z, p, aa, ab, ac, i int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 31808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+98279, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ac = m.G1
	Fn3792(m, ac+31762, 366, ac+969)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 31808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+98279, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l != 0 {
		goto t
	}
	S = 368
u:
	T = m.G1
	Fn3792(m, T+31762, S, T+969)
	a = m.M
	g = 0
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
x:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if am == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto x
	}
	w = F
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	h = d + 1
	goto a
n:
	ak = m.G1
	al = Fn3958(m, l3, y, b+56, b+72, l2, j, ak+31808)
	a = m.M
	if al < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	af = m.G1
	ag = Fn3958(m, l3, y, b+56, b+72, l2, j, af+31808)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto y
	}
	goto e
t:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	P = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if P != 0 {
		g = P
		goto v
	}
	S = 369
	goto u
}
func Fn4206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 45313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	ag = m.G1
	Fn4117(m, ag+45115, 97, ag+1880)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 45313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+98279, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[54])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
o:
	ao = m.G1
	ap = Fn4188(m, l3, A, b+56, b+72, l2, k, ao+45313)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn4188(m, l3, A, b+56, b+72, l2, k, aj+45313)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn4117(m, X+45115, 98, X+1880)
	a = m.M
	g = 0
	goto l
}
func Fn4209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, ad, b, ae, q, r, u, af, ag, g, i, ah, ai, aj, j, v int32
	var c, ak, w, al, x, am, k, an, ao, ap, y, z, aq, d, l, ar int32
	var as, at, au, A, B, C, D, av, n, aw, E, ax, ay, az, aA, F int32
	var aB, G, aC, H, aD, aE, e, I, J, K, aF, aG, o, L, s, N int32
	var O, P, Q, R, aH, S, aI, aJ, aK, aL, T, U, V, f, W, X int32
	var Y, Z, h, aa, ab, ac, p int32
	var aM int64
	_, _ = aj, ap
	t = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	ae = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
	if l3 == t {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+98279, b)
	a = m.M
b:
	ac = m.G1
	Fn4117(m, ac+60971, 106, ac+1880)
	a = m.M
	p = 0
e:
	m.G0 = b + 64
	return p
i:
	l = 114
	if d == 0 {
		f = l
		goto a
	}
	ar = m.G31
	if d == ar {
		goto j
	}
	as = m.G30
	if d == as {
		goto j
	}
	at = m.G5
	if d != at {
		goto o
	}
j:
	au = m.G31
	B = base.B2i32(d == au)
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, uint32(av)+76))
	if B != 0 {
		goto q
	}
	aw = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[57])))
	if n == 0 {
		goto r
	}
	ax = m.G31
	ay = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, E, ax)
	a = m.M
	F = ay
s:
	if 0 <= F {
		goto t
	}
	f = 115
a:
	W = m.G1
	Fn4117(m, W+60971, f, W+1880)
	a = m.M
	h = 0
l:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		p = h
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = h
	goto e
u:
	aq = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = aq
	goto i
v:
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
c:
	ak = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[57])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if x == 0 {
		goto u
	}
	am = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = am
	goto i
g:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	c = j
	goto c
h:
	af = m.G1
	ag = Fn4188(m, l3, l1+l2<<2, b+56, b+52, l2, q, af+61545)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < 0 {
		goto v
	}
	if l2 != 0 {
		c = g
		goto c
	}
	if g != 0 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 98896
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, i+98279, b+32)
	a = m.M
	goto b
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
d:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto l
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto l
x:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		f = l
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = l
	goto a
o:
	A = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if A < 0 {
		goto x
	}
	B = A
	goto p
q:
	aH = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[54])))
	if n == 0 {
		goto y
	}
	aI = m.G5
	aJ = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, S, aI)
	a = m.M
	T = aJ
z:
	if 0 <= T {
		goto d
	}
	f = 118
	goto a
r:
	az = m.G31
	aA = m.Env.PyObject_SetAttr(m, c, E, az)
	a = m.M
	F = aA
	goto s
t:
	aB = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[54])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if H == 0 {
		goto A
	}
	aD = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	e = aD
B:
	I = 116
	if e == 0 {
		f = I
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
C:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	o = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto f
	}
	s = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		O = s
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto f
	}
	O = N
D:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if o == 0 {
		f = I
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
A:
	aE = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	e = aE
	goto B
y:
	aK = m.G5
	aL = m.Env.PyObject_SetAttr(m, c, S, aK)
	a = m.M
	T = aL
	goto z
}
func Fn4222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 23814
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	ag = m.G1
	Fn4117(m, ag+23730, 224, ag+1880)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 23814
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+98279, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[54])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
o:
	ao = m.G1
	ap = Fn4188(m, l3, A, b+56, b+72, l2, k, ao+23814)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn4188(m, l3, A, b+56, b+72, l2, k, aj+23814)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn4117(m, X+23730, 230, X+1880)
	a = m.M
	g = 0
	goto l
}
func Fn4237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, x, ai, j, y, q, z, r, A, aj, ak, s, B, t, C int32
	var k, al, am, an, ao, ap, D, u, v, E, aq, F, G, w, d, e int32
	var ar, as, at, au, H, av, I, f, c, aw, J, ax, ay, K, L, N int32
	var O, az, aA, l, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, h, n, aB, aC, aD, o, ac, ad, p, ae, af, ag, i int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto h
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 69317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, k+98279, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ag = m.G1
	Fn4117(m, ag+69288, 385, ag+1880)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 69317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+98279, b+32)
	a = m.M
	goto b
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
e:
	av = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[64])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if J == 0 {
		goto s
	}
	ax = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, c, I, f)
	a = m.M
	K = ax
t:
	L = 0
	if L <= K {
		goto u
	}
	W = 390
v:
	X = m.G1
	Fn4117(m, X+69288, W, X+1880)
	a = m.M
	g = L
i:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		i = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
x:
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if aq == 0 {
		h = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto x
	}
	w = F
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		h = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto z
	}
	h = d + 1
	goto a
n:
	ao = m.G1
	ap = Fn4188(m, l3, y, b+56, b+72, l2, j, ao+69317)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aj = m.G1
	ak = Fn4188(m, l3, y, b+56, b+72, l2, j, aj+69317)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
z:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto r
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto y
	}
	goto e
s:
	ay = m.Env.PyObject_SetAttr(m, c, I, f)
	a = m.M
	K = ay
	goto t
u:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
E:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		W = 391
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		g = T
		goto i
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	g = V
	goto i
}
func Fn4487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, A, ah, k, B, q, C, r, D, s, ai, aj, t, E, u int32
	var F, l, ak, al, am, v, an, ao, G, w, x, H, ap, I, J, y int32
	var e, f, aq, ar, as, at, K, au, L, h, c, av, N, aw, ax, g int32
	var O, P, ay, Q, az, R, aA, aB, z, S, T, U, V, W, d, X int32
	var Y, Z, aa, i, n, aC, aD, aE, o, ab, ac, p, ad, ae, af, j int32
	var aF int64
	_, _ = am, aE
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[67])))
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 32217
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+98279, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	af = m.G1
	Fn4344(m, af+32173, 113, af+1095)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 32217
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+98279, b+32)
	a = m.M
	goto b
p:
	i = e + 2
	goto a
q:
	i = e + 3
	goto a
e:
	au = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[68])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if N == 0 {
		goto r
	}
	aw = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	g = aw
s:
	if g != 0 {
		goto t
	}
	V = 114
u:
	W = m.G1
	Fn4344(m, W+32173, V, W+1095)
	a = m.M
	d = 0
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if h == 0 {
		j = d
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		j = d
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = d
	goto d
k:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto v
	}
	w = l2
	x = b + 72 + l2<<2
	H = G
w:
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	if ap == 0 {
		i = w
		goto a
	}
	I = w + 1
	J = H + -1
	if J != 0 {
		w = I
		x = x + 4
		H = J
		goto w
	}
	y = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
x:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if aq == 0 {
		i = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ar != 0 {
		goto y
	}
	i = e + 1
	goto a
m:
	v = 0
	an = m.G1
	ao = Fn4471(m, l3, B, b+56, v, b+72, l2, k, an+32217, v)
	a = m.M
	if ao < v {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	ai = m.G1
	aj = Fn4471(m, l3, B, b+56, s, b+72, l2, k, ai+32217, s)
	a = m.M
	if aj < s {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
y:
	as = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if as == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if at == 0 {
		goto q
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto x
	}
	goto e
r:
	ax = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	g = ax
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h != g {
		goto D
	}
	ay = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[69])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if R == 0 {
		goto E
	}
	aA = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	z = aA
F:
	if z != 0 {
		d = z
		goto g
	}
	V = 115
	goto u
D:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		d = S
		goto g
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	d = U
	goto g
E:
	aB = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	z = aB
	goto F
}
func Fn4901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, C, ak, k, D, s, E, t, F, u, al, am, v, G, w int32
	var H, l, an, ao, ap, x, aq, ar, I, y, z, J, as, K, L, A int32
	var f, g, at, au, av, aw, N, e, c, ax, ay, O, P, d, az, Q int32
	var aA, R, aB, aC, S, n, T, U, V, W, X, Y, Z, B, h, aa int32
	var ab, i, ac, ad, j, o, aD, aE, aF, p, ae, af, q, ag, ah, ai int32
	var r int32
	var aG int64
	_, _ = ap, aF
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	aG = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 65813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	ai = m.G1
	Fn4709(m, ai+65794, 149, ai+1425)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 65813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+98279, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G17
	if ax != ay {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		d = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	d = c
k:
	az = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[72])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if R == 0 {
		goto u
	}
	aB = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, e, Q, d)
	a = m.M
	S = aB
v:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if S < 0 {
		goto w
	}
	if 1073741823 < n {
		goto l
	}
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		h = U
		goto g
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	h = W
g:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		i = h
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		i = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = h
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		r = i
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		r = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = i
	goto f
m:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto x
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
y:
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if as == 0 {
		j = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto y
	}
	A = K
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	f = A
	g = b + 72 + A<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if at == 0 {
		j = f
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if au != 0 {
		goto A
	}
	j = f + 1
	goto a
o:
	x = 0
	aq = m.G1
	ar = Fn4877(m, l3, D, b+56, x, b+72, l2, k, aq+65813, x)
	a = m.M
	if ar < x {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto d
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	al = m.G1
	am = Fn4877(m, l3, D, b+56, u, b+72, l2, k, al+65813, u)
	a = m.M
	if am < u {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto m
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if av == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aw == 0 {
		goto s
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto z
	}
	goto d
F:
	Z = m.G1
	Fn4709(m, Z+65794, 150, Z+1425)
	a = m.M
	B = 0
	if e == B {
		i = B
		goto h
	}
	h = B
	goto g
t:
	P = m.Env.PyObject_Str(m, c)
	a = m.M
	if P == 0 {
		goto F
	}
	d = P
	goto k
u:
	aC = m.Env.PyObject_SetAttr(m, e, Q, d)
	a = m.M
	S = aC
	goto v
w:
	if 1073741823 < n {
		goto n
	}
	X = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	Y = m.G1
	Fn4709(m, Y+65794, 150, Y+1425)
	a = m.M
	h = 0
	goto g
}
func Fn4931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, ak, b, s, t, f, al, q, r, u, v, w, am, x, an, e int32
	var y, z, A, B, C, D, E, F, j, G, c, H, I, ao, ap, d int32
	var J, K, k, aq, ar, as, at, l, au, av, aw, L, N, O, P, Q int32
	var R, S, ax, ay, az, n, T, U, V, W, X, Y, Z, aa, ab, g int32
	var ac, h, ad, ae, af, ag, o, aA, aB, aC, ah, ai, aj, i int32
	var aD int64
	_, _ = aw, aC
	p = 0
	ak = m.G0
	b = ak - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	s = 1
	if s < l2 {
		goto o
	}
	t = s
p:
	f = m.Env.PyTuple_FromArray(m, l1+4, t+-1)
	a = m.M
	if f == 0 {
		i = p
		goto b
	}
	al = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	if l2 == 0 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
q:
	v = 1
	if l2 < v {
		goto s
	}
	w = v
t:
	am = m.G1
	x = 0
	an = Fn4877(m, l3, l1+l2<<2, b+56, 0, b+52, w, q, am+32249, x)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an < x {
		goto u
	}
	if 0 < l2 {
		c = e
		goto c
	}
	y = (1 - l2) & 7
	if y == 0 {
		D = l2
		goto v
	}
	z = l2
	A = y
w:
	if e == 0 {
		goto g
	}
	B = z + 1
	C = A + -1
	if C != 0 {
		z = B
		A = C
		goto w
	}
	D = B
v:
	if uint32(l2+6) < 7 {
		c = e
		goto c
	}
	E = D + -1
x:
	if e == 0 {
		goto g
	}
	F = E + 8
	if F != 0 {
		E = F
		goto x
	}
	c = e
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
y:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	k = 445
	if d == 0 {
		g = k
		goto d
	}
	aq = m.G31
	if d == aq {
		goto i
	}
	ar = m.G30
	if d == ar {
		goto i
	}
	as = m.G5
	if d != as {
		goto z
	}
i:
	at = m.G31
	P = base.B2i32(d == at)
A:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if P != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
B:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if n != 0 {
		goto C
	}
	g = 446
d:
	ac = m.G1
	Fn4709(m, ac+32235, g, ac+1425)
	a = m.M
	h = 0
l:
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
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		i = h
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = h
b:
	m.G0 = b + 64
	return i
o:
	t = l2
	goto p
a:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aj = m.G1
	Fn4709(m, aj+32235, 444, aj+1425)
	a = m.M
	i = p
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 32249
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, o+98279, b+32)
	a = m.M
	goto a
D:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		g = k
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		g = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = k
	goto d
z:
	O = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if O < 0 {
		goto D
	}
	P = O
	goto A
u:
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
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 32249
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+98279, b)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	c = j
	goto c
s:
	w = l2
	goto t
e:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto l
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto l
C:
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto e
}
func Fn5306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, B, aj, n, C, t, D, u, E, ak, al, v, F, w, G int32
	var o, am, an, ao, ap, aq, H, x, y, I, ar, J, K, z, e, f int32
	var as, at, au, av, L, aw, c, ax, h, i, N, ay, az, p, O, P int32
	var Q, R, S, T, U, V, j, W, X, Y, A, g, Z, aa, d, ab int32
	var ac, k, q, aA, aB, aC, r, ad, ae, s, af, ag, ah, l int32
	var aD int64
	_, _ = ao, aC
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aD = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 23814
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+98279, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ah = m.G1
	Fn5247(m, ah+23780, 116, ah+910)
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
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 23814
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+98279, b+32)
	a = m.M
	goto b
r:
	k = e + 2
	goto a
s:
	k = e + 3
	goto a
e:
	aw = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[78])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = m.Env.PyBytes_Join(m, ax, h)
	a = m.M
	if i == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	p = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if p == 0 {
		goto v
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
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		j = S
		goto m
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	j = U
m:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		g = j
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		g = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = j
g:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		d = g
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		d = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = g
h:
	if h == 0 {
		l = d
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		l = d
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = d
	goto d
n:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
x:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if ar == 0 {
		k = x
		goto a
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto x
	}
	z = J
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 72 + z<<2
y:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if as == 0 {
		k = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if at != 0 {
		goto z
	}
	k = e + 1
	goto a
o:
	ap = m.G1
	aq = Fn5288(m, l3, C, b+56, b+72, l2, n, ap+23814)
	a = m.M
	if aq < 0 {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	ak = m.G1
	al = Fn5288(m, l3, C, b+56, b+72, l2, n, ak+23814)
	a = m.M
	if al < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
z:
	au = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if au == 0 {
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if av == 0 {
		goto s
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto y
	}
	goto e
t:
	Y = m.G1
	Fn5247(m, Y+23780, 122, Y+910)
	a = m.M
	A = 0
	if c == A {
		d = A
		goto h
	}
	g = A
	goto g
v:
	V = m.G1
	Fn5247(m, V+23780, 123, V+910)
	a = m.M
	j = 0
	goto m
}
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, C, ai, k, D, s, E, t, F, u, aj, ak, v, G, w int32
	var H, l, al, am, an, x, ao, ap, I, y, z, J, aq, K, L, A int32
	var d, e, ar, as, at, au, N, av, c, O, P, aw, ax, ay, az, Q int32
	var B, R, S, T, U, aA, aB, n, aC, aD, g, V, W, h, X, f int32
	var o, Y, Z, aa, ab, i, p, aE, aF, aG, q, ac, ad, r, ae, af int32
	var ag, j int32
	var aH int64
	var aI float64
	_, _ = an, aG
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aH = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto i
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+98279, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn5357(m, ag+5454, 85, ag+1957)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 5485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 24710
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+98279, b+32)
	a = m.M
	goto c
q:
	i = d + 2
	goto a
r:
	i = d + 3
	goto a
f:
	av = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[82])))
	if c == O {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G36
	if P != aw {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = ax & 1
k:
	if B == 0 {
		goto u
	}
s:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		f = R
		goto l
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	f = T
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if c == 0 {
		j = f
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		j = f
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		j = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = f
	goto e
m:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto v
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
w:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if aq == 0 {
		i = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto w
	}
	A = K
v:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = A
	e = b + 72 + A<<2
x:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto y
	}
	i = d + 1
	goto a
n:
	x = 0
	ao = m.G1
	ap = Fn5397(m, l3, D, b+56, x, b+72, l2, k, ao+5485, x)
	a = m.M
	if ap < x {
		goto c
	}
	goto m
i:
	if l2 != 2 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	aj = m.G1
	ak = Fn5397(m, l3, D, b+56, u, b+72, l2, k, aj+5485, u)
	a = m.M
	if ak < u {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
y:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto r
	}
	N = d + 4
	if N != 2 {
		d = N
		e = e + 16
		goto x
	}
	goto f
b:
	X = m.G1
	Fn5357(m, X+5454, h, X+1957)
	a = m.M
	f = 0
	goto l
u:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	n = 88
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	g = Fn5355(m, aD, b+60, -2147483647)
	a = m.M
	if g == U {
		h = n
		goto b
	}
	Fn5413(m, g)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		h = n
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = n
	goto b
t:
	ay = m.G35
	if P == ay {
		aI = *(*float64)(unsafe.Add(a, uint32(c)+8))
		B = base.F64_eq(aI, float64(0))
		goto k
	}
	az = m.Env.PyObject_RichCompare(m, c, O, int32(2))
	a = m.M
	Q = Fn5409(m, az)
	a = m.M
	if Q < 0 {
		h = 86
		goto b
	}
	B = Q
	goto k
}
func Fn5591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ak, b, D, E, c, F, r, s, G, t, H, u, I, J, K int32
	var al, L, am, N, O, v, w, an, x, y, d, e, ao, ap, aq, ar int32
	var P, z, Q, A, R, B, S, k, as, at, au, f, g, h, C, T int32
	var U, V, W, X, Y, Z, aa, i, l, av, aw, ax, n, ab, ac, o int32
	var ad, ae, p, af, ag, ah, ai, aj, j int32
	var ay, az int64
	_, _ = au, ax
	q = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = 3
	if D < l2 {
		goto m
	}
	E = D
n:
	c = m.Env.PyTuple_FromArray(m, l1+12, E+-3)
	a = m.M
	if c == 0 {
		j = q
		goto a
	}
	F = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto k
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
o:
	J = 3
	if l2 < J {
		goto u
	}
	K = J
v:
	al = m.G1
	L = 0
	am = Fn5575(m, l3, l1+l2<<2, b+64, 0, b+80, K, r, al+34205, L)
	a = m.M
	if am < L {
		goto k
	}
	if 2 < l2 {
		goto b
	}
	N = 3
	O = l2 & N
	if O == N {
		y = l2
		goto w
	}
	v = b + 80 + l2<<2
	w = 0
x:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if an == 0 {
		goto y
	}
	x = w + 1
	if O^x != 3 {
		v = v + 4
		w = x
		goto x
	}
	y = l2 + x
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = y
	e = b + 80 + y<<2
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao == 0 {
		i = d
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap != 0 {
		goto A
	}
	i = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 34205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24710
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, l+98279, b+32)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= ah {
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
	aj = m.G1
	Fn5456(m, aj+34162, 91, aj+939)
	a = m.M
	j = q
a:
	m.G0 = b + 96
	return j
m:
	E = l2
	goto n
B:
	i = d + 2
	goto c
C:
	i = d + 3
	goto c
y:
	i = l2 + w
	goto c
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+88))
	C = Fn5592(m, f, g, h, c)
	a = m.M
	if f == 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto h
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Z {
		j = C
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		j = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = C
	goto a
j:
	if l2 < 3 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto b
u:
	K = l2
	goto v
A:
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aq == 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ar == 0 {
		goto C
	}
	P = d + 4
	if P != 3 {
		d = P
		e = e + 16
		goto z
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 34205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24710
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+98279, b)
	a = m.M
	goto d
}
func Fn6548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, aj, b, ak, s, t, z, u, al, am, e, n, an, ao, ap, o int32
	var A, h, B, aq, v, ar, i, C, p, as, at, au, D, E, F, av int32
	var aw, ax, G, d, ay, H, az, I, aA, aB, c, q, J, aC, K, aD int32
	var L, aE, aF, f, aG, aH, w, x, N, O, P, Q, g, j, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, k, r, ag int32
	var ah, ai, l int32
	var aI int64
	_, _ = ap, au
	y = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ak = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aI
	if l3 == y {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 53222
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+98279, b)
	a = m.M
b:
	ai = m.G1
	Fn6457(m, ai+53093, 180, ai+2252)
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
	Fn6457(m, af+53093, 182, af+2252)
	a = m.M
	k = 0
	goto i
d:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[89])))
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
	K = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[90])))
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
	aH = m.G43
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
	U = Fn6454(m, j, R, S, T)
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
	av = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, F, aw)
	a = m.M
	if ax == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn6459(m, v)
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
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aq, v, ar)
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
	u = 0
	al = m.G1
	am = Fn6503(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, al+53222, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < u {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 53222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+98279, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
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
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
D:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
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
	g = x
	j = w
	R = b + 56
	S = 2
	goto x
}
func Fn6757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ah, b, ai, s, t, y, aj, ak, e, n, al, am, an, o, z int32
	var h, A, ao, u, ap, i, B, p, aq, ar, as, C, D, E, at, au int32
	var av, F, d, aw, G, ax, H, ay, az, c, q, I, aA, J, aB, K int32
	var aC, aD, f, aE, aF, v, w, L, N, O, P, g, j, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, k, r, ae, af, ag int32
	var l int32
	var aG int64
	_, _ = an, as
	x = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ai = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 45884
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+98279, b)
	a = m.M
b:
	ag = m.G1
	Fn6668(m, ag+45820, 167, ag+1487)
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
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		l = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	ad = m.G1
	Fn6668(m, ad+45820, 168, ad+1487)
	a = m.M
	k = 0
	goto i
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[94])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto q
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = ay
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	I = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aA = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[95])))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if K == 0 {
		goto t
	}
	aC = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	f = aC
u:
	if f == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G43
	if aE == aF {
		goto w
	}
	g = 0
	j = c
	Q = b + 60
	R = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	S = Fn6663(m, j, Q, R)
	a = m.M
	if g == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if S == 0 {
		goto a
	}
	k = S
	goto i
y:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto z
	}
	at = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, E, au)
	a = m.M
	if av == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn6670(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
A:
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
f:
	A = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, u, ap)
	a = m.M
	if i == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	d = i
	goto d
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	h = o
	goto f
h:
	aj = m.G1
	ak = Fn6714(m, l3, l1+l2<<2, b+56, b+52, l2, s, aj+45884)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 45884
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+98279, b+32)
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
	az = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = az
	goto r
m:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	ac = c
	goto m
s:
	if 1073741823 < q {
		goto a
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		ac = d
		goto m
	}
	goto a
t:
	aD = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	f = aD
	goto u
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	g = w
	j = v
	Q = b + 56
	R = 2
	goto x
}
func Fn6758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ah, b, ai, s, t, y, aj, ak, e, n, al, am, an, o, z int32
	var h, A, ao, u, ap, i, B, p, aq, ar, as, C, D, E, at, au int32
	var av, F, d, aw, G, ax, H, ay, az, c, q, I, aA, J, aB, K int32
	var aC, aD, f, aE, aF, v, w, L, N, O, P, g, j, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, k, r, ae, af, ag int32
	var l int32
	var aG int64
	_, _ = an, as
	x = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ai = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 55723
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 98896
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+98279, b)
	a = m.M
b:
	ag = m.G1
	Fn6668(m, ag+55658, 170, ag+1487)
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
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		l = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = k
	goto c
a:
	ad = m.G1
	Fn6668(m, ad+55658, 171, ad+1487)
	a = m.M
	k = 0
	goto i
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[96])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto q
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	c = ay
r:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	I = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aA = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[95])))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if K == 0 {
		goto t
	}
	aC = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	f = aC
u:
	if f == 0 {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G43
	if aE == aF {
		goto w
	}
	g = 0
	j = c
	Q = b + 60
	R = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	S = Fn6663(m, j, Q, R)
	a = m.M
	if g == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if S == 0 {
		goto a
	}
	k = S
	goto i
y:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto z
	}
	at = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, E, au)
	a = m.M
	if av == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	F = Fn6670(m, u)
	a = m.M
	if F == 0 {
		goto a
	}
	d = F
	goto d
A:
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
f:
	A = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, u, ap)
	a = m.M
	if i == 0 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
	d = i
	goto d
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	h = o
	goto f
h:
	aj = m.G1
	ak = Fn6714(m, l3, l1+l2<<2, b+56, b+52, l2, s, aj+55723)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 55723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+98279, b+32)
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
	az = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	c = az
	goto r
m:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto a
	}
	ac = c
	goto m
s:
	if 1073741823 < q {
		goto a
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		ac = d
		goto m
	}
	goto a
t:
	aD = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	f = aD
	goto u
w:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	g = w
	j = v
	Q = b + 56
	R = 2
	goto x
}
func Fn7140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, C, am, l, D, t, E, u, F, v, an, ao, w, G, x int32
	var H, n, ap, aq, ar, y, as, at, I, z, A, J, au, K, L, B int32
	var e, f, av, aw, ax, ay, N, az, O, g, c, aA, P, aB, aC, Q int32
	var R, o, S, d, aD, T, aE, U, aF, aG, V, p, W, X, Y, Z int32
	var aa, i, ab, h, ac, ad, ae, af, j, q, aH, aI, aJ, r, ag, ah int32
	var s, ai, aj, ak, k int32
	var aK int64
	_, _ = ar, aJ
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+98279, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	Fn6817(m, ak+80975, 459, ak+2180)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+98279, b+32)
	a = m.M
	goto b
q:
	j = e + 2
	goto a
r:
	j = e + 3
	goto a
e:
	az = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[99])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if P == 0 {
		goto s
	}
	aB = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, g)
	a = m.M
	Q = aB
t:
	R = 0
	if R <= Q {
		goto u
	}
	i = 460
f:
	ab = m.G1
	Fn6817(m, ab+80975, i, ab+2180)
	a = m.M
	h = R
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
		k = h
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		k = h
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = h
	goto d
l:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
w:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		j = z
		goto a
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto w
	}
	B = K
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
x:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto y
	}
	j = e + 1
	goto a
n:
	y = 0
	as = m.G1
	at = Fn7073(m, l3, D, b+56, y, b+72, l2, l, as+81865, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	an = m.G1
	ao = Fn7073(m, l3, D, b+56, v, b+72, l2, l, an+81865, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
y:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto r
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto x
	}
	goto e
s:
	aC = m.Env.PyObject_SetAttr(m, c, O, g)
	a = m.M
	Q = aC
	goto t
u:
	o = 462
	S = 0
	d = m.Env.PyList_New(m, S)
	a = m.M
	if d == S {
		i = o
		goto f
	}
	aD = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[100])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if U == 0 {
		goto D
	}
	aF = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, d)
	a = m.M
	V = aF
E:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if V < 0 {
		goto F
	}
	if 1073741823 < p {
		goto m
	}
	W = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto j
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto j
D:
	aG = m.Env.PyObject_SetAttr(m, c, T, d)
	a = m.M
	V = aG
	goto E
F:
	if 1073741823 < p {
		i = o
		goto f
	}
	aa = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		i = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = o
	goto f
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, d, j, k, l, n, o, c, e, p, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		j = m.G5
		if l2 == j {
			c = *(*int32)(unsafe.Add(a, uint32(d)+8))
			e = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < e {
				b = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
				p = *(*int32)(unsafe.Add(a, uint32(d)+8))
				b = p
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+64609)
				a = m.M
			}
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o != 0 {
				f = 0
				Fn7084(m, f)
				a = m.M
				g = m.G1
				Fn6817(m, g+86594, 758, g+2180)
				a = m.M
				b = f
			} else {
				b = 0
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6828(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn7191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, C, am, l, D, t, E, u, F, v, an, ao, w, G, x int32
	var H, n, ap, aq, ar, y, as, at, I, z, A, J, au, K, L, B int32
	var e, f, av, aw, ax, ay, N, az, O, g, c, aA, P, aB, aC, Q int32
	var R, o, S, d, aD, T, aE, U, aF, aG, V, p, W, X, Y, Z int32
	var aa, i, ab, h, ac, ad, ae, af, j, q, aH, aI, aJ, r, ag, ah int32
	var s, ai, aj, ak, k int32
	var aK int64
	_, _ = ar, aJ
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24710
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+98279, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	Fn6817(m, ak+79865, 850, ak+2180)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+98279, b+32)
	a = m.M
	goto b
q:
	j = e + 2
	goto a
r:
	j = e + 3
	goto a
e:
	az = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[103])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aA)+76))
	if P == 0 {
		goto s
	}
	aB = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, c, O, g)
	a = m.M
	Q = aB
t:
	R = 0
	if R <= Q {
		goto u
	}
	i = 851
f:
	ab = m.G1
	Fn6817(m, ab+79865, i, ab+2180)
	a = m.M
	h = R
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
		k = h
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		k = h
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = h
	goto d
l:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto v
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
w:
	au = *(*int32)(unsafe.Add(a, uint32(A)))
	if au == 0 {
		j = z
		goto a
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto w
	}
	B = K
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
x:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		j = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto y
	}
	j = e + 1
	goto a
n:
	y = 0
	as = m.G1
	at = Fn7073(m, l3, D, b+56, y, b+72, l2, l, as+81865, y)
	a = m.M
	if at < y {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	an = m.G1
	ao = Fn7073(m, l3, D, b+56, v, b+72, l2, l, an+81865, v)
	a = m.M
	if ao < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
y:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto q
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto r
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto x
	}
	goto e
s:
	aC = m.Env.PyObject_SetAttr(m, c, O, g)
	a = m.M
	Q = aC
	goto t
u:
	o = 852
	S = 0
	d = m.Env.PyList_New(m, S)
	a = m.M
	if d == S {
		i = o
		goto f
	}
	aD = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[104])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aE)+76))
	if U == 0 {
		goto D
	}
	aF = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, d)
	a = m.M
	V = aF
E:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if V < 0 {
		goto F
	}
	if 1073741823 < p {
		goto m
	}
	W = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		h = X
		goto j
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	h = Z
	goto j
D:
	aG = m.Env.PyObject_SetAttr(m, c, T, d)
	a = m.M
	V = aG
	goto E
F:
	if 1073741823 < p {
		i = o
		goto f
	}
	aa = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		i = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = o
	goto f
}
func Fn7666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, A, af, k, B, q, C, r, D, s, ag, ah, t, E, u int32
	var F, l, ai, aj, ak, v, al, am, G, w, x, H, an, I, J, y int32
	var d, e, ao, ap, aq, ar, K, as, L, g, f, at, N, au, av, c int32
	var O, aw, ax, ay, P, Q, z, R, S, T, U, h, V, W, X, Y int32
	var i, n, az, aA, aB, o, Z, aa, p, ab, ac, ad, j int32
	var aC int64
	_, _ = ak, aB
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	A = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	aC = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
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
		goto l
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 13933
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+98279, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ad = m.G1
	Fn7465(m, ad+13917, 575, ad+1473)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 13933
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24710
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+98279, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	as = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[107])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if N == 0 {
		goto q
	}
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = au
r:
	if c == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
t:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	P = m.Env.PyObject_VectorcallMethod(m, ay, b+64, int32(-2147483645), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto g
	}
	z = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		S = z
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto g
	}
	S = R
u:
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if P != 0 {
		h = P
		goto v
	}
s:
	U = m.G1
	Fn7465(m, U+13917, 576, U+1473)
	a = m.M
	h = 0
v:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		j = h
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	G = (2 - l2) & 3
	if G == 0 {
		y = l2
		goto w
	}
	w = l2
	x = b + 56 + l2<<2
	H = G
x:
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if an == 0 {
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
	d = y
	e = b + 56 + y<<2
y:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao == 0 {
		i = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ap != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	v = 0
	al = m.G1
	am = Fn7598(m, l3, B, b+64, v, b+56, l2, k, al+13933, v)
	a = m.M
	if am < v {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = 0
	ag = m.G1
	ah = Fn7598(m, l3, B, b+64, s, b+56, l2, k, ag+13933, s)
	a = m.M
	if ah < s {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto i
z:
	aq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aq == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ar == 0 {
		goto p
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
q:
	av = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = av
	goto r
}
func Fn8141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, B, ai, s, t, C, u, D, v, aj, ak, E, al, j, F int32
	var w, am, k, an, ao, ap, l, G, H, n, I, x, y, J, aq, o int32
	var K, d, c, z, L, A, ar, e, N, as, at, f, O, P, Q, R int32
	var au, av, p, q, S, h, aw, T, U, V, ax, ay, az, r, W, X int32
	var Y, Z, aa, ab, ac, g, ad, ae, af, ag, i int32
	var aA int64
	_, _, _ = ap, aw, az
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aA = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto f
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 24749
	aw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	T = h + 5792
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto t
	}
	U = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto v
	}
	V = h + 24710
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, h+98279, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	Y = m.G1
	Fn7966(m, Y+24712, 183, Y+1698)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
d:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		i = g
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		i = g
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto c
a:
	ac = m.G1
	Fn7966(m, ac+24712, 184, ac+1698)
	a = m.M
	g = 0
	goto d
l:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto a
x:
	if 1073741823 < A {
		goto a
	}
	aa = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto a
	}
	ab = c
	goto l
y:
	if 1073741823 < q {
		goto a
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z == 0 {
		ab = f
		goto l
	}
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		A = z
		goto z
	}
	L = z + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	A = L
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ar = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[112])))
	if e == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
A:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[113])))
	f = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483647), e)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if f == 0 {
		goto a
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[114])))
	p = m.Env.PyUnicode_Join(m, av, f)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		goto y
	}
	if 1073741823 < q {
		g = p
		goto d
	}
	S = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		g = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	goto d
h:
	switch l2 + -1 {
	case 0:
		x = 0
		goto o
	case 1:
		goto B
	default:
		goto q
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	v = 0
	aj = m.G1
	ak = Fn8112(m, l3, l1+l2<<2, b+56, v, b+72, l2, s, aj+24749, v)
	a = m.M
	if ak < v {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		w = E
		goto C
	}
	al = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[111])))
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	w = j
C:
	if l2 != 0 {
		d = w
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if am != 0 {
		d = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 24749
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+98279, b+32)
	a = m.M
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	if x != 0 {
		d = x
		goto e
	}
	aq = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[111])))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto e
B:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = n
	goto o
r:
	T = h + 6863
	goto s
t:
	U = 1
	goto u
v:
	V = h + 98896
	goto w
}
func Fn8164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aq, b, ar, u, v, C, w, as, at, d, n, au, av, aw, o int32
	var D, g, E, p, F, ax, G, H, e, ay, q, az, aA, aB, I, J int32
	var aC, K, L, N, O, P, f, Q, aD, i, aE, aF, aG, aH, aI, c int32
	var j, R, S, T, U, V, W, X, Y, k, Z, aa, r, x, aJ, aK int32
	var aL, ab, ac, aM, aN, y, ad, ae, af, ag, ah, ai, aj, ak, al, h int32
	var am, z, an, s, t, ao, ap, l int32
	var aO, A int64
	_, _, _ = aw, ay, aB
	B = 0
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ar = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aO
	if l3 == B {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 22485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, q+98279, b)
	a = m.M
a:
	P = m.G1
	Fn7966(m, P+22299, 324, P+1698)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		l = t
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = t
	goto c
b:
	am = m.G1
	Fn7966(m, am+22299, h, am+1698)
	a = m.M
	z = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == z {
		l = z
		goto c
	}
	s = an
	t = z
	goto h
i:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	h = al
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	Y = 0
	k = m.Env.PyList_New(m, Y)
	a = m.M
	if k == Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Z = b + 68
	aa = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[123])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124])))
	if x != aJ {
		goto t
	}
	ab = 24
u:
	ac = *(*int32)(unsafe.Add(a, uint32(r+ab)))
	if ac == 0 {
		goto k
	}
	aM = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, Z, -2147483646, 0)
	a = m.M
	y = aM
v:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if y != 0 {
		s = g
		t = y
		goto h
	}
	h = 326
	goto b
d:
	R = 326
	S = m.G1
	Fn7966(m, S+28055, R, S+1698)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		h = R
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	V = 326
	if U == 0 {
		ak = j
		al = V
		goto i
	}
	h = V
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
w:
	aD = m.G2
	i = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	c = Fn8124(m, aE, aD+4550, aF, f, aG, aH, aI)
	a = m.M
	if c != 0 {
		goto r
	}
	j = f
	goto d
o:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+152))
	K = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if K != 0 {
		f = K
		goto n
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		j = L
		goto d
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	j = O
	goto d
x:
	if d == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	if F < 1 {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ax != 28 {
		goto o
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[117]))) = H
	e = *(*int32)(unsafe.Add(a, uint32(G+835812+H<<2)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	ay = m.Env.PyObject_Init(m, e, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	f = e
	goto n
f:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	g = o
	goto e
g:
	w = 0
	as = m.G1
	at = Fn8112(m, l3, l1+l2<<2, b+64, w, b+60, l2, u, as+22485, w)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at < w {
		goto x
	}
	if l2 != 0 {
		g = d
		goto e
	}
	if d != 0 {
		g = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 22485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 98896
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+98279, b+32)
	a = m.M
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto g
s:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah <= 1073741823 {
		goto A
	}
	h = 327
	goto b
k:
	aN = m.Env.PyObject_VectorcallDict(m, r, Z, int32(-2147483646), int32(0))
	a = m.M
	y = aN
	goto v
t:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aK&8 == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ab = aL
	goto u
A:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	aj = 327
	if ai != 0 {
		h = aj
		goto b
	}
	ak = c
	al = aj
	goto i
}
func Fn8166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, af, b, ag, w, x, E, y, ah, ai, j, s, aj, ak, al, t int32
	var F, d, z, A, h, u, am, an, ao, G, H, ap, I, aq, J, ar int32
	var as, c, K, L, at, k, au, av, B, aw, ax, ay, e, N, az, aA int32
	var aB, aC, aD, C, O, P, Q, aE, l, R, S, T, v, i, aF, U int32
	var aG, V, aH, aI, n, W, X, Y, Z, aa, o, p, q, ab, aJ, f int32
	var g, ac, ad, ae, r int32
	var aK int64
	_, _ = al, ao
	D = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 65781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+98279, b)
	a = m.M
a:
	ae = m.G1
	Fn7966(m, ae+65559, 334, ae+1698)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	if f == 0 {
		r = g
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto e
c:
	Fn7932(m, o)
	a = m.M
	Fn7932(m, p)
	a = m.M
	ab = m.G1
	Fn7966(m, ab+65559, q, ab+1698)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aJ
	g = A
	goto b
d:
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
	if l == 0 {
		goto q
	}
	T = 337
	v = 0
	i = Fn8133(m, d, v, v)
	a = m.M
	if i != 0 {
		goto r
	}
	o = v
	p = 0
	q = T
	goto c
s:
	aE = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aE != 0)
	goto d
t:
	az = m.G31
	if e == az {
		goto k
	}
	aA = m.G30
	if e == aA {
		goto k
	}
	aB = m.G5
	if e != aB {
		goto u
	}
k:
	aC = m.G31
	C = base.B2i32(e == aC)
v:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Q = 0
	if C < Q {
		o = Q
		p = c
		q = z
		goto c
	}
	l = C
	goto d
m:
	o = 0
	p = N
	q = z
	goto c
w:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[126])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	c = ar
y:
	if c != 0 {
		goto z
	}
	o = h
	p = 0
	q = z
	goto c
A:
	if j == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	z = 336
	A = 0
	h = Fn8133(m, d, A, A)
	a = m.M
	if h != 0 {
		goto w
	}
	N = 0
	goto m
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto f
i:
	y = 0
	ah = m.G1
	ai = Fn8112(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+65781, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto A
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 65781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+98279, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
x:
	as = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	c = as
	goto y
z:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[127])))
	au = m.G5
	if k != au {
		goto D
	}
	av = m.G5
	if c == av {
		l = 1
		goto d
	}
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e != 0 {
		goto t
	}
	N = c
	goto m
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G35
	if B == aw {
		goto g
	}
	ax = m.G36
	if B != ax {
		goto E
	}
	if c != k {
		goto g
	}
	l = 1
	goto d
E:
	ay = m.G17
	if B != ay {
		goto g
	}
	if c != k {
		goto s
	}
	l = 1
	goto d
u:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aD
	goto v
q:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = d
		g = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = d
	g = aa
	goto b
r:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[128])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto F
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	n = aH
G:
	if n == 0 {
		o = v
		p = i
		q = T
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 1073741823 {
		goto H
	}
	f = d
	g = n
	goto b
F:
	aI = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	n = aI
	goto G
H:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = d
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = d
	g = n
	goto b
}
func Fn8171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ai, b, aj, y, z, G, A, ak, al, j, t, am, an, ao, u int32
	var H, c, ap, aq, ar, as, v, at, au, av, I, J, K, L, N, O int32
	var w, x, f, aw, P, ax, Q, ay, az, d, R, S, aA, o, aB, aC int32
	var B, aD, aE, aF, e, aG, aH, aI, aJ, aK, C, T, U, V, aL, p int32
	var W, X, Y, Z, aa, q, g, aM, ab, aN, ac, aO, aP, r, ad, ae int32
	var D, E, k, l, n, af, aQ, h, i, ag, ah, s int32
	var aR int64
	_, _ = ao, av
	F = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 22722
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+98279, b)
	a = m.M
a:
	N = m.G1
	Fn7966(m, N+22597, 373, N+1698)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
c:
	if i == 0 {
		s = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		s = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = h
	goto d
b:
	Fn7932(m, k)
	a = m.M
	Fn7932(m, l)
	a = m.M
	af = m.G1
	Fn7966(m, af+22597, n, af+1698)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = 0
	i = aQ
	goto c
g:
	k = D
	l = 0
	n = E
	goto b
k:
	if O == 0 {
		goto l
	}
	w = 375
	x = 0
	f = Fn8133(m, c, x, x)
	a = m.M
	if f != 0 {
		goto t
	}
	k = 0
	l = x
	n = w
	goto b
u:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto k
	}
	D = K
	E = 375
	goto g
v:
	if j == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	ap = m.G31
	if c == ap {
		goto m
	}
	aq = m.G30
	if c == aq {
		goto m
	}
	ar = m.G5
	if c != ar {
		goto u
	}
m:
	as = m.G31
	O = base.B2i32(c == as)
	goto k
i:
	if l2 != 1 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto h
j:
	A = 0
	ak = m.G1
	al = Fn8112(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, ak+22722, A)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < A {
		goto v
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 22722
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+98279, b+32)
	a = m.M
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto j
y:
	aa = 377
	q = 0
	g = Fn8133(m, c, q, q)
	a = m.M
	if g == q {
		D = q
		E = aa
		goto g
	}
	aM = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[129])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if ac == 0 {
		goto z
	}
	aO = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	r = aO
A:
	if r == 0 {
		k = q
		l = g
		n = aa
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		h = r
		i = c
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		h = r
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = r
	i = c
	goto c
l:
	Y = 0
	Z = m.Env.PyList_New(m, Y)
	a = m.M
	if Z != 0 {
		h = Z
		i = c
		goto c
	}
	D = Y
	E = 376
	goto g
t:
	aw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[126])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if Q == 0 {
		goto B
	}
	ay = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	d = ay
C:
	if d == 0 {
		k = f
		l = x
		n = w
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aA = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[130])))
	aB = m.G5
	if o != aB {
		goto D
	}
	aC = m.G5
	if d != aC {
		goto e
	}
	p = 0
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if p == 0 {
		goto y
	}
	goto l
B:
	az = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	d = az
	goto C
E:
	aL = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	p = base.B2i32(aL == 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, d, o, int32(3))
	a = m.M
	if e != 0 {
		goto F
	}
	k = 0
	l = d
	n = w
	goto b
D:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = m.G35
	if B == aD {
		goto e
	}
	aE = m.G36
	if B != aE {
		goto G
	}
	if d != o {
		goto e
	}
	p = 0
	goto f
G:
	aF = m.G17
	if B != aF {
		goto e
	}
	if d != o {
		goto E
	}
	p = 0
	goto f
F:
	aG = m.G31
	if e == aG {
		goto p
	}
	aH = m.G30
	if e == aH {
		goto p
	}
	aI = m.G5
	if e != aI {
		goto H
	}
p:
	aJ = m.G31
	C = base.B2i32(e == aJ)
I:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto q
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	V = 0
	if V <= C {
		p = C
		goto f
	}
	k = V
	l = d
	n = w
	goto b
H:
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aK
	goto I
z:
	aP = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	r = aP
	goto A
}
func Fn8172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ai, b, aj, y, z, G, A, ak, al, j, t, am, an, ao, u int32
	var H, c, ap, aq, ar, as, v, at, au, av, I, J, K, L, N, O int32
	var w, x, f, aw, P, ax, Q, ay, az, d, R, S, aA, o, aB, aC int32
	var B, aD, aE, aF, e, aG, aH, aI, aJ, aK, C, T, U, V, aL, p int32
	var W, X, Y, Z, aa, q, g, aM, ab, aN, ac, aO, aP, r, ad, ae int32
	var D, E, k, l, n, af, aQ, h, i, ag, ah, s int32
	var aR int64
	_, _ = ao, av
	F = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	aj = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == F {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 22485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, v+98279, b)
	a = m.M
a:
	N = m.G1
	Fn7966(m, N+22352, 379, N+1698)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
c:
	if i == 0 {
		s = h
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		s = h
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = h
	goto d
b:
	Fn7932(m, k)
	a = m.M
	Fn7932(m, l)
	a = m.M
	af = m.G1
	Fn7966(m, af+22352, n, af+1698)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = 0
	i = aQ
	goto c
g:
	k = D
	l = 0
	n = E
	goto b
k:
	if O == 0 {
		goto l
	}
	w = 381
	x = 0
	f = Fn8133(m, c, x, x)
	a = m.M
	if f != 0 {
		goto t
	}
	k = 0
	l = x
	n = w
	goto b
u:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if K <= L {
		O = L
		goto k
	}
	D = K
	E = 381
	goto g
v:
	if j == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	ap = m.G31
	if c == ap {
		goto m
	}
	aq = m.G30
	if c == aq {
		goto m
	}
	ar = m.G5
	if c != ar {
		goto u
	}
m:
	as = m.G31
	O = base.B2i32(c == as)
	goto k
i:
	if l2 != 1 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto h
j:
	A = 0
	ak = m.G1
	al = Fn8112(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, ak+22485, A)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < A {
		goto v
	}
	if l2 != 0 {
		c = j
		goto h
	}
	if j != 0 {
		c = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 22485
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 98896
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, t+98279, b+32)
	a = m.M
	goto a
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto j
y:
	aa = 383
	q = 0
	g = Fn8133(m, c, q, q)
	a = m.M
	if g == q {
		D = q
		E = aa
		goto g
	}
	aM = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[131])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if ac == 0 {
		goto z
	}
	aO = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	r = aO
A:
	if r == 0 {
		k = q
		l = g
		n = aa
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		h = r
		i = c
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		h = r
		i = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = r
	i = c
	goto c
l:
	Y = 0
	Z = m.Env.PyList_New(m, Y)
	a = m.M
	if Z != 0 {
		h = Z
		i = c
		goto c
	}
	D = Y
	E = 382
	goto g
t:
	aw = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[126])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if Q == 0 {
		goto B
	}
	ay = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, f, P)
	a = m.M
	d = ay
C:
	if d == 0 {
		k = f
		l = x
		n = w
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aA = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[130])))
	aB = m.G5
	if o != aB {
		goto D
	}
	aC = m.G5
	if d != aC {
		goto e
	}
	p = 0
f:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if p == 0 {
		goto y
	}
	goto l
B:
	az = m.Env.PyObject_GetAttr(m, f, P)
	a = m.M
	d = az
	goto C
E:
	aL = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	p = base.B2i32(aL == 0)
	goto f
e:
	e = m.Env.PyObject_RichCompare(m, d, o, int32(3))
	a = m.M
	if e != 0 {
		goto F
	}
	k = 0
	l = d
	n = w
	goto b
D:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = m.G35
	if B == aD {
		goto e
	}
	aE = m.G36
	if B != aE {
		goto G
	}
	if d != o {
		goto e
	}
	p = 0
	goto f
G:
	aF = m.G17
	if B != aF {
		goto e
	}
	if d != o {
		goto E
	}
	p = 0
	goto f
F:
	aG = m.G31
	if e == aG {
		goto p
	}
	aH = m.G30
	if e == aH {
		goto p
	}
	aI = m.G5
	if e != aI {
		goto H
	}
p:
	aJ = m.G31
	C = base.B2i32(e == aJ)
I:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto q
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	V = 0
	if V <= C {
		p = C
		goto f
	}
	k = V
	l = d
	n = w
	goto b
H:
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aK
	goto I
z:
	aP = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	r = aP
	goto A
}
func Fn8187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, af, b, ag, w, x, E, y, ah, ai, j, s, aj, ak, al, t int32
	var F, d, z, A, h, u, am, an, ao, G, H, ap, I, aq, J, ar int32
	var as, c, K, L, at, k, au, av, B, aw, ax, ay, e, N, az, aA int32
	var aB, aC, aD, C, O, P, Q, aE, l, R, S, T, v, i, aF, U int32
	var aG, V, aH, aI, n, W, X, Y, Z, aa, o, p, q, ab, aJ, f int32
	var g, ac, ad, ae, r int32
	var aK int64
	_, _ = al, ao
	D = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 65781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+98279, b)
	a = m.M
a:
	ae = m.G1
	Fn7966(m, ae+65469, 482, ae+1698)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	if f == 0 {
		r = g
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto e
c:
	Fn7932(m, o)
	a = m.M
	Fn7932(m, p)
	a = m.M
	ab = m.G1
	Fn7966(m, ab+65469, q, ab+1698)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aJ
	g = A
	goto b
d:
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
	if l == 0 {
		goto q
	}
	T = 485
	v = 0
	i = Fn8133(m, d, v, v)
	a = m.M
	if i != 0 {
		goto r
	}
	o = v
	p = 0
	q = T
	goto c
s:
	aE = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aE != 0)
	goto d
t:
	az = m.G31
	if e == az {
		goto k
	}
	aA = m.G30
	if e == aA {
		goto k
	}
	aB = m.G5
	if e != aB {
		goto u
	}
k:
	aC = m.G31
	C = base.B2i32(e == aC)
v:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Q = 0
	if C < Q {
		o = Q
		p = c
		q = z
		goto c
	}
	l = C
	goto d
m:
	o = 0
	p = N
	q = z
	goto c
w:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[126])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	c = ar
y:
	if c != 0 {
		goto z
	}
	o = h
	p = 0
	q = z
	goto c
A:
	if j == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	z = 484
	A = 0
	h = Fn8133(m, d, A, A)
	a = m.M
	if h != 0 {
		goto w
	}
	N = 0
	goto m
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto f
i:
	y = 0
	ah = m.G1
	ai = Fn8112(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+65781, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto A
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 65781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+98279, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
x:
	as = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	c = as
	goto y
z:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[132])))
	au = m.G5
	if k != au {
		goto D
	}
	av = m.G5
	if c == av {
		l = 1
		goto d
	}
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e != 0 {
		goto t
	}
	N = c
	goto m
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G35
	if B == aw {
		goto g
	}
	ax = m.G36
	if B != ax {
		goto E
	}
	if c != k {
		goto g
	}
	l = 1
	goto d
E:
	ay = m.G17
	if B != ay {
		goto g
	}
	if c != k {
		goto s
	}
	l = 1
	goto d
u:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aD
	goto v
q:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = d
		g = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = d
	g = aa
	goto b
r:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[128])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto F
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	n = aH
G:
	if n == 0 {
		o = v
		p = i
		q = T
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 1073741823 {
		goto H
	}
	f = d
	g = n
	goto b
F:
	aI = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	n = aI
	goto G
H:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = d
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = d
	g = n
	goto b
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, af, b, ag, w, x, E, y, ah, ai, j, s, aj, ak, al, t int32
	var F, d, z, A, h, u, am, an, ao, G, H, ap, I, aq, J, ar int32
	var as, c, K, L, at, k, au, av, B, aw, ax, ay, e, N, az, aA int32
	var aB, aC, aD, C, O, P, Q, aE, l, R, S, T, v, i, aF, U int32
	var aG, V, aH, aI, n, W, X, Y, Z, aa, o, p, q, ab, aJ, f int32
	var g, ac, ad, ae, r int32
	var aK int64
	_, _ = al, ao
	D = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	ag = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == D {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 58216
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 98896
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, u+98279, b)
	a = m.M
a:
	ae = m.G1
	Fn7966(m, ae+58096, 495, ae+1698)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	if f == 0 {
		r = g
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto e
c:
	Fn7932(m, o)
	a = m.M
	Fn7932(m, p)
	a = m.M
	ab = m.G1
	Fn7966(m, ab+58096, q, ab+1698)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = aJ
	g = A
	goto b
d:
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
	if l == 0 {
		goto q
	}
	T = 498
	v = 0
	i = Fn8133(m, d, v, v)
	a = m.M
	if i != 0 {
		goto r
	}
	o = v
	p = 0
	q = T
	goto c
s:
	aE = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aE != 0)
	goto d
t:
	az = m.G31
	if e == az {
		goto k
	}
	aA = m.G30
	if e == aA {
		goto k
	}
	aB = m.G5
	if e != aB {
		goto u
	}
k:
	aC = m.G31
	C = base.B2i32(e == aC)
v:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Q = 0
	if C < Q {
		o = Q
		p = c
		q = z
		goto c
	}
	l = C
	goto d
m:
	o = 0
	p = N
	q = z
	goto c
w:
	ap = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[126])))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if J == 0 {
		goto x
	}
	ar = m.T0[J].(func(*base.Module, int32, int32) int32)(m, h, I)
	a = m.M
	c = ar
y:
	if c != 0 {
		goto z
	}
	o = h
	p = 0
	q = z
	goto c
A:
	if j == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	z = 497
	A = 0
	h = Fn8133(m, d, A, A)
	a = m.M
	if h != 0 {
		goto w
	}
	N = 0
	goto m
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto f
i:
	y = 0
	ah = m.G1
	ai = Fn8112(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+58216, y)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto A
	}
	if l2 != 0 {
		d = j
		goto f
	}
	if j != 0 {
		d = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 58216
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 98896
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+98279, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto i
x:
	as = m.Env.PyObject_GetAttr(m, h, I)
	a = m.M
	c = as
	goto y
z:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[132])))
	au = m.G5
	if k != au {
		goto D
	}
	av = m.G5
	if c == av {
		l = 1
		goto d
	}
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e != 0 {
		goto t
	}
	N = c
	goto m
D:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = m.G35
	if B == aw {
		goto g
	}
	ax = m.G36
	if B != ax {
		goto E
	}
	if c != k {
		goto g
	}
	l = 1
	goto d
E:
	ay = m.G17
	if B != ay {
		goto g
	}
	if c != k {
		goto s
	}
	l = 1
	goto d
u:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	C = aD
	goto v
q:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		f = d
		g = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	f = d
	g = aa
	goto b
r:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[133])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if V == 0 {
		goto F
	}
	aH = m.T0[V].(func(*base.Module, int32, int32) int32)(m, i, U)
	a = m.M
	n = aH
G:
	if n == 0 {
		o = v
		p = i
		q = T
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W <= 1073741823 {
		goto H
	}
	f = d
	g = n
	goto b
F:
	aI = m.Env.PyObject_GetAttr(m, i, U)
	a = m.M
	n = aI
	goto G
H:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		f = d
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = d
	g = n
	goto b
}
func Fn8193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aa, b, ab, s, t, y, u, ac, ad, f, k, ae, af, ag, l int32
	var z, e, g, ah, ai, aj, n, ak, al, am, A, B, C, D, E, o int32
	var v, an, ao, ap, F, G, aq, ar, d, H, I, as, J, at, K, au int32
	var av, c, p, L, N, O, aw, ax, h, P, w, Q, R, S, ay, az int32
	var q, r, T, U, V, W, i, X, Y, Z, j int32
	var aA int64
	_, _ = ag, am
	x = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ab = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 43133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+98279, b)
	a = m.M
b:
	Z = m.G1
	Fn7966(m, Z+43008, 521, Z+1698)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	if e == 0 {
		j = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		j = i
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = i
	goto c
a:
	W = m.G1
	Fn7966(m, W+43008, 523, W+1698)
	a = m.M
	i = 0
	goto d
n:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	D = b + 68
	E = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[134])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	if v != an {
		goto p
	}
	F = 24
q:
	G = *(*int32)(unsafe.Add(a, uint32(o+F)))
	if G == 0 {
		goto i
	}
	aq = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, D, -2147483646, 0)
	a = m.M
	d = aq
r:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if d == 0 {
		goto a
	}
	as = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[135])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if K == 0 {
		goto s
	}
	au = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	c = au
t:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto u
	}
	if 1073741823 < p {
		goto k
	}
	L = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, ax, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto f
	}
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		R = w
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
w:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if h == 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[111])))
	q = m.Env.PyUnicode_Join(m, az, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == 0 {
		goto x
	}
	if 1073741823 < r {
		i = q
		goto d
	}
	T = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = q
	goto d
y:
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto n
	}
	ah = m.G1
	ai = m.G6
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+46286)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto e
h:
	u = 0
	ac = m.G1
	ad = Fn8112(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, ac+43133, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < u {
		goto y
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 43133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+98279, b+32)
	a = m.M
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
i:
	ar = m.Env.PyObject_VectorcallDict(m, o, D, int32(-2147483646), int32(0))
	a = m.M
	d = ar
	goto r
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if ao&8 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+28))
	F = ap
	goto q
s:
	av = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	c = av
	goto t
u:
	if 1073741823 < p {
		goto a
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
x:
	if 1073741823 < r {
		goto a
	}
	U = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn8212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aa, b, ab, s, t, y, u, ac, ad, f, k, ae, af, ag, l int32
	var z, e, g, ah, ai, aj, n, ak, al, am, A, B, C, D, E, o int32
	var v, an, ao, ap, F, G, aq, ar, d, H, I, as, J, at, K, au int32
	var av, c, p, L, N, O, aw, ax, h, P, w, Q, R, S, ay, az int32
	var q, r, T, U, V, W, i, X, Y, Z, j int32
	var aA int64
	_, _ = ag, am
	x = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ab = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 43133
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 98896
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+98279, b)
	a = m.M
b:
	Z = m.G1
	Fn7966(m, Z+43049, 668, Z+1698)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
d:
	if e == 0 {
		j = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		j = i
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = i
	goto c
a:
	W = m.G1
	Fn7966(m, W+43049, 670, W+1698)
	a = m.M
	i = 0
	goto d
n:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	D = b + 68
	E = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[134])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	if v != an {
		goto p
	}
	F = 24
q:
	G = *(*int32)(unsafe.Add(a, uint32(o+F)))
	if G == 0 {
		goto i
	}
	aq = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, D, -2147483646, 0)
	a = m.M
	d = aq
r:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if d == 0 {
		goto a
	}
	as = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[135])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if K == 0 {
		goto s
	}
	au = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	c = au
t:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto u
	}
	if 1073741823 < p {
		goto k
	}
	L = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, ax, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto f
	}
	w = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		R = w
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
w:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if h == 0 {
		goto a
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[111])))
	q = m.Env.PyUnicode_Join(m, az, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if q == 0 {
		goto x
	}
	if 1073741823 < r {
		i = q
		goto d
	}
	T = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = q
	goto d
y:
	if f == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 0 {
		goto n
	}
	ah = m.G1
	ai = m.G6
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+46286)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto e
h:
	u = 0
	ac = m.G1
	ad = Fn8112(m, l3, l1+l2<<2, b+64, u, b+60, l2, s, ac+43133, u)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad < u {
		goto y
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 43133
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 98896
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+98279, b+32)
	a = m.M
	goto b
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
i:
	ar = m.Env.PyObject_VectorcallDict(m, o, D, int32(-2147483646), int32(0))
	a = m.M
	d = ar
	goto r
p:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if ao&8 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+28))
	F = ap
	goto q
s:
	av = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	c = av
	goto t
u:
	if 1073741823 < p {
		goto a
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
x:
	if 1073741823 < r {
		goto a
	}
	U = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
}
func Fn8232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, F, ao, n, G, u, H, v, I, w, ap, aq, x, J, y int32
	var K, o, ar, as, at, z, au, av, L, A, B, N, aw, O, P, C int32
	var g, h, ax, ay, az, aA, Q, D, c, aB, aC, R, S, d, aD, T int32
	var aE, U, aF, aG, e, V, p, W, X, Y, Z, aa, ab, ac, E, ad int32
	var i, j, ae, af, f, q, ag, ah, k, r, aH, aI, aJ, s, ai, aj int32
	var t, ak, al, am, l int32
	var aK int64
	_, _ = at, aJ
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	aK = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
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
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto j
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24710
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+98279, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	am = m.G1
	Fn7966(m, am+70871, 878, am+1698)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 70936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+98279, b+32)
	a = m.M
	goto b
q:
	k = g + 2
	goto a
r:
	k = g + 3
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G17
	if aB != aC {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		d = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
	d = c
k:
	aD = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[139])))
	aE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if U == 0 {
		goto t
	}
	aF = m.T0[U].(func(*base.Module, int32, int32) int32)(m, D, T)
	a = m.M
	e = aF
u:
	if e != 0 {
		goto v
	}
	V = d
w:
	aa = 0
	ab = V
x:
	Fn7932(m, ab)
	a = m.M
	Fn7932(m, aa)
	a = m.M
	ac = m.G1
	Fn7966(m, ac+70871, 880, ac+1698)
	a = m.M
	E = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == E {
		f = E
		goto g
	}
	i = E
	j = ad
h:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		f = i
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		f = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = i
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		l = f
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		l = f
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = f
	goto d
l:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
z:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if aw == 0 {
		k = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto z
	}
	C = O
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = C
	h = b + 72 + C<<2
A:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if ax == 0 {
		k = g
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ay != 0 {
		goto B
	}
	k = g + 1
	goto a
n:
	z = 0
	au = m.G1
	av = Fn8112(m, l3, G, b+56, z, b+72, l2, n, au+70936, z)
	a = m.M
	if av < z {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	ap = m.G1
	aq = Fn8112(m, l3, G, b+56, w, b+72, l2, n, ap+70936, w)
	a = m.M
	if aq < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
B:
	az = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if az == 0 {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aA == 0 {
		goto r
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto A
	}
	goto e
v:
	p = m.Env.PyNumber_Add(m, d, e)
	a = m.M
	if p == 0 {
		aa = e
		ab = d
		goto x
	}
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
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		i = p
		j = c
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		i = p
		j = c
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = p
	j = c
	goto h
s:
	S = m.Env.PyObject_Str(m, c)
	a = m.M
	if S != 0 {
		d = S
		goto k
	}
	V = 0
	goto w
t:
	aG = m.Env.PyObject_GetAttr(m, D, T)
	a = m.M
	e = aG
	goto u
}
func Fn8236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aj, b, ak, u, v, A, w, al, am, e, o, an, ao, ap, p int32
	var B, c, aq, C, ar, D, as, q, at, au, av, E, F, aw, d, ax int32
	var G, ay, H, az, aA, f, x, I, J, aB, aC, g, K, L, aD, N int32
	var aE, O, aF, aG, h, i, j, r, P, Q, s, R, S, T, U, V int32
	var W, aH, aI, t, X, Y, Z, aa, ab, ac, ad, ae, y, af, k, l int32
	var ag, ah, ai, n int32
	var aJ int64
	_, _ = ap, av
	z = 0
	aj = m.G0
	b = aj - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ak = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == z {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 9907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 98896
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, q+98279, b)
	a = m.M
a:
	ai = m.G1
	Fn7966(m, ai+9871, 920, ai+1698)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
h:
	if d == 0 {
		goto b
	}
	ax = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[141])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if H == 0 {
		goto s
	}
	az = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	f = az
t:
	x = 0
	if f == x {
		j = d
		r = x
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[142])))
	g = m.Env.PyNumber_Add(m, f, aC)
	a = m.M
	if g != 0 {
		goto u
	}
	s = f
v:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b:
	ae = m.G1
	Fn7966(m, ae+9871, 921, ae+1698)
	a = m.M
	y = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == y {
		n = y
		goto c
	}
	k = af
	l = y
j:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		n = l
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = l
	goto c
w:
	aw = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = aw
	goto h
x:
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	aq = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[140])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if D == 0 {
		goto w
	}
	as = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = as
	goto h
f:
	if l2 != 1 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	c = p
	goto e
g:
	w = 0
	al = m.G1
	am = Fn8112(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, al+9907, w)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am < w {
		goto x
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 9907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 98896
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+98279, b+32)
	a = m.M
	goto a
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto g
s:
	aA = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	f = aA
	goto t
A:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	t = Fn7958(m, aI, b+60, -2147483647)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if t == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		k = c
		l = ab
		goto j
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	k = c
	l = ad
	goto j
d:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto o
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if r == 0 {
		goto b
	}
	s = r
	goto v
u:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto p
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aD = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[126])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if O == 0 {
		goto B
	}
	aF = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	h = aF
C:
	if h == 0 {
		j = g
		r = x
		goto d
	}
	i = Fn8185(m, g, h, 0)
	a = m.M
	if i != 0 {
		goto A
	}
	j = g
	r = h
	goto d
B:
	aG = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	h = aG
	goto C
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, A, ah, k, B, r, C, s, D, ai, aj, t, E, u, F int32
	var l, ak, al, am, an, ao, G, v, w, H, ap, I, J, x, d, e int32
	var aq, ar, as, at, K, L, au, y, av, z, aw, h, N, O, ax, ay int32
	var az, P, c, aA, Q, R, S, T, U, V, W, aB, f, g, X, Y int32
	var n, Z, aa, i, o, aC, aD, aE, p, ab, ac, q, ad, ae, af, j int32
	var aF int64
	_, _ = am, aE
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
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
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 24445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	af = m.G1
	Fn8725(m, af+24431, 167, af+801)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 24445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+98279, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	L = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[147])))
	aw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, z, aw)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	c = h
j:
	aA = m.Env.PyObject_SetItem(m, c, y, au)
	a = m.M
	if aA < 0 {
		V = c
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = y
		g = S
		goto m
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = y
	g = U
m:
	if f == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		j = g
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = g
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == 0 {
		i = v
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
	d = x
	e = b + 72 + x<<2
w:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq == 0 {
		i = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ar != 0 {
		goto x
	}
	i = d + 1
	goto a
o:
	an = m.G1
	ao = Fn8772(m, l3, B, b+56, b+72, l2, k, an+24445)
	a = m.M
	if ao < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ai = m.G1
	aj = Fn8772(m, l3, B, b+56, b+72, l2, k, ai+24445)
	a = m.M
	if aj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
x:
	as = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if at == 0 {
		goto s
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto w
	}
	goto e
k:
	Fn8710(m, V)
	a = m.M
	W = m.G1
	Fn8725(m, W+24431, 173, W+801)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = aB
	g = 0
	goto m
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	ax = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn8727(m, z)
	a = m.M
	if P != 0 {
		c = P
		goto j
	}
D:
	V = 0
	goto k
}
func Fn8784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, b, A, ah, k, B, r, C, s, D, ai, aj, t, E, u, F int32
	var l, ak, al, am, an, ao, G, v, w, H, ap, I, J, x, d, e int32
	var aq, ar, as, at, K, L, au, y, av, z, aw, h, N, O, ax, ay int32
	var az, P, c, aA, Q, R, S, T, U, V, W, aB, f, g, X, Y int32
	var n, Z, aa, i, o, aC, aD, aE, p, ab, ac, q, ad, ae, af, j int32
	var aF int64
	_, _ = am, aE
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	aF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[149])))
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
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 75278
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	af = m.G1
	Fn8725(m, af+75264, 176, af+801)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 75278
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+98279, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	L = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[150])))
	aw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, z, aw)
	a = m.M
	if h == 0 {
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		c = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	c = h
j:
	aA = m.Env.PyObject_SetItem(m, c, y, au)
	a = m.M
	if aA < 0 {
		V = c
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		f = y
		g = S
		goto m
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	f = y
	g = U
m:
	if f == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = g
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		j = g
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = g
	goto d
n:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if ap == 0 {
		i = v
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
	d = x
	e = b + 72 + x<<2
w:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq == 0 {
		i = d
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ar != 0 {
		goto x
	}
	i = d + 1
	goto a
o:
	an = m.G1
	ao = Fn8772(m, l3, B, b+56, b+72, l2, k, an+75278)
	a = m.M
	if ao < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ai = m.G1
	aj = Fn8772(m, l3, B, b+56, b+72, l2, k, ai+75278)
	a = m.M
	if aj < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
x:
	as = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if at == 0 {
		goto s
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto w
	}
	goto e
k:
	Fn8710(m, V)
	a = m.M
	W = m.G1
	Fn8725(m, W+75264, 183, W+801)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = aB
	g = 0
	goto m
t:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	ax = m.G11
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn8727(m, z)
	a = m.M
	if P != 0 {
		c = P
		goto j
	}
D:
	V = 0
	goto k
}
func Fn9205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, av, K, h, f, aw, L, ax, ay, c, N, az int32
	var aA, n, O, y, P, Q, R, S, T, U, V, W, X, g, Y, Z int32
	var aa, ab, i, o, aB, aC, aD, p, ac, ad, q, ae, af, ag, j int32
	var aE int64
	_, _ = an, aD
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aE = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 23660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24710
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+98279, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	ag = m.G1
	Fn9098(m, ag+23627, 123, ag+1671)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 23660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24710
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+98279, b+32)
	a = m.M
	goto b
r:
	i = d + 2
	goto a
s:
	i = d + 3
	goto a
e:
	av = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[153])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto t
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = ax
u:
	if c == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	y = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		Q = y
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
w:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if n == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
l:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if h == 0 {
		j = g
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		j = g
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
o:
	ao = m.G1
	ap = Fn9184(m, l3, A, b+56, b+72, l2, k, ao+23660)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn9184(m, l3, A, b+56, b+72, l2, k, aj+23660)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto s
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
t:
	ay = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = ay
	goto u
j:
	X = m.G1
	Fn9098(m, X+23627, 124, X+1671)
	a = m.M
	g = 0
	goto l
}
func Fn9221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, b, u, v, w, as, at, d, x, y, l, au, av, aw, ax, z int32
	var A, B, C, D, E, F, G, ay, p, az, i, H, I, aA, aB, aC int32
	var J, f, aD, K, aE, L, aF, aG, c, N, O, g, P, aH, aI, aJ int32
	var Q, R, S, T, j, aK, aL, q, r, U, V, W, X, h, k, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, aM, aN, aO, s, ak int32
	var al, n, am, an, t, ao, ap, e, aq, o int32
	_, _ = aJ, aO
	ar = m.G0
	b = ar - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
q:
	w = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if w == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	d = m.Env.PyObject_VectorcallMethod(m, at, b+20, int32(-2147483646), int32(0))
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
f:
	l = 333
	if d == 0 {
		e = l
		goto a
	}
	au = m.G31
	if d == au {
		goto g
	}
	av = m.G30
	if d == av {
		goto g
	}
	aw = m.G5
	if d != aw {
		goto s
	}
g:
	ax = m.G31
	A = base.B2i32(d == ax)
t:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if A != 0 {
		goto u
	}
	D = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		o = D
		goto c
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = E + 1
	o = F
c:
	m.G0 = b + 32
	return o
a:
	aq = m.G1
	Fn9098(m, aq+50749, e, aq+1671)
	a = m.M
	o = 0
	goto c
d:
	t = 335
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		e = t
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		e = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = t
	goto a
b:
	e = 335
	goto a
i:
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if c != 0 {
		goto d
	}
	goto b
r:
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 30571
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, aj+63452, b)
	a = m.M
	s = 333
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ak {
		e = s
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = al
	if al != 0 {
		e = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	e = s
	goto a
v:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		e = l
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = l
	goto a
s:
	z = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if z < 0 {
		goto v
	}
	A = z
	goto t
u:
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[156])))
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[157])))
	az = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ay, p, az)
	a = m.M
	if i == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		f = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	f = i
k:
	aD = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[158])))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if L == 0 {
		goto x
	}
	aF = m.T0[L].(func(*base.Module, int32, int32) int32)(m, f, K)
	a = m.M
	c = aF
y:
	if c == 0 {
		n = f
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	g = *(*int32)(unsafe.Add(a, uint32(u)+88))
	if g != 0 {
		goto z
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P + 30571
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, P+63452, b+16)
	a = m.M
	goto d
w:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto A
	}
	aA = m.G11
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_GivenExceptionMatches(m, I, aB)
	a = m.M
	if aC == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	J = Fn9101(m, p)
	a = m.M
	if J == 0 {
		goto b
	}
	f = J
	goto k
x:
	aG = m.Env.PyObject_GetAttr(m, f, K)
	a = m.M
	c = aG
	goto y
z:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
B:
	R = m.Env.PyObject_Size(m, g)
	a = m.M
	if R == -1 {
		n = g
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	j = m.Env.PyLong_FromSsize_t(m, R)
	a = m.M
	if j == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G43
	if aK == aL {
		goto C
	}
	h = 0
	k = c
	Y = b + 24
	Z = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	aa = Fn9090(m, k, Y, Z)
	a = m.M
	if h == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if aa == 0 {
		goto b
	}
	o = aa
	goto c
C:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = U + 1
E:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = V + 1
F:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	h = r
	k = q
	Y = b + 20
	Z = 3
	goto D
}
func Fn9385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, C, aj, o, D, u, E, v, F, ak, al, w, G, x, H int32
	var p, am, an, ao, ap, aq, I, y, z, J, ar, K, L, A, g, h int32
	var as, at, au, av, N, i, d, aw, ax, O, P, Q, c, ay, az, aA int32
	var B, aB, aC, aD, aE, aF, aG, aH, aI, R, S, T, U, V, W, e int32
	var X, Y, j, k, Z, aa, f, q, ab, ac, l, r, aJ, aK, aL, s int32
	var ad, ae, t, af, ag, ah, n int32
	var aM int64
	_, _ = ao, aL
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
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
	D = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 24710
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, p+98279, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	ah = m.G1
	Fn9254(m, ah+87722, 264, ah+1766)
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
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 87864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 24710
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+98279, b+32)
	a = m.M
	goto b
s:
	l = g + 2
	goto a
t:
	l = g + 3
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G17
	if aw != ax {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		c = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
	c = d
m:
	ay = m.G5
	if c != ay {
		goto v
	}
	az = m.G5
	aA = m.G31
	if i != az {
		goto f
	}
	e = aA
g:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		j = e
		k = d
		goto i
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		j = e
		k = d
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = e
	k = d
i:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		f = j
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		f = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = j
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		n = f
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		n = f
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = f
	goto d
n:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto w
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
x:
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if ar == 0 {
		l = y
		goto a
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto x
	}
	A = K
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = A
	h = b + 72 + A<<2
y:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if as == 0 {
		l = g
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if at != 0 {
		goto z
	}
	l = g + 1
	goto a
p:
	ap = m.G1
	aq = Fn9343(m, l3, D, b+56, b+72, l2, o, ap+87864)
	a = m.M
	if aq < 0 {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	ak = m.G1
	al = Fn9343(m, l3, D, b+56, b+72, l2, o, ak+87864)
	a = m.M
	if al < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto l
z:
	au = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if au == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if av == 0 {
		goto t
	}
	N = g + 4
	if N != 2 {
		g = N
		h = h + 16
		goto y
	}
	goto e
o:
	Fn9232(m, T)
	a = m.M
	U = m.G1
	Fn9254(m, U+87722, 268, U+1766)
	a = m.M
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W != 0 {
		j = V
		k = W
		goto i
	}
	f = V
	goto j
u:
	P = 0
	Q = m.Env.PyObject_Str(m, d)
	a = m.M
	if Q == P {
		T = P
		goto o
	}
	c = Q
	goto m
f:
	S = m.Env.PyObject_RichCompare(m, i, c, int32(2))
	a = m.M
	if S != 0 {
		e = S
		goto g
	}
	T = c
	goto o
v:
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = m.G35
	if B == aB {
		goto f
	}
	aC = m.G36
	if B != aC {
		goto E
	}
	aD = m.G31
	if i == c {
		e = aD
		goto g
	}
	goto f
E:
	aE = m.G17
	if B != aE {
		goto f
	}
	aF = m.G31
	if i == c {
		e = aF
		goto g
	}
	aG = m.G30
	aH = m.G31
	aI = m.Env.PyUnicode_Equal(m, i, c)
	a = m.M
	if aI != 0 {
		goto F
	}
	R = aG
G:
	e = R
	goto g
F:
	R = aH
	goto G
}
