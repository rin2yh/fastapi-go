//go:build !arm64 && !amd64

package p129

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p128"
	"unsafe"
)

func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aL = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 72361
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+102398, b)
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
	Fn359(m, as+72129, 123, as+2146)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 72361
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+102398, b+32)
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
	G = Fn500(m, l0, f, g, h, i, c)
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
	aC = Fn490(m, l3, H, b+64, c, b+96, l2, l, aB+72361, 1)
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
	ax = Fn490(m, l3, H, b+64, c, b+96, l2, l, aw+72361, 1)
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
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, am, b, an, x, y, F, z, ao, ap, h, l, aq, ar, as, n int32
	var G, g, at, H, au, I, av, o, aw, ax, ay, J, K, az, c, i int32
	var A, aA, L, N, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, p int32
	var O, aM, q, B, P, e, aN, Q, aO, R, aP, aQ, d, C, aR, S int32
	var T, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, r, a3, D, s int32
	var U, f, V, a4, a5, W, a6, a7, X, Y, Z, aa, ab, ac, ad, t int32
	var u, v, ae, af, ag, ah, ai, j, w, aj, ak, al, k int32
	var a8 int64
	_, _ = as, ay
	E = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	an = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == E {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+102398, b)
	a = m.M
a:
	al = m.G1
	Fn632(m, al+83907, 628, al+1605)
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
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = m.G11
	if A != aA {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L <= 1073741823 {
		goto s
	}
	e = c
d:
	aN = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[6])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if R == 0 {
		goto t
	}
	aP = m.T0[R].(func(*base.Module, int32, int32) int32)(m, g, Q)
	a = m.M
	d = aP
u:
	if d != 0 {
		goto v
	}
	ad = 0
w:
	t = e
	u = 0
	v = ad
c:
	Fn602(m, u)
	a = m.M
	Fn602(m, t)
	a = m.M
	Fn602(m, v)
	a = m.M
	ae = m.G1
	Fn632(m, ae+83907, 629, ae+1605)
	a = m.M
	j = i
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		k = j
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		k = j
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = j
	goto b
y:
	az = m.Env.PyObject_GetAttr(m, g, H)
	a = m.M
	c = az
	goto i
z:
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
e:
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[4])))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto y
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	c = av
	goto i
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto e
h:
	z = 0
	ao = m.G1
	ap = Fn760(m, l3, l1+l2<<2, b+64, z, b+60, l2, x, ao+84154, z)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < z {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 84154
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+102398, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto h
C:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	j = ac
	goto x
l:
	if 1073741823 < B {
		e = q
		goto d
	}
	P = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		e = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = q
	goto d
r:
	aB = m.G25
	if A != aB {
		goto D
	}
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+44))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = aE
m:
	if p != 0 {
		goto E
	}
	O = 0
	t = O
	u = c
	v = O
	goto c
s:
	N = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	q = c
	B = N
	goto l
D:
	aF = m.G22
	if A == aF {
		aG = m.G22
		aH = *(*int32)(unsafe.Add(a, uint32(aG)+44))
		aI = m.T0[aH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = aI
		goto m
	}
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	aL = m.Env.PyObject_Format(m, c, aK)
	a = m.M
	p = aL
	goto m
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	q = p
	B = aM
	goto l
t:
	aQ = m.Env.PyObject_GetAttr(m, g, Q)
	a = m.M
	d = aQ
	goto u
v:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G11
	if C != aR {
		goto F
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S <= 1073741823 {
		goto G
	}
	f = d
f:
	V = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = 25
	Z = 31
	aa = 2
	ab = 7
	ac = Fn754(m, b+64, 4, a6+a7+3, X<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(X)>>(uint(aa)%32))&ab|(W<<(uint(Y)%32)>>(uint(Z)%32)+int32(uint32(W)>>(uint(aa)%32))&ab))
	a = m.M
	if ac != 0 {
		goto C
	}
	ad = f
	goto w
n:
	if 1073741823 < D {
		f = s
		goto f
	}
	U = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		f = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = s
	goto f
F:
	aS = m.G25
	if C != aS {
		goto H
	}
	aT = m.G25
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	r = aV
o:
	if r != 0 {
		goto I
	}
	t = e
	u = d
	v = 0
	goto c
G:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	D = T
	s = d
	goto n
H:
	aW = m.G22
	if C == aW {
		aX = m.G22
		aY = *(*int32)(unsafe.Add(a, uint32(aX)+44))
		aZ = m.T0[aY].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		r = aZ
		goto o
	}
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5])))
	a2 = m.Env.PyObject_Format(m, d, a1)
	a = m.M
	r = a2
	goto o
I:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	D = a3
	s = r
	goto n
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 70885
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 102944
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+102398, b+16)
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
	Fn956(m, an+70866, 432, an+2608)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 70885
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, Y+94253, b+80)
	a = m.M
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z = Fn1125(m, i, e, f, g, c, d, h)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 70885
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 102944
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+102398, b+48)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 70885
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, y+94253, b)
	a = m.M
	goto a
m:
	ap = m.G1
	aq = Fn1096(m, l3, l1+l2<<2, b+96, b+128, l2, w, ap+70885)
	a = m.M
	if aq < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if D != 0 {
		c = D
		goto w
	}
	ar = m.G24
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto x
	}
	as = m.G24
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
x:
	F = m.G24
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
func Fn1141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 69287
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 102944
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+102398, b+16)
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
	Fn956(m, an+69268, 681, an+2608)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 69287
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, Y+94253, b+80)
	a = m.M
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z = Fn1142(m, i, e, f, g, c, d, h)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 69287
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 102944
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+102398, b+48)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 69287
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, y+94253, b)
	a = m.M
	goto a
m:
	ap = m.G1
	aq = Fn1096(m, l3, l1+l2<<2, b+96, b+128, l2, w, ap+69287)
	a = m.M
	if aq < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if D != 0 {
		c = D
		goto w
	}
	ar = m.G24
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto x
	}
	as = m.G24
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
x:
	F = m.G24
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
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 69994
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 102944
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+102398, b+16)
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
	Fn956(m, an+69975, 826, an+2608)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 69994
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, Y+94253, b+80)
	a = m.M
	goto a
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	z = Fn1146(m, i, e, f, g, c, d, h)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l + 69994
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l + 102944
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, l+102398, b+48)
	a = m.M
	goto a
l:
	if l2 != 1 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 69994
	aw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, y+94253, b)
	a = m.M
	goto a
m:
	ap = m.G1
	aq = Fn1096(m, l3, l1+l2<<2, b+96, b+128, l2, w, ap+69994)
	a = m.M
	if aq < 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if D != 0 {
		c = D
		goto w
	}
	ar = m.G24
	E = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < E {
		goto x
	}
	as = m.G24
	*(*int32)(unsafe.Add(a, uint32(as))) = E + 1
x:
	F = m.G24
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
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, as, at, D, au, av, aw, E, ax, q, ay, d, F, G, az, aA int32
	var aB, H, I, aC, r, aD, e, J, K, aE, aF, aG, L, N, aH, s int32
	var aI, f, O, P, aJ, aK, aL, Q, aM, R, t, aN, S, aO, aP, u int32
	var g, T, U, aQ, V, v, aR, W, aS, aT, w, h, X, Y, x, Z int32
	var aU, aa, i, ab, ac, aV, ad, y, aW, ae, aX, aY, z, j, af, ag int32
	var ah, ai, aj, A, k, ak, al, B, l, am, an, C, n, ao, ap, b int32
	var o, aZ, aq, p, ar int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	case 6:
		goto v
	case 7:
		goto w
	default:
		ar = 0
	}
x:
	return ar
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1328(m, l0)
	a = m.M
	ar = p
	goto x
a:
	o = 0
	Fn1261(m, o)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == o {
		p = o
		goto b
	}
	aq = m.G1
	Fn1532(m)
	a = m.M
	Fn1309(m, aq+82517, b, aq+1774)
	a = m.M
	p = o
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return C
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return B
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	return A
w:
	if l2 != 0 {
		goto y
	}
	b = 1011
	goto a
v:
	if l2 != 0 {
		goto z
	}
	b = 1010
	goto a
u:
	if l2 != 0 {
		goto A
	}
	b = 1009
	goto a
t:
	if l2 != 0 {
		goto B
	}
	b = 1008
	goto a
s:
	if l2 != 0 {
		goto C
	}
	b = 1007
	goto a
r:
	if l2 != 0 {
		goto D
	}
	b = 1006
	goto a
q:
	if l2 != 0 {
		goto E
	}
	b = 1005
	goto a
p:
	at = m.G5
	if l2 == at {
		goto F
	}
	D = 1003
	if l2 == 0 {
		b = D
		goto a
	}
	au = m.G1
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+26685)
	a = m.M
	b = D
	goto a
F:
	E = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[15])))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, ax, q, ay)
	a = m.M
	if d == 0 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		C = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
	C = d
	goto c
G:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto m
	}
	az = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, G, aA)
	a = m.M
	if aB != 0 {
		goto H
	}
	b = 1005
	goto a
m:
	H = Fn1312(m, q)
	a = m.M
	if H != 0 {
		C = H
		goto c
	}
	b = 1005
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
E:
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	r = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = m.Env.X_PyDict_GetItem_KnownHash(m, aC, r, aD)
	a = m.M
	if e == 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		B = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	B = e
	goto e
I:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto n
	}
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, K, aF)
	a = m.M
	if aG != 0 {
		goto J
	}
	b = 1006
	goto a
n:
	L = Fn1312(m, r)
	a = m.M
	if L != 0 {
		B = L
		goto e
	}
	b = 1006
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
D:
	N = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	s = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[17])))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aH, s, aI)
	a = m.M
	if f == 0 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		A = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	A = f
	goto g
K:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto o
	}
	aJ = m.G17
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, P, aK)
	a = m.M
	if aL != 0 {
		goto L
	}
	b = 1007
	goto a
o:
	Q = Fn1312(m, s)
	a = m.M
	if Q != 0 {
		A = Q
		goto g
	}
	b = 1007
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	aM = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[18])))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if S == 0 {
		goto M
	}
	aO = m.T0[S].(func(*base.Module, int32, int32) int32)(m, t, R)
	a = m.M
	u = aO
N:
	if u != 0 {
		goto O
	}
	b = 1008
	goto a
M:
	aP = m.Env.PyObject_GetAttr(m, t, R)
	a = m.M
	u = aP
	goto N
O:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	return u
B:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[19])))
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto P
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, v, V)
	a = m.M
	w = aS
Q:
	if w != 0 {
		goto R
	}
	b = 1009
	goto a
P:
	aT = m.Env.PyObject_GetAttr(m, v, V)
	a = m.M
	w = aT
	goto Q
R:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	return w
A:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		aa = x
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = aU
S:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	return aa
z:
	aV = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[20])))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ae == 0 {
		goto T
	}
	aX = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, y, ad)
	a = m.M
	z = aX
U:
	if z != 0 {
		goto V
	}
	b = 1011
	goto a
T:
	aY = m.Env.PyObject_GetAttr(m, y, ad)
	a = m.M
	z = aY
	goto U
V:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	return z
y:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		p = ah
		goto b
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	p = aj
	goto b
}
func Fn2083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aq, b, ar, v, w, A, x, as, at, f, p, au, av, aw, q int32
	var B, c, C, D, ax, ay, e, E, F, G, r, H, az, I, J, k int32
	var aA, s, aB, aC, aD, K, L, aE, N, O, P, Q, R, g, S, aF int32
	var l, aG, aH, aI, aJ, aK, d, T, U, V, W, aL, aM, X, aN, aO int32
	var aP, n, Y, Z, aa, aQ, aR, ab, h, ac, ad, aS, aT, t, u, ae int32
	var af, ag, ah, ai, aj, ak, al, y, am, i, j, an, ao, o int32
	var aU, ap int64
	_, _, _, _ = aw, aA, aD, aR
	z = 0
	aq = m.G0
	b = aq - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ar = m.G1
	aU = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == z {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 42797
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+102398, b)
	a = m.M
a:
	R = m.G1
	Fn1902(m, R+42779, 314, R+1577)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		o = i
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = i
	goto c
b:
	al = m.G1
	Fn1902(m, al+42779, 315, al+1577)
	a = m.M
	y = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am == y {
		o = y
		goto c
	}
	i = y
	j = am
	goto d
i:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto b
	}
	ak = d
	goto i
u:
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		i = t
		j = c
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		i = t
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = t
	j = c
	goto d
k:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af == 0 {
		ak = u
		goto i
	}
	goto b
v:
	aQ = m.G5
	aR = Fn1920(m, d, aQ, b+56)
	a = m.M
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(ab)
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h == ab {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[31])))
	t = m.Env.PyUnicode_Join(m, aT, h)
	a = m.M
	if t != 0 {
		goto u
	}
	u = h
	goto k
e:
	Y = m.G1
	Fn1902(m, Y+25148, 315, Y+1577)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	u = e
	goto k
n:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
w:
	aF = m.G2
	l = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[26])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	d = Fn2085(m, aG, aF+991, aH, g, aI, aJ, aK)
	a = m.M
	if d == 0 {
		n = g
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto p
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aM)
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	if aL == X {
		goto v
	}
	aN = m.G1
	aO = m.G35
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+45484)
	a = m.M
	goto j
q:
	aE = *(*int32)(unsafe.Add(a, uint32(r)+152))
	N = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if N != 0 {
		g = N
		goto n
	}
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		n = O
		goto e
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	n = Q
	goto e
x:
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
y:
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto r
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if e == 0 {
		goto b
	}
	G = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[25])))
	if H < 1 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if az != 16 {
		goto q
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[25]))) = J
	k = *(*int32)(unsafe.Add(a, uint32(I+876036+J<<2)+2652))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(k))) = ap
	aA = m.Env.PyObject_Init(m, k, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	g = k
	goto n
g:
	if l2 != 1 {
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto f
h:
	x = 0
	as = m.G1
	at = Fn2040(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, as+42797, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if at < x {
		goto x
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 42797
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+102398, b+32)
	a = m.M
	goto a
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto h
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, az, b, aA, x, y, K, z, aB, aC, n, r, aD, aE, aF, s int32
	var L, e, A, d, N, aG, aH, O, P, Q, t, aI, aJ, aK, R, S int32
	var T, u, aL, U, B, c, v, f, j, aM, aN, V, aO, C, W, D int32
	var X, E, Y, F, Z, aa, aP, aQ, aR, ab, ac, ad, ae, G, k, H int32
	var af, ag, ah, ai, aj, ak, aS, aT, aU, aV, g, aW, I, aX, aY, al int32
	var am, o, p, an, ao, h, i, ap, aq, ar, as, at, au, av, l, w int32
	var aw, ax, ay, q int32
	var aZ int64
	_, _ = aF, aK
	J = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aA = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == J {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 18574
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 102944
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+102398, b)
	a = m.M
a:
	ay = m.G1
	Fn1902(m, ay+18454, 455, ay+1577)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = l
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		q = l
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		q = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = l
	goto e
d:
	av = m.G1
	Fn1902(m, av+18454, 456, av+1577)
	a = m.M
	l = A
	goto c
b:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if h == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto d
h:
	f = 0
	j = B
n:
	if v != 0 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM != aN {
		goto z
	}
	if V <= j {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aO+j<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W < 1073741824 {
		E = C
		Y = W
		goto o
	}
	F = C
p:
	k = F
	H = j + 1
A:
	if f == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	if aj == 0 {
		goto q
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		goto q
	}
	aS = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	g = aS
r:
	if g != 0 {
		goto B
	}
	o = k
	p = 0
s:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = c
		i = p
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		h = c
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = c
	i = p
	goto b
C:
	T = 0
	u = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if u != 0 {
		goto D
	}
	h = 0
	i = T
	goto b
E:
	if n == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
j:
	A = 0
	d = m.Env.PyList_New(m, A)
	a = m.M
	if d == A {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G12
	if N == aG {
		goto F
	}
	aH = m.G29
	if N != aH {
		goto C
	}
F:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		B = O
		c = e
		v = O
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	Q = 0
	B = Q
	c = e
	v = Q
	goto h
k:
	if l2 != 1 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	e = s
	goto j
l:
	z = 0
	aB = m.G1
	aC = Fn2040(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, aB+18574, z)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC < z {
		goto E
	}
	if l2 != 0 {
		e = n
		goto j
	}
	if n != 0 {
		e = n
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 18574
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 102944
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+102398, b+32)
	a = m.M
	goto a
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
D:
	aL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if U == 0 {
		h = u
		i = T
		goto b
	}
	B = -1
	c = u
	v = U
	goto h
t:
	o = k
	p = g
	goto s
I:
	G = 0
	if f == G {
		h = c
		i = G
		goto b
	}
	o = f
	p = G
	goto s
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if f != 0 {
		goto J
	}
	l = d
	goto c
y:
	Z = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if Z != 0 {
		k = Z
		H = j
		goto A
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto f
	}
	aP = m.G30
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn1927(m, aa, aQ)
	a = m.M
	if aR == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	F = E
	goto p
z:
	if V <= j {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		F = D
		goto p
	}
	E = D
	Y = X
	goto o
J:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ad <= 1073741823) {
		l = d
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
	goto c
q:
	if ai == 0 {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if aT != 0 {
		aU = Fn1906(m, e, k)
		a = m.M
		g = aU
		goto r
	}
K:
	aV = Fn1907(m, e, k)
	a = m.M
	g = aV
	goto r
B:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(aW <= I) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = I + 1
		aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(aX+I<<2))) = g
		f = k
		j = H
		goto n
	}
	aY = m.Env.PyList_Append(m, d, g)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto v
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if aY == 0 {
		f = k
		j = H
		goto n
	}
	goto t
	goto t
}
func Fn2117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, F, aq, o, G, u, H, v, I, w, ar, as, x, J, y int32
	var K, p, at, au, av, z, aw, ax, L, A, B, N, ay, O, P, C int32
	var e, f, az, aA, aB, aC, Q, c, i, q, aD, d, R, D, aE, aF int32
	var j, S, T, E, aG, g, U, V, W, h, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, k, ag, ah, ai, aj, l, r, aH, aI, aJ, s, ak, al int32
	var t, am, an, ao, n int32
	var aK int64
	_, _ = av, aJ
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	aK = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aK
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
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto j
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21592
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+102398, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ao = m.G1
	Fn1902(m, ao+87934, 473, ao+1577)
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
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 88411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21592
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+102398, b+32)
	a = m.M
	goto b
u:
	l = e + 2
	goto a
v:
	l = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aD = m.G9
	d = Fn1895(m, aD, b+60, -2147483647, q)
	a = m.M
	if d == q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
w:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483647), D)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if j == 0 {
		h = D
		goto l
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = m.G9
	g = Fn1895(m, aG, b+60, -2147483647, E)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if g == 0 {
		h = E
		goto l
	}
	W = m.Env.PyObject_RichCompare(m, d, g, int32(2))
	a = m.M
	if W != 0 {
		goto x
	}
	h = g
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto n
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if h == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ab = m.G1
	Fn1902(m, ab+87934, 474, ab+1577)
	a = m.M
	k = q
y:
	if i == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if c == 0 {
		n = k
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		n = k
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = k
	goto d
o:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto z
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
A:
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if ay == 0 {
		l = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto A
	}
	C = O
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = C
	f = b + 72 + C<<2
B:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if az == 0 {
		l = e
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aA != 0 {
		goto C
	}
	l = e + 1
	goto a
r:
	z = 0
	aw = m.G1
	ax = Fn2040(m, l3, G, b+56, z, b+72, l2, o, aw+88411, z)
	a = m.M
	if ax < z {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	ar = m.G1
	as = Fn2040(m, l3, G, b+56, w, b+72, l2, o, ar+88411, w)
	a = m.M
	if as < w {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
C:
	aB = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aB == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aC == 0 {
		goto v
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto B
	}
	goto e
x:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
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
	k = W
	goto y
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aL = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 66443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+102398, b)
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
	Fn1902(m, al+66414, 498, al+1577)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 66443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+102398, b+32)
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
	O = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[38])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[39])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[40])))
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
	au = Fn2040(m, l3, C, b+56, w, b+72, l2, l, at+66443, w)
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
	ap = Fn2040(m, l3, C, b+56, t, b+72, l2, l, ao+66443, t)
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
	Fn1902(m, ac+66414, 504, ac+1577)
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
func Fn2127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, C, an, k, D, t, E, u, F, v, ao, ap, w, G, x int32
	var H, l, aq, ar, as, y, at, au, I, z, A, J, av, K, L, B int32
	var f, g, aw, ax, ay, az, N, aA, c, e, O, aB, aC, d, P, Q int32
	var n, aD, aE, aF, aG, R, S, T, U, V, W, aH, aI, X, Y, Z int32
	var aa, ab, h, ac, o, ad, ae, p, af, ag, i, q, aJ, aK, aL, r int32
	var ah, ai, s, aj, ak, al, j int32
	var aM int64
	_, _ = as, aL
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	aM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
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
		goto q
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 48714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21592
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+102398, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	al = m.G1
	Fn1902(m, al+48685, 615, al+1577)
	a = m.M
	j = 0
e:
	m.G0 = b + 80
	return j
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 48714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21592
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, q+102398, b+32)
	a = m.M
	goto c
t:
	i = f + 2
	goto a
u:
	i = f + 3
	goto a
f:
	aA = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA == e {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	n = 617
	if d == 0 {
		h = n
		goto b
	}
	aD = m.G23
	if d == aD {
		goto l
	}
	aE = m.G24
	if d == aE {
		goto l
	}
	aF = m.G5
	if d != aF {
		goto x
	}
l:
	aG = m.G23
	S = base.B2i32(d == aG)
y:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if S == 0 {
		goto z
	}
v:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
A:
	if c != 0 {
		o = e
		goto h
	}
	p = e
B:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		j = p
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		j = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = p
	goto e
n:
	I = (2 - l2) & 3
	if I == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	J = I
D:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if av == 0 {
		i = z
		goto a
	}
	K = z + 1
	L = J + -1
	if L != 0 {
		z = K
		A = A + 4
		J = L
		goto D
	}
	B = K
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = B
	g = b + 72 + B<<2
E:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw == 0 {
		i = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ax != 0 {
		goto F
	}
	i = f + 1
	goto a
q:
	y = 0
	at = m.G1
	au = Fn2040(m, l3, D, b+56, y, b+72, l2, k, at+48714, y)
	a = m.M
	if au < y {
		goto c
	}
	goto n
i:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	ao = m.G1
	ap = Fn2040(m, l3, D, b+56, v, b+72, l2, k, ao+48714, v)
	a = m.M
	if ap < v {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
F:
	ay = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ay == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if az == 0 {
		goto u
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto E
	}
	goto f
h:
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
	if e == 0 {
		j = o
		goto e
	}
	p = o
	goto B
b:
	ac = m.G1
	Fn1902(m, ac+48685, h, ac+1577)
	a = m.M
	o = 0
	goto h
K:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		h = n
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = n
	goto b
z:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if X != 0 {
		o = X
		goto h
	}
	h = 619
	goto b
x:
	R = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R < 0 {
		goto K
	}
	S = R
	goto y
}
func Fn2377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, as, b, at, v, w, E, au, av, f, q, aw, ax, ay, r, F int32
	var c, az, aA, G, H, s, aB, aC, aD, I, J, K, aE, x, aF, l int32
	var L, N, aG, aH, aI, O, d, aJ, P, aK, Q, aL, aM, e, t, R int32
	var aN, aO, i, g, S, T, U, V, aP, W, y, aQ, X, Y, h, n int32
	var o, Z, aa, p, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var j, an, ao, z, ap, A, aR, B, C, u, aq, ar, k int32
	var aS int64
	_, _ = ay, aD
	D = 0
	as = m.G0
	b = as - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	at = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == D {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 29609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, s+102398, b)
	a = m.M
b:
	ar = m.G1
	Fn2173(m, ar+29586, 455, ar+1168)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
j:
	if 1073741823 < C {
		k = u
		goto c
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aq
	if aq != 0 {
		k = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = u
	goto c
r:
	K = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45])))
	x = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[46])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aE, x, aF)
	a = m.M
	if l == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		d = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
	d = l
k:
	aJ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[47])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if Q == 0 {
		goto t
	}
	aL = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	e = aL
u:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto v
	}
	if 1073741823 < t {
		goto l
	}
	R = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = m.G28
	if aN != aO {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
x:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
y:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aP = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[48])))
	if W == 0 {
		goto z
	}
	Y = b + 56
	h = W
	n = i
	o = g
	Z = 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
B:
	p = m.Env.PyObject_Vectorcall(m, n, Y, Z, h)
	a = m.M
	if o == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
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
	if p == 0 {
		goto a
	}
	ah = 0
	Fn2210(m, p, ah, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj == 0 {
		z = p
		goto f
	}
a:
	ap = m.G1
	Fn2173(m, ap+29586, 464, ap+1168)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A != 0 {
		goto C
	}
	k = 0
	goto c
D:
	if f == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+64))
	if aA == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		k = c
		goto c
	}
	H = G + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	B = c
	C = H
	u = c
	goto j
h:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto g
i:
	au = m.G1
	av = Fn2300(m, l3, l1+l2<<2, b+56, b+52, l2, v, au+29609)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if av < 0 {
		goto D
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 29609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+102398, b+32)
	a = m.M
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
s:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto G
	}
	aG = m.G17
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, N, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	O = Fn2176(m, x)
	a = m.M
	if O == 0 {
		goto a
	}
	d = O
	goto k
t:
	aM = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	e = aM
	goto u
f:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
d:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto a
	}
	z = j
	goto f
H:
	j = e
	goto d
v:
	if 1073741823 < t {
		goto a
	}
	am = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		z = d
		goto f
	}
	goto a
z:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if ak <= 1073741823 {
		goto I
	}
	j = i
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	aQ = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[48])))
	if X == y {
		goto H
	}
	Y = b + 60
	h = X
	n = e
	o = y
	Z = -2147483648
	goto A
I:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = i
	goto d
C:
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	B = A
	C = aR
	u = 0
	goto j
}
func Fn2913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, c, ap, t, u, A, v, B, w, aq, ar, C, as, D, at int32
	var E, d, F, au, G, av, H, e, I, aw, J, ax, K, f, ay, x int32
	var az, y, aA, aB, aC, aD, g, aE, aF, aG, L, h, aH, aI, aJ, i int32
	var N, aK, aL, aM, aN, aO, j, O, P, k, Q, R, l, S, T, n int32
	var U, V, o, W, X, p, Y, Z, aa, aP, ab, aQ, q, ac, ad, r int32
	var ae, af, ag, ah, ai, aj, ak, al, am, aR, an, aS, aT, s int32
	var z, aU, aV, aW int64
	_, _, _, _ = aD, aG, aJ, aO
	ao = m.G0
	b = ao - 160
	m.G0 = b
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	c = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aU = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + 37443
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g + 21592
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, g+102398, b+16)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if k == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if n == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if o == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if p == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aa = m.G1
	Fn2729(m, aa+37417, 2655, aa+2572)
	a = m.M
	s = 0
h:
	m.G0 = b + 160
	return s
u:
	aP = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ab {
		goto v
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ab + 1
v:
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if r == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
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
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = m.G5
	if 1073741823 < am {
		s = aR
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	aS = m.G5
	if an != 0 {
		s = aS
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aT = m.G5
	s = aT
	goto h
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if i != 0 {
		goto u
	}
	N = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 37443
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, N+94253, b+48)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h + 37443
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h + 21592
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, h+102398, b+64)
	a = m.M
	goto a
l:
	if l2 != 2 {
		goto t
	}
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 37443
	aA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, y+94253, b)
	a = m.M
	goto a
m:
	w = 0
	aq = m.G1
	ar = Fn2834(m, l3, l1+l2<<2, b+96, w, b+128, l2, t, aq+37443, w)
	a = m.M
	if ar < w {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C != 0 {
		d = C
		goto w
	}
	as = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < D {
		goto x
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = D + 1
x:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	d = E
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F != 0 {
		e = F
		goto y
	}
	au = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < G {
		goto z
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = G + 1
z:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	e = H
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if I != 0 {
		f = I
		goto A
	}
	aw = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < J {
		goto B
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = J + 1
B:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	f = K
A:
	if 2 <= uint32(l2) {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ay == 0 {
		L = l2
		goto r
	}
	x = l2 + 1
	if x == 2 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+128+x<<2)))
	if az != 0 {
		goto k
	}
	L = x
	goto r
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	goto m
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	goto n
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, am, b, s, t, u, B, v, C, w, an, ao, D, ap, E, aq int32
	var F, f, ar, as, G, at, au, av, aw, H, ax, ay, az, x, aA, y int32
	var I, z, J, aB, c, aC, K, aD, L, aE, N, g, aF, aG, aH, d int32
	var aI, O, aJ, h, P, Q, i, R, S, T, U, j, V, W, aK, k int32
	var X, aL, Y, aM, aN, Z, l, aO, aP, aQ, n, aa, ab, o, ac, ad int32
	var p, ae, af, q, ag, ah, r, ai, aj, ak, e int32
	var al, aR, aS, aT int64
	_, _ = aH, aQ
	A = 0
	am = m.G0
	b = am - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	s = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == A {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 37443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21592
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, g+102398, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ak = m.G1
	Fn2729(m, ak+37417, 2671, ak+2572)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 37443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 21592
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, l+102398, b+32)
	a = m.M
	goto d
c:
	aI = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto u
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto p
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aK = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == 0 {
		e = aK
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = m.G5
	if 1073741823 < X {
		e = aL
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	aM = m.G5
	if Y != 0 {
		e = aM
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aN = m.G5
	e = aN
	goto b
l:
	if l2 != 2 {
		goto t
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	aB = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c < 1073741824 {
		goto x
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
q:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
r:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	d = N
	goto c
m:
	w = 0
	an = m.G1
	ao = Fn2834(m, l3, l1+l2<<2, b+64, w, b+96, l2, t, an+37443, w)
	a = m.M
	if ao < w {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D != 0 {
		f = D
		goto y
	}
	ap = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < E {
		goto z
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = E + 1
z:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	f = F
y:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar != 0 {
		goto A
	}
	as = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < G {
		goto B
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = G + 1
B:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
A:
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av != 0 {
		goto C
	}
	aw = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < H {
		goto D
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = H + 1
D:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
C:
	if 1 < uint32(l2) {
		d = f
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if az == 0 {
		Z = l2
		goto o
	}
	x = l2 + 1
	if x == 2 {
		d = f
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+96+x<<2)))
	if aA == 0 {
		Z = x
		goto o
	}
	d = f
	goto c
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	goto m
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	goto n
G:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if 1073741821 < c {
		goto r
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = c + 3
	goto r
x:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	if c != 1073741823 {
		goto G
	}
	goto q
	goto q
}
func Fn2922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, c, ao, t, u, y, v, ap, aq, z, ar, A, as, B, d int32
	var C, at, D, au, E, e, F, av, G, aw, H, f, I, ax, J, ay int32
	var K, g, az, h, L, aA, aB, aC, aD, aE, w, aF, aG, aH, aI, i int32
	var aJ, aK, aL, j, aM, aN, aO, k, N, O, l, P, Q, n, R, S int32
	var o, T, U, p, V, W, q, X, Y, Z, aP, aa, aQ, r, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, aR, am, aS, aT, s int32
	var x, aU, aV, aW int64
	_, _, _, _ = aE, aI, aL, aO
	an = m.G0
	b = an - 160
	m.G0 = b
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	c = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	aU = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aW
	if l3 == 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + 37911
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i + 102944
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, i+102398, b+16)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if l == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if n == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if p == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if q == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto g
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	Z = m.G1
	Fn2729(m, Z+37885, 2960, Z+2572)
	a = m.M
	s = 0
h:
	m.G0 = b + 160
	return s
r:
	aP = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aa {
		goto s
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aa + 1
s:
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if r == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = m.G5
	if 1073741823 < al {
		s = aR
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	aS = m.G5
	if am != 0 {
		s = aS
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aT = m.G5
	s = aT
	goto h
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if k == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 37911
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 102944
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, j+102398, b+48)
	a = m.M
	goto a
j:
	if l2 != 1 {
		goto q
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 37911
	aF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, w+94253, b)
	a = m.M
	goto a
k:
	v = 0
	ap = m.G1
	aq = Fn2834(m, l3, l1+l2<<2, b+96, v, b+128, l2, t, ap+37911, v)
	a = m.M
	if aq < v {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if z != 0 {
		d = z
		goto u
	}
	ar = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < A {
		goto v
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = A + 1
v:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	d = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if C != 0 {
		e = C
		goto w
	}
	at = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < D {
		goto x
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = D + 1
x:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	e = E
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F != 0 {
		f = F
		goto y
	}
	av = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < G {
		goto z
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = G + 1
z:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	f = H
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if I != 0 {
		g = I
		goto A
	}
	ax = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < J {
		goto B
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = J + 1
B:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	g = K
A:
	if l2 != 0 {
		goto C
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if az == 0 {
		goto t
	}
C:
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if h != 0 {
		goto r
	}
	L = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L + 37911
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, L+94253, b+80)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	goto k
}
func Fn2923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ak, b, r, s, t, z, u, al, am, A, an, B, ao, C, v int32
	var ap, aq, D, ar, as, at, au, E, av, aw, ax, ay, F, az, aA, aB int32
	var f, aC, aD, aE, g, G, H, w, I, aF, c, aG, J, K, aH, L int32
	var aI, aJ, N, x, aK, aL, O, d, aM, P, aN, h, Q, R, S, T int32
	var i, U, V, j, W, X, aO, k, Y, aP, Z, aQ, aR, l, aS, aT int32
	var aU, n, aa, ab, o, ac, ad, p, ae, af, q, ag, ah, ai, e int32
	var aj, aV, aW, aX int64
	_, _ = aE, aU
	y = 0
	ak = m.G0
	b = ak - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	r = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aX
	if l3 == y {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 37911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 102944
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, l+102398, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ai = m.G1
	Fn2729(m, ai+37885, 2976, ai+2572)
	a = m.M
	e = 0
b:
	m.G0 = b + 128
	return e
h:
	aM = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < P {
		goto r
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = P + 1
r:
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto n
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aO = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == 0 {
		e = aO
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	aP = m.G5
	if 1073741823 < Y {
		e = aP
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	aQ = m.G5
	if Z != 0 {
		e = aQ
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aR = m.G5
	e = aR
	goto b
l:
	if l2 != 1 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	aF = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(aF)))
	if c < 1073741824 {
		goto t
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
u:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	aH = *(*int32)(unsafe.Add(a, uint32(K)))
	x = aH
v:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aK
	if 1073741823 < x {
		goto o
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = x + 1
o:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	d = O
	goto h
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
m:
	u = 0
	al = m.G1
	am = Fn2834(m, l3, l1+l2<<2, b+64, u, b+96, l2, s, al+37911, u)
	a = m.M
	if am < u {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A != 0 {
		v = A
		goto w
	}
	an = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < B {
		goto x
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = B + 1
x:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	v = C
w:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		goto y
	}
	aq = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < D {
		goto z
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = D + 1
z:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
y:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at != 0 {
		goto A
	}
	au = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < E {
		goto B
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = E + 1
B:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
A:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ax != 0 {
		goto C
	}
	ay = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < F {
		goto D
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = F + 1
D:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
C:
	if l2 != 0 {
		d = v
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB != 0 {
		d = v
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 37911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 102944
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, f+102398, b+32)
	a = m.M
	goto c
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	goto m
F:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	if c < 1073741822 {
		goto G
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	goto o
t:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	if c != 1073741823 {
		goto F
	}
	goto u
G:
	aJ = m.G5
	N = c + 3
	*(*int32)(unsafe.Add(a, uint32(aJ))) = N
	x = N
	goto v
}
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, x, y, C, aq, ar, i, q, as, at, au, r, D int32
	var f, av, E, aw, F, ax, s, ay, az, aA, G, H, aB, e, n, aC int32
	var I, aD, J, aE, aF, c, K, L, N, z, aG, O, P, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, t, Q, aS, A, u, R, d, aT int32
	var S, aU, T, aV, aW, g, aX, v, aY, aZ, a0, U, h, V, W, X int32
	var a1, a2, Y, a3, a4, Z, aa, ab, ac, ad, ae, af, j, k, l, ag int32
	var ah, ai, aj, ak, o, w, al, am, an, p int32
	var a5 int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == B {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+102398, b)
	a = m.M
a:
	an = m.G1
	Fn3000(m, an+85297, 114, an+1307)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
h:
	n = 0
	if e == n {
		j = n
		k = n
		l = n
		goto b
	}
	aC = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[66])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if J == 0 {
		goto r
	}
	aE = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = aE
s:
	if c != 0 {
		goto t
	}
	K = 0
	j = K
	k = K
	l = e
b:
	Fn2985(m, l)
	a = m.M
	Fn2985(m, k)
	a = m.M
	Fn2985(m, j)
	a = m.M
	ag = m.G1
	Fn3000(m, ag+85297, 115, ag+1307)
	a = m.M
	o = n
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = o
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		p = o
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = o
	goto c
v:
	aB = m.Env.PyObject_GetAttr(m, f, E)
	a = m.M
	e = aB
	goto h
w:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[65])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if F == 0 {
		goto v
	}
	ax = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	e = ax
	goto h
f:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto d
g:
	aq = m.G1
	ar = Fn3046(m, l3, l1+l2<<2, b+64, b+60, l2, x, aq+86199)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < 0 {
		goto w
	}
	if l2 != 0 {
		f = i
		goto d
	}
	if i != 0 {
		f = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, q+102398, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto g
z:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	o = ae
	goto u
r:
	aF = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = aF
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G11
	if z != aG {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto B
	}
	d = c
e:
	aT = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if T == 0 {
		goto C
	}
	aV = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	g = aV
D:
	if g != 0 {
		goto E
	}
	af = 0
F:
	j = af
	k = 0
	l = d
	goto b
l:
	if 1073741823 < A {
		d = u
		goto e
	}
	R = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = u
	goto e
A:
	aH = m.G25
	if z != aH {
		goto G
	}
	aI = m.G25
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+44))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aK
m:
	if t != 0 {
		goto H
	}
	Q = 0
	j = Q
	k = c
	l = Q
	goto b
B:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	A = P
	u = c
	goto l
G:
	aL = m.G22
	if z == aL {
		aM = m.G22
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
		aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aO
		goto m
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[67])))
	aR = m.Env.PyObject_Format(m, c, aQ)
	a = m.M
	t = aR
	goto m
H:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aS
	u = t
	goto l
C:
	aW = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	g = aW
	goto D
E:
	aX = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v == 0 {
		j = 0
		k = g
		l = d
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[67])))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = m.G11
	if aZ == a0 {
		h = v
		goto n
	}
	U = Fn3061(m, v, aY)
	a = m.M
	if U != 0 {
		h = U
		goto n
	}
	j = 0
	k = g
	l = d
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = 25
	ab = 31
	ac = 2
	ad = 7
	ae = Fn3062(m, b+64, a3+a4+13, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(ac)%32))&ad|(Y<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Y)>>(uint(ac)%32))&ad))
	a = m.M
	if ae != 0 {
		goto z
	}
	af = h
	goto F
}
func Fn3067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, x, y, C, aq, ar, i, q, as, at, au, r, D int32
	var f, av, E, aw, F, ax, s, ay, az, aA, G, H, aB, e, n, aC int32
	var I, aD, J, aE, aF, c, K, L, N, z, aG, O, P, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, t, Q, aS, A, u, R, d, aT int32
	var S, aU, T, aV, aW, g, aX, v, aY, aZ, a0, U, h, V, W, X int32
	var a1, a2, Y, a3, a4, Z, aa, ab, ac, ad, ae, af, j, k, l, ag int32
	var ah, ai, aj, ak, o, w, al, am, an, p int32
	var a5 int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == B {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+102398, b)
	a = m.M
a:
	an = m.G1
	Fn3000(m, an+85239, 184, an+1307)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
h:
	n = 0
	if e == n {
		j = n
		k = n
		l = n
		goto b
	}
	aC = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[66])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if J == 0 {
		goto r
	}
	aE = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = aE
s:
	if c != 0 {
		goto t
	}
	K = 0
	j = K
	k = K
	l = e
b:
	Fn2985(m, l)
	a = m.M
	Fn2985(m, k)
	a = m.M
	Fn2985(m, j)
	a = m.M
	ag = m.G1
	Fn3000(m, ag+85239, 185, ag+1307)
	a = m.M
	o = n
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = o
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		p = o
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = o
	goto c
v:
	aB = m.Env.PyObject_GetAttr(m, f, E)
	a = m.M
	e = aB
	goto h
w:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[65])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if F == 0 {
		goto v
	}
	ax = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	e = ax
	goto h
f:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto d
g:
	aq = m.G1
	ar = Fn3046(m, l3, l1+l2<<2, b+64, b+60, l2, x, aq+86199)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < 0 {
		goto w
	}
	if l2 != 0 {
		f = i
		goto d
	}
	if i != 0 {
		f = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, q+102398, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto g
z:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	o = ae
	goto u
r:
	aF = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = aF
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G11
	if z != aG {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto B
	}
	d = c
e:
	aT = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[68])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if T == 0 {
		goto C
	}
	aV = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	g = aV
D:
	if g != 0 {
		goto E
	}
	af = 0
F:
	j = af
	k = 0
	l = d
	goto b
l:
	if 1073741823 < A {
		d = u
		goto e
	}
	R = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = u
	goto e
A:
	aH = m.G25
	if z != aH {
		goto G
	}
	aI = m.G25
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+44))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aK
m:
	if t != 0 {
		goto H
	}
	Q = 0
	j = Q
	k = c
	l = Q
	goto b
B:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	A = P
	u = c
	goto l
G:
	aL = m.G22
	if z == aL {
		aM = m.G22
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
		aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aO
		goto m
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[67])))
	aR = m.Env.PyObject_Format(m, c, aQ)
	a = m.M
	t = aR
	goto m
H:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aS
	u = t
	goto l
C:
	aW = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	g = aW
	goto D
E:
	aX = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v == 0 {
		j = 0
		k = g
		l = d
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[67])))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = m.G11
	if aZ == a0 {
		h = v
		goto n
	}
	U = Fn3061(m, v, aY)
	a = m.M
	if U != 0 {
		h = U
		goto n
	}
	j = 0
	k = g
	l = d
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = 25
	ab = 31
	ac = 2
	ad = 7
	ae = Fn3062(m, b+64, a3+a4+13, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(ac)%32))&ad|(Y<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Y)>>(uint(ac)%32))&ad))
	a = m.M
	if ae != 0 {
		goto z
	}
	af = h
	goto F
}
func Fn3410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ao, b, ap, x, y, C, aq, ar, i, q, as, at, au, r, D int32
	var f, av, E, aw, F, ax, s, ay, az, aA, G, H, aB, e, n, aC int32
	var I, aD, J, aE, aF, c, K, L, N, z, aG, O, P, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, t, Q, aS, A, u, R, d, aT int32
	var S, aU, T, aV, aW, g, aX, v, aY, aZ, a0, U, h, V, W, X int32
	var a1, a2, Y, a3, a4, Z, aa, ab, ac, ad, ae, af, j, k, l, ag int32
	var ah, ai, aj, ak, o, w, al, am, an, p int32
	var a5 int64
	_, _ = au, aA
	B = 0
	ao = m.G0
	b = ao - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	ap = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == B {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 102944
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, s+102398, b)
	a = m.M
a:
	an = m.G1
	Fn3161(m, an+84918, 1808, an+811)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
h:
	n = 0
	if e == n {
		j = n
		k = n
		l = n
		goto b
	}
	aC = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[73])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if J == 0 {
		goto r
	}
	aE = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = aE
s:
	if c != 0 {
		goto t
	}
	K = 0
	j = K
	k = K
	l = e
b:
	Fn3129(m, l)
	a = m.M
	Fn3129(m, k)
	a = m.M
	Fn3129(m, j)
	a = m.M
	ag = m.G1
	Fn3161(m, ag+84918, 1809, ag+811)
	a = m.M
	o = n
u:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		p = o
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		p = o
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = o
	goto c
v:
	aB = m.Env.PyObject_GetAttr(m, f, E)
	a = m.M
	e = aB
	goto h
w:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	av = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[72])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if F == 0 {
		goto v
	}
	ax = m.T0[F].(func(*base.Module, int32, int32) int32)(m, f, E)
	a = m.M
	e = ax
	goto h
f:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	f = r
	goto d
g:
	aq = m.G1
	ar = Fn3268(m, l3, l1+l2<<2, b+64, b+60, l2, x, aq+86199)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar < 0 {
		goto w
	}
	if l2 != 0 {
		f = i
		goto d
	}
	if i != 0 {
		f = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 102944
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, q+102398, b+32)
	a = m.M
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto g
z:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	o = ae
	goto u
r:
	aF = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = aF
	goto s
t:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G11
	if z != aG {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto B
	}
	d = c
e:
	aT = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[75])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if T == 0 {
		goto C
	}
	aV = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	g = aV
D:
	if g != 0 {
		goto E
	}
	af = 0
F:
	j = af
	k = 0
	l = d
	goto b
l:
	if 1073741823 < A {
		d = u
		goto e
	}
	R = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		d = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = u
	goto e
A:
	aH = m.G25
	if z != aH {
		goto G
	}
	aI = m.G25
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+44))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = aK
m:
	if t != 0 {
		goto H
	}
	Q = 0
	j = Q
	k = c
	l = Q
	goto b
B:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	A = P
	u = c
	goto l
G:
	aL = m.G22
	if z == aL {
		aM = m.G22
		aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
		aO = m.T0[aN].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		t = aO
		goto m
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[74])))
	aR = m.Env.PyObject_Format(m, c, aQ)
	a = m.M
	t = aR
	goto m
H:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	A = aS
	u = t
	goto l
C:
	aW = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	g = aW
	goto D
E:
	aX = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v == 0 {
		j = 0
		k = g
		l = d
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[74])))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a0 = m.G11
	if aZ == a0 {
		h = v
		goto n
	}
	U = Fn3308(m, v, aY)
	a = m.M
	if U != 0 {
		h = U
		goto n
	}
	j = 0
	k = g
	l = d
	goto b
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aa = 25
	ab = 31
	ac = 2
	ad = 7
	ae = Fn3309(m, b+64, 4, a3+a4+11, Z<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Z)>>(uint(ac)%32))&ad|(Y<<(uint(aa)%32)>>(uint(ab)%32)+int32(uint32(Y)>>(uint(ac)%32))&ad))
	a = m.M
	if ae != 0 {
		goto z
	}
	af = h
	goto F
}
func Fn3417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ay, b, d, e, F, az, aA, aB, G, H, aC, aD, k, x, I, J int32
	var K, aE, aF, aG, aH, aI, aJ, aK, aL, L, N, aM, l, O, y, u int32
	var P, Q, R, S, aN, aO, aP, T, n, aQ, U, o, aR, aS, c, i int32
	var V, aT, aU, aV, z, aW, W, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, p, j, X, a9, ba, bb, Y, q, Z, aa, bc, bd, A int32
	var B, ab, ac, ad, ae, C, r, af, ag, s, ah, ai, aj, ak, al, t int32
	var am, an, v, be, D, ao, bf, bg, ap, w, aq, ar, as, at, au, f int32
	var g, h, av, E int32
	var bh, bi, aw, ax int64
	var bj float64
	_, _, _ = aB, aP, aV
	ay = m.G0
	b = ay - 64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e != 0 {
		goto m
	}
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 6961
	az = m.G18
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, F+55644, b)
	a = m.M
	G = 0
	f = G
	g = 1926
	h = G
a:
	Fn3129(m, h)
	a = m.M
	Fn3129(m, f)
	a = m.M
	av = m.G1
	Fn3161(m, av+6425, g, av+811)
	a = m.M
	E = 0
g:
	m.G0 = b + 64
	return E
m:
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aC = m.G25
	aD = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[78])))
	if H != aC {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x&1 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		y = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	y = k
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	if u == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if R != 0 {
		goto p
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + 20671
	aN = m.G18
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, S+55644, b+16)
	a = m.M
	T = 0
	f = T
	g = 1927
	h = T
	goto a
b:
	if l != 0 {
		y = l
		goto h
	}
	O = 0
	f = O
	g = 1926
	h = O
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != 0 {
		goto r
	}
	N = L
s:
	aM = m.Env.PyLong_FromLong(m, N+1)
	a = m.M
	l = aM
	goto b
n:
	aJ = m.G22
	if H != aJ {
		goto t
	}
	bj = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aK = m.Env.PyFloat_FromDouble(m, base.F64_add(bj, float64(1)))
	a = m.M
	l = aK
	goto b
o:
	J = x & 2
	K = int32(uint32(x) >> 3)
	if K == 1 {
		goto q
	}
	if K != 2 {
		goto u
	}
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	aw = bh<<30 | bi
	if J != 0 {
		goto v
	}
	ax = aw
w:
	aE = m.Env.PyLong_FromLongLong(m, ax+1)
	a = m.M
	l = aE
	goto b
u:
	aF = m.G25
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, k)
	a = m.M
	l = aI
	goto b
v:
	ax = 0 - aw
	goto w
t:
	aL = m.Env.PyNumber_InPlaceAdd(m, e, k)
	a = m.M
	l = aL
	goto b
r:
	N = 0 - L
	goto s
p:
	n = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = Fn3330(m, aQ, R)
	a = m.M
	if !(n <= U) {
		f = n
		g = 1927
		h = 0
		goto a
	}
	if U == 0 {
		goto x
	}
	o = 1928
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[80])))
	c = Fn3143(m, aS)
	a = m.M
	if c == 0 {
		v = n
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if i != 0 {
		goto y
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 20671
	aT = m.G18
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, V+55644, b+32)
	a = m.M
	f = n
	g = o
	h = c
	goto a
x:
	be = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[79])))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		ap = D
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[79])))
	ap = bg
z:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ap
	if w == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		E = as
		goto g
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	E = au
	goto g
c:
	f = v
	g = o
	h = 0
	goto a
y:
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = m.G11
	if z != aW {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		j = i
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	aX = *(*int32)(unsafe.Add(a, uint32(d)+52))
	p = aX
f:
	if p == 0 {
		f = n
		g = o
		h = c
		goto a
	}
	j = p
B:
	X = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	bb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	q = Fn3309(m, b+52, 3, bb+46, Y<<25>>31+int32(uint32(Y)>>2)&7)
	a = m.M
	if q != 0 {
		goto C
	}
	f = j
	g = o
	h = c
	goto a
A:
	aY = m.G25
	if z == aY {
		aZ = m.G25
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
		a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		p = a1
		goto f
	}
	a2 = m.G22
	if z == a2 {
		a3 = m.G22
		a4 = *(*int32)(unsafe.Add(a, uint32(a3)+44))
		a5 = m.T0[a4].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		p = a5
		goto f
	}
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[74])))
	a8 = m.Env.PyObject_Format(m, i, a7)
	a = m.M
	p = a8
	goto f
C:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G28
	if bc == bd {
		goto D
	}
	C = 0
	r = c
	af = b + 48
	ag = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	s = Fn3151(m, r, af, ag, 0)
	a = m.M
	Fn3129(m, C)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if s != 0 {
		goto F
	}
	al = 0
	f = al
	g = o
	h = al
	goto a
D:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
G:
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
H:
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
	C = B
	r = A
	af = b + 44
	ag = 2
	goto E
F:
	t = 0
	Fn3198(m, s, t, t)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		v = t
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		v = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = t
	goto c
}
func Fn3567(m *base.Module) int32 {
	a := m.M
	var I, b, r, d, j, J, K, L, N, O, P, Q, s, k, R, S int32
	var T, U, V, W, X, t, l, Y, Z, aa, ab, ac, u, c, ad, ae int32
	var af, ag, ah, ai, v, aj, ak, al, am, an, ao, ap, aq, ar, as, w int32
	var g, at, au, av, aw, ax, ay, az, aA, aB, aC, x, e, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, y, h, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, z, n, a1, a2, a3, a4, a5, A, i int32
	var a6, a7, a8, a9, ba, bb, bc, bd, B, f, be, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, C, D, E, p, F, q, G, H int32
	var o int32
	var bs int64
	I = m.G0
	b = I - 112
	m.G0 = b
	r = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		o = r
		goto b
	}
	j = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	s = Fn3582(m, b+44, b+48, O, P, Q, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90]))) = s
	if s == 0 {
		goto a
	}
	k = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	t = Fn3582(m, b+40, b+48, V, W, X, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97]))) = t
	if t == 0 {
		goto a
	}
	l = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	u = Fn3582(m, b+36, b+48, aa, ab, ac, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101]))) = u
	if u == 0 {
		goto a
	}
	c = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	w = Fn3582(m, b+32, b+48, aq, ar, as, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	x = Fn3582(m, b+28, b+48, aA, aB, aC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	y = Fn3582(m, b+24, b+48, aP, aQ, aR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	z = Fn3582(m, b+20, b+48, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	A = Fn3582(m, b+16, b+48, a3, a4, a5, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	B = Fn3582(m, b+12, b+48, bb, bc, bd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141]))) = B
	if B == 0 {
		goto a
	}
	f = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	bs = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bs
	bo = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	C = Fn3582(m, b+8, b+48, bp, bq, br, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156]))) = C
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		o = 0
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	p = 0
	if E == p {
		H = p
		goto c
	}
	o = p
b:
	m.G0 = b + 112
	return o
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = H
	goto b
a:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		o = r
		goto b
	}
	q = -1
	G = F + q
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		o = q
		goto b
	}
	H = q
	goto c
}
func Fn3678(m *base.Module) int32 {
	a := m.M
	var ai, b, v, aj, w, d, ak, al, x, e, am, an, y, f, ao, ap int32
	var z, g, aq, ar, A, h, as, at, B, i, au, av, C, j, aw, ax int32
	var D, k, ay, az, E, F, G, H, l, aA, aB, I, n, aC, aD, J int32
	var o, aE, aF, K, L, N, O, P, aG, Q, p, aH, aI, R, q, aJ int32
	var aK, S, r, aL, aM, T, c, aN, aO, aP, aQ, U, s, aR, aS, V int32
	var aT, aU, W, aV, X, aW, Y, aX, t, aY, aZ, Z, aa, a0, ab, u int32
	var a1, a2, ac, ad, a3, ae, af, a4, ag, ah int32
	ai = m.G0
	b = ai - 16
	m.G0 = b
	v = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158]))) = w
	if w == 0 {
		goto a
	}
	d = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))) = z
	if z == 0 {
		goto a
	}
	g = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169]))) = A
	if A == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173]))) = C
	if C == 0 {
		goto a
	}
	j = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175]))) = D
	if D == 0 {
		goto a
	}
	k = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[178]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	J = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[181]))) = J
	if J == 0 {
		goto a
	}
	o = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[185]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[187]))) = Q
	if Q == 0 {
		goto a
	}
	p = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190]))) = R
	if R == 0 {
		goto a
	}
	q = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[196]))) = T
	if T == 0 {
		goto a
	}
	c = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	U = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))) = U
	if U == 0 {
		goto a
	}
	s = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[202]))) = V
	if V == 0 {
		goto a
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	aU = m.G1
	W = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[203]))) = W
	if W == 0 {
		goto a
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	X = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[205]))) = Y
	if Y == 0 {
		goto a
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	t = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	Z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[206]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	ab = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[207]))) = ab
	if ab == 0 {
		goto a
	}
	u = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[211]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[213]))) = ag
	if ag != 0 {
		ah = 0
		goto b
	}
a:
	ah = -1
b:
	m.G0 = b + 16
	return ah
}
func Fn4222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ap, b, aq, u, v, A, ar, as, e, k, at, au, av, l, B int32
	var c, f, aw, ax, ay, n, az, aA, aB, C, D, E, F, G, o, w int32
	var aC, aD, aE, H, I, aF, aG, d, J, K, L, N, O, aH, aI, p int32
	var P, x, Q, R, S, T, U, g, aJ, V, aK, W, aL, aM, X, Y int32
	var Z, h, aN, aa, aO, ab, aP, aQ, ac, ad, ae, af, ag, ah, q, r int32
	var ai, aj, s, ak, al, t, am, y, i, an, ao, j int32
	var aR int64
	_, _ = av, aB
	z = 0
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	aq = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == z {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 102944
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, n+102398, b)
	a = m.M
a:
	al = m.G1
	Fn4131(m, al+74083, 284, al+1148)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
c:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		j = i
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto b
d:
	am = m.G1
	Fn4131(m, am+74083, t, am+1148)
	a = m.M
	y = 0
	if c == y {
		j = y
		goto b
	}
	i = y
	goto c
q:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	F = b + 68
	G = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[215])))
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[216])))
	if w != aC {
		goto s
	}
	H = 24
t:
	I = *(*int32)(unsafe.Add(a, uint32(o+H)))
	if I == 0 {
		goto j
	}
	aF = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, F, -2147483646, 0)
	a = m.M
	d = aF
u:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	L = 285
	if d == 0 {
		t = L
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
v:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto f
	}
	x = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		R = x
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto f
	}
	R = Q
w:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if p == 0 {
		t = L
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	g = m.Env.PySet_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto x
	}
	t = 286
	goto d
y:
	if e == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto q
	}
	aw = m.G1
	ax = m.G6
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	m.Env.PyErr_SetString(m, ay, aw+42410)
	a = m.M
	t = 285
	goto d
h:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		c = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	c = l
	goto e
i:
	ar = m.G1
	as = Fn4171(m, l3, l1+l2<<2, b+64, b+60, l2, u, ar+78734)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+102398, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto i
j:
	aG = m.Env.PyObject_VectorcallDict(m, o, F, int32(-2147483646), int32(0))
	a = m.M
	d = aG
	goto u
s:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aD&8 == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)+28))
	H = aE
	goto t
x:
	aJ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[218])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if W == 0 {
		goto A
	}
	aL = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, g)
	a = m.M
	X = aL
B:
	if 0 <= X {
		goto C
	}
	q = 286
	r = g
D:
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		s = q
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		s = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = q
g:
	ak = m.G1
	Fn4131(m, ak+74083, s, ak+1148)
	a = m.M
	i = 0
	goto c
A:
	aM = m.Env.PyObject_SetAttr(m, c, V, g)
	a = m.M
	X = aM
	goto B
C:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	h = m.Env.PySet_New(m, int32(0))
	a = m.M
	if h == 0 {
		s = 287
		goto g
	}
	aN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[219])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if ab == 0 {
		goto E
	}
	aP = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, h)
	a = m.M
	ac = aP
F:
	if 0 <= ac {
		goto G
	}
	q = 287
	r = h
	goto D
E:
	aQ = m.Env.PyObject_SetAttr(m, c, aa, h)
	a = m.M
	ac = aQ
	goto F
G:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto c
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto c
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ar, b, as, z, A, E, at, au, f, o, av, aw, ax, p, F int32
	var e, G, q, H, ay, I, J, j, az, r, aA, aB, aC, K, L, aD int32
	var N, O, P, Q, R, d, S, k, s, t, u, v, aE, c, aF, T int32
	var w, U, V, W, X, Y, Z, aG, aH, aa, aI, aJ, aK, l, ab, B int32
	var ac, ad, aL, aM, ae, g, af, ag, aN, aO, x, ah, ai, y, aj, ak int32
	var al, C, am, h, i, an, ao, n int32
	var aP, ap, aq int64
	_, _, _, _ = ax, az, aC, aM
	D = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	as = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	if l3 == D {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 40079
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 102944
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, r+102398, b)
	a = m.M
a:
	R = m.G1
	Fn4278(m, R+40006, 315, R+752)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
c:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		n = i
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
i:
	Fn4257(m, aj)
	a = m.M
	Fn4257(m, ak)
	a = m.M
	al = m.G1
	Fn4278(m, al+40006, 317, al+752)
	a = m.M
	C = 0
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if am == C {
		n = C
		goto b
	}
	h = am
	i = C
	goto c
j:
	aj = c
	ak = 0
	goto i
d:
	aj = 0
	ak = y
	goto i
u:
	aL = m.G5
	aM = Fn4298(m, c, aL, b+64)
	a = m.M
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(ae)
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if g == ae {
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[228])))
	x = m.Env.PyUnicode_Join(m, aO, g)
	a = m.M
	if x == 0 {
		y = g
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		h = e
		i = x
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		h = e
		i = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = e
	i = x
	goto c
e:
	ab = m.G1
	Fn4278(m, ab+25051, 317, ab+752)
	a = m.M
	B = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		y = B
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		y = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = B
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
v:
	k = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224])))
	u = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
	v = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[226])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	c = m.Env.X_PyObject_GC_New(m, aE)
	a = m.M
	if c == 0 {
		l = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aF = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF + 2262
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
w:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = w
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(w)
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	if t == w {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t
	if u == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = V + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u
	if s == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if v == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < X {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = X + 1
p:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aH)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	if aG == aa {
		goto u
	}
	aI = m.G1
	aJ = m.G35
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+45484)
	a = m.M
	goto j
r:
	aD = *(*int32)(unsafe.Add(a, uint32(q)+152))
	N = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if N != 0 {
		d = N
		goto l
	}
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		l = O
		goto e
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	l = Q
	goto e
x:
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	G = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[221])))
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[222])))
	if H < 1 {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ay != 16 {
		goto r
	}
	I = m.G1
	J = H + -1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[222]))) = J
	j = *(*int32)(unsafe.Add(a, uint32(I+900276+J<<2)+996))
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(j))) = ap
	az = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	d = j
	goto l
g:
	if l2 != 1 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto f
h:
	at = m.G1
	au = Fn4357(m, l3, l1+l2<<2, b+64, b+76, l2, z, at+40079)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 40079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+102398, b+32)
	a = m.M
	goto a
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto h
}
func Fn4402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ai, b, aj, u, v, A, ak, al, g, o, am, an, ao, p, B int32
	var e, f, C, D, ap, aq, c, E, F, G, H, I, ar, as, at, au int32
	var av, J, w, x, K, L, d, aw, ax, y, ay, az, aA, i, q, N int32
	var aB, aC, r, O, P, Q, R, S, T, U, V, l, W, X, Y, Z int32
	var aa, j, k, ab, ac, h, s, ad, ae, af, ag, t, aD, aE, aF, ah int32
	var n int32
	var aG int64
	_, _ = ao, aF
	z = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aj = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	if l3 == z {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 15671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 102944
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, t+102398, b)
	a = m.M
a:
	ah = m.G1
	Fn4278(m, ah+15665, 341, ah+752)
	a = m.M
	n = 0
b:
	m.G0 = b + 64
	return n
u:
	if g == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	f = 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
v:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if c != 0 {
		goto w
	}
	l = f
f:
	W = m.G1
	Fn4278(m, W+15665, 342, W+752)
	a = m.M
	X = 0
	if l != 0 {
		j = X
		k = l
		goto c
	}
	h = X
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		n = h
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		n = h
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		n = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto b
i:
	if l2 != 1 {
		goto t
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	e = p
	goto d
j:
	ak = m.G1
	al = Fn4357(m, l3, l1+l2<<2, b+56, b+52, l2, u, ak+15671)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < 0 {
		goto u
	}
	if l2 != 0 {
		e = g
		goto d
	}
	if g != 0 {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 15671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 102944
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+102398, b+32)
	a = m.M
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto j
c:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		h = j
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		h = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = j
	goto g
l:
	j = 0
	k = c
	goto c
m:
	aa = m.G1
	Fn4278(m, aa+15665, 343, aa+752)
	a = m.M
	goto l
z:
	if 1073741823 < q {
		goto n
	}
	Y = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	Z = m.G1
	Fn4278(m, Z+15665, 343, Z+752)
	a = m.M
	goto l
A:
	if 1073741823 < w {
		l = c
		goto f
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		l = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = c
	goto f
B:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		j = S
		k = c
		goto c
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	j = U
	k = c
	goto c
w:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
C:
	if f == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ar = m.G23
	if c == ar {
		goto o
	}
	as = m.G24
	if c == as {
		goto o
	}
	at = m.G5
	if c != at {
		goto D
	}
o:
	au = m.G23
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	x = av
	K = base.B2i32(c == au)
E:
	if 1073741823 < x {
		goto p
	}
	L = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if K == 0 {
		goto B
	}
	d = m.Env.PyObject_Repr(m, c)
	a = m.M
	if d == 0 {
		goto m
	}
	aw = m.G5
	ax = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[231])))
	if d == aw {
		goto F
	}
	ay = m.G5
	if y != ay {
		goto G
	}
F:
	az = m.Env.PyNumber_Add(m, y, d)
	a = m.M
	i = az
H:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto z
	}
	if 1073741823 < q {
		goto q
	}
	N = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	r = Fn4270(m, aC, b+60, -2147483647)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto r
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if r == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Q {
		f = c
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	if R != 0 {
		f = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = c
	goto e
D:
	J = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if J < 0 {
		goto A
	}
	x = w
	K = J
	goto E
G:
	aA = m.Env.PyUnicode_Concat(m, y, d)
	a = m.M
	i = aA
	goto H
}
func Fn4615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, b, r, s, t, S, o, g, T, U, c, V, h, W, u, v int32
	var w, p, d, X, Y, x, y, Z, z, aa, e, ab, A, ac, B, q int32
	var C, i, ad, ae, af, D, E, j, F, G, H, I, J, f, k, ag int32
	var K, L, l, N, O, P, ah, Q, ai, aj, n int32
	var ak int64
	_ = af
	R = m.G0
	b = R - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	ak = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	if l2 == 0 {
		goto e
	}
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o <= -1 {
		goto a
	}
	if o == 0 {
		goto e
	}
	g = 0
	T = m.G1
	U = Fn4566(m, l2, g, b+24, b+40, g, o, T+34678, g)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U < g {
		goto k
	}
	V = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	if c != 0 {
		p = c
		d = h
		goto l
	}
	if 1073741823 < h {
		v = h
		goto m
	}
	W = m.G5
	u = h + 1
	*(*int32)(unsafe.Add(a, uint32(W))) = u
	v = u
m:
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	p = w
	d = v
l:
	X = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X != 0 {
		f = p
		k = d
		goto f
	}
	if 1073741823 < d {
		y = d
		goto n
	}
	Y = m.G5
	x = d + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = x
	y = x
n:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	f = p
	k = y
f:
	if 1073741823 < k {
		goto o
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = k + 1
o:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = m.G5
	if 1073741824 <= P {
		n = ah
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	ai = m.G5
	if Q != 0 {
		n = ai
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	aj = m.G5
	n = aj
c:
	m.G0 = b + 48
	return n
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
h:
	J = m.G1
	Fn4423(m, J+34662, 423, J+2220)
	a = m.M
	n = 0
	goto c
k:
	if c == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	if s < 0 {
		goto p
	}
	z = 1073741824
	aa = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	if e < z {
		goto q
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	q = e
i:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	f = C
	k = q
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 34678
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21592
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, i+102398, b)
	a = m.M
	goto a
q:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	if e == 1073741823 {
		q = z
		goto i
	}
	ac = m.G5
	B = e + 2
	*(*int32)(unsafe.Add(a, uint32(ac))) = B
	q = B
	goto i
}
func Fn4711(m *base.Module) int32 {
	a := m.M
	var S, b, v, c, j, T, U, V, W, X, w, k, Y, Z, aa, ab int32
	var ac, x, l, ad, ae, af, ag, ah, y, n, ai, aj, ak, al, am, z int32
	var o, an, ao, ap, aq, ar, A, e, as, at, au, av, aw, ax, B, p int32
	var ay, az, aA, aB, aC, C, f, aD, D, aE, aF, aG, aH, E, g, aI int32
	var aJ, aK, aL, aM, aN, F, h, aO, aP, aQ, aR, aS, aT, G, d, aU int32
	var aV, aW, H, aX, aY, aZ, a0, I, q, a1, a2, a3, a4, a5, J, i int32
	var a6, a7, a8, a9, ba, bb, K, r, bc, bd, be, bf, bg, L, N, O int32
	var t, P, u, Q, R, s int32
	S = m.G0
	b = S - 96
	m.G0 = b
	v = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		s = v
		goto b
	}
	j = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	w = Fn4722(m, b+60, b+64, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[237])))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[243])))
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[244])))
	x = Fn4722(m, b+56, b+64, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[245]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[237])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[248])))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[249])))
	y = Fn4722(m, b+52, b+64, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[250]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248])))
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[252])))
	z = Fn4722(m, b+48, b+64, ak, al, am, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[253]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237])))
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248])))
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[255])))
	A = Fn4722(m, b+44, b+64, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[256]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	B = Fn4722(m, b+40, b+64, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262]))) = B
	if B == 0 {
		goto a
	}
	p = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237])))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[264])))
	aC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[265])))
	C = Fn4722(m, b+36, b+64, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[237])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	E = Fn4722(m, b+32, b+64, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237])))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[275])))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[276])))
	F = Fn4722(m, b+28, b+64, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[237])))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	G = Fn4722(m, b+24, b+64, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281]))) = G
	if G == 0 {
		goto a
	}
	d = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	I = Fn4722(m, b+20, b+64, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288]))) = I
	if I == 0 {
		goto a
	}
	q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237])))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	J = Fn4722(m, b+16, b+64, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[237])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297])))
	K = Fn4722(m, b+12, b+64, a9, ba, bb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[298]))) = K
	if K == 0 {
		goto a
	}
	r = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[237])))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[300])))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[301])))
	L = Fn4722(m, b+8, b+64, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[302]))) = L
	if L == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		s = 0
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	t = 0
	if O == t {
		R = t
		goto c
	}
	s = t
b:
	m.G0 = b + 96
	return s
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = R
	goto b
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		s = v
		goto b
	}
	u = -1
	Q = P + u
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		s = u
		goto b
	}
	R = u
	goto c
}
func Fn4811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, X, c, Y, t, u, E, Z, aa, h, p, ab, ac, ad, q, F int32
	var b, G, ae, j, af, ag, r, ah, ai, aj, H, I, v, ak, al, am int32
	var an, e, ao, ap, aq, ar, as, w, J, K, x, at, k, au, av, y int32
	var aw, ax, ay, az, f, aA, aB, aC, aD, aE, z, L, N, A, aF, l int32
	var aG, aH, B, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, C, O, P int32
	var d, Q, R, aR, aS, n, S, T, i, s, U, V, W, o int32
	var aT int64
	_, _ = ad, aj
	D = 0
	X = m.G0
	c = X - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	Y = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aT
	if l3 == D {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 95100
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 102944
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, r+102398, c)
	a = m.M
b:
	W = m.G1
	Fn4721(m, W+95045, 21, W+2237)
	a = m.M
	o = 0
d:
	m.G0 = c + 80
	return o
h:
	s = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if s == 0 {
		o = i
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		o = i
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	if V != 0 {
		o = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	o = i
	goto d
c:
	Fn4708(m, b)
	a = m.M
	T = m.G1
	Fn4721(m, T+95045, 21, T+2237)
	a = m.M
	i = 0
	goto h
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	aR = m.G24
	aS = m.G23
	if d != 0 {
		goto w
	}
	n = aR
x:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		i = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = S + 1
	i = n
	goto h
m:
	if x != 0 {
		d = x
		goto a
	}
	at = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[305])))
	au = m.G5
	if k != au {
		goto y
	}
	av = m.G5
	if b != av {
		goto e
	}
	d = 1
	goto a
f:
	e = m.Env.PyObject_RichCompare(m, b, j, int32(2))
	a = m.M
	if e == 0 {
		goto c
	}
	ao = m.G23
	if e == ao {
		goto n
	}
	ap = m.G24
	if e == ap {
		goto n
	}
	aq = m.G5
	if e != aq {
		goto z
	}
n:
	ar = m.G23
	w = base.B2i32(e == ar)
A:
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
	if w < 0 {
		goto c
	}
	x = w
	goto m
B:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = m.G22
	if v == ak {
		goto f
	}
	al = m.G25
	if v != al {
		goto C
	}
	if b != j {
		goto f
	}
	d = 1
	goto a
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
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
E:
	ae = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[304])))
	af = m.G5
	if j != af {
		goto B
	}
	ag = m.G5
	if b != ag {
		goto f
	}
	d = 1
	goto a
j:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	b = q
	goto i
k:
	Z = m.G1
	aa = Fn4805(m, l3, l1+l2<<2, c+64, c+76, l2, t, Z+95100)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aa < 0 {
		goto D
	}
	if l2 != 0 {
		b = h
		goto i
	}
	if h != 0 {
		b = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 95100
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 102944
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, p+102398, c+32)
	a = m.M
	goto b
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	goto k
C:
	am = m.G11
	if v != am {
		goto f
	}
	if b == j {
		d = 1
		goto a
	}
	an = m.Env.PyUnicode_Equal(m, b, j)
	a = m.M
	x = base.B2i32(an != 0)
	goto m
z:
	as = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	w = as
	goto A
p:
	if A != 0 {
		d = A
		goto a
	}
	aF = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[306])))
	aG = m.G5
	if l != aG {
		goto H
	}
	aH = m.G5
	if b != aH {
		goto g
	}
	d = 1
	goto a
e:
	f = m.Env.PyObject_RichCompare(m, b, k, int32(2))
	a = m.M
	if f == 0 {
		goto c
	}
	aA = m.G23
	if f == aA {
		goto q
	}
	aB = m.G24
	if f == aB {
		goto q
	}
	aC = m.G5
	if f != aC {
		goto I
	}
q:
	aD = m.G23
	z = base.B2i32(f == aD)
J:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto r
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if z < 0 {
		goto c
	}
	A = z
	goto p
y:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = m.G22
	if y == aw {
		goto e
	}
	ax = m.G25
	if y != ax {
		goto K
	}
	if b != k {
		goto e
	}
	d = 1
	goto a
K:
	ay = m.G11
	if y != ay {
		goto e
	}
	if b == k {
		d = 1
		goto a
	}
	az = m.Env.PyUnicode_Equal(m, b, k)
	a = m.M
	A = base.B2i32(az != 0)
	goto p
I:
	aE = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	z = aE
	goto J
g:
	g = m.Env.PyObject_RichCompare(m, b, l, int32(2))
	a = m.M
	if g == 0 {
		goto c
	}
	aM = m.G23
	if g == aM {
		goto s
	}
	aN = m.G24
	if g == aN {
		goto s
	}
	aO = m.G5
	if g != aO {
		goto L
	}
s:
	aP = m.G23
	C = base.B2i32(g == aP)
M:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto t
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if C < 0 {
		goto c
	}
	d = C
	goto a
H:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = m.G22
	if B == aI {
		goto g
	}
	aJ = m.G25
	if B != aJ {
		goto N
	}
	if b != l {
		goto g
	}
	d = 1
	goto a
N:
	aK = m.G11
	if B != aK {
		goto g
	}
	if b == l {
		d = 1
		goto a
	}
	aL = m.Env.PyUnicode_Equal(m, b, l)
	a = m.M
	d = base.B2i32(aL != 0)
	goto a
L:
	aQ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	C = aQ
	goto M
w:
	n = aS
	goto x
}
func Fn5673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, aI, d, e, aJ, aK, J, aL, aM, aN, aO, K, w, aP, L, aQ int32
	var aR, c, N, aS, aT, O, P, Q, l, aU, R, aV, r, s, t, x int32
	var S, T, U, aW, aX, y, V, W, o, b, i, j, aY, aZ, X, a0 int32
	var z, Y, A, Z, aa, B, C, ab, ac, a1, a2, a3, ad, ae, af, ag int32
	var a4, D, ah, u, ai, aj, E, ak, a5, h, a6, a7, F, G, al, am int32
	var an, ao, ap, p, aq, n, ar, q, as, at, au, av, aw, ax, ay, az int32
	var H, aA, aB, v, aC, aD, f, g, aE, aF, k, a8, aG, a9, aH int32
	I = 0
	aI = m.G0
	d = aI - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aJ {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aH = I
	}
v:
	m.G0 = d + 16
	return aH
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = a9
	goto v
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5574(m, l0)
	a = m.M
	goto i
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == 0 {
		goto d
	}
	aG = m.G1
	Fn5667(m)
	a = m.M
	Fn5563(m, aG+92072, k, aG+2479)
	a = m.M
	goto d
b:
	if f == 0 {
		k = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		k = g
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		k = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	goto a
c:
	j = o
w:
	if i != 0 {
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aY != aZ {
		goto y
	}
	if X <= j {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = *(*int32)(unsafe.Add(a, uint32(a0+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if Y < 1073741824 {
		aa = Y
		B = z
		goto j
	}
	C = z
k:
	D = j + 1
	ah = C
z:
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah
	if u == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		h = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = a5
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = m.G28
	if a6 == a7 {
		goto B
	}
	ap = d + 8
	p = h
	aq = -2147483648
	n = 0
C:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	q = Fn5557(m, p, ap, aq)
	a = m.M
	if n == ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aw = 36
	if q == 0 {
		f = b
		g = aw
		goto b
	}
	ax = Fn5666(m, l0, q, d+12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if ax == 1 {
		goto n
	}
	if ax != 0 {
		f = b
		g = aw
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	j = D
	goto w
p:
	y = 35
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		f = l
		g = y
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		f = l
		g = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = l
	g = y
	goto b
u:
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	if l2 == U {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	o = aX
	b = T
	i = aW
	goto c
t:
	aK = m.G5
	if l2 == aK {
		goto E
	}
	J = 34
	if l2 == 0 {
		k = J
		goto a
	}
	aL = m.G1
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.Env.PyErr_SetString(m, aN, aL+56199)
	a = m.M
	k = J
	goto a
E:
	aO = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[307])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if L == 0 {
		goto F
	}
	aQ = m.T0[L].(func(*base.Module, int32, int32) int32)(m, w, K)
	a = m.M
	c = aQ
G:
	if c != 0 {
		goto H
	}
	k = 35
	goto a
F:
	aR = m.Env.PyObject_GetAttr(m, w, K)
	a = m.M
	c = aR
	goto G
H:
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G12
	if N == aS {
		goto I
	}
	aT = m.G29
	if N != aT {
		goto J
	}
I:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O <= 1073741823 {
		goto K
	}
	o = 0
	b = c
	i = 0
	goto c
q:
	if 1073741823 < x {
		o = r
		b = s
		i = t
		goto c
	}
	S = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		o = r
		b = s
		i = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = r
	b = s
	i = t
	goto c
J:
	l = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if l == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aU)+112))
	if R == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	r = -1
	s = l
	t = R
	x = aV
	goto q
K:
	P = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = 0
	r = Q
	s = c
	t = Q
	x = P
	goto q
D:
	f = T
	g = 36
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
e:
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
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		goto d
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = ag + 1
	goto d
x:
	ab = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ab != 0 {
		D = j
		ah = ab
		goto z
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto e
	}
	a1 = m.G30
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = Fn5595(m, ac, a2)
	a = m.M
	if a3 != 0 {
		goto L
	}
	f = b
	g = 35
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
	C = B
	goto k
y:
	if X <= j {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+16+j<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		C = A
		goto k
	}
	aa = Z
	B = A
	goto j
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
B:
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
M:
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
N:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ap = d + 4
	p = F
	aq = 1
	n = G
	goto C
	goto n
}
func Fn5743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b, H, aq, j, I, u, J, v, K, ar, as, w, L, x, N int32
	var k, at, au, av, aw, ax, O, y, z, P, ay, Q, R, A, f, g int32
	var az, aA, aB, aC, S, d, B, T, C, aD, aE, U, V, aF, l, D int32
	var W, c, aG, aH, X, aI, aJ, Y, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, Z, aa, aU, aV, aW, aX, ab, ac, n, E, ad, ae, aY, o int32
	var F, G, af, e, p, ag, ah, q, ai, aj, h, r, aZ, a0, a1, s int32
	var ak, al, t, am, an, ao, i int32
	var a2 int64
	_, _ = av, a1
	ap = m.G0
	b = ap - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	a2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 45922
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 21592
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+102398, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ao = m.G1
	Fn5690(m, ao+45799, 26, ao+1117)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 45922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21592
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+102398, b+32)
	a = m.M
	goto b
t:
	h = f + 2
	goto a
u:
	h = f + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		C = B
		goto v
	}
	T = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	C = T
v:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = m.G11
	if aD != aE {
		goto w
	}
	if C <= 1073741823 {
		goto x
	}
	c = d
g:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[310])))
	if aH == 0 {
		goto h
	}
	X = 28
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[311])))
	Y = m.Env.PySequence_Contains(m, c, aJ)
	a = m.M
	if Y < 0 {
		n = X
		goto i
	}
	if Y == 0 {
		goto y
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[312])))
	aM = m.G44
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	Fn5736(m, aN, aL)
	a = m.M
	n = X
i:
	E = c
	ad = n
z:
	ae = m.G1
	Fn5690(m, ae+45799, ad, ae+1117)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	o = 0
	F = E
	G = aY
A:
	if 1073741823 < G {
		e = o
		goto j
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = af
	if af != 0 {
		e = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = o
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto k
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		i = e
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		i = e
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		A = l2
		goto B
	}
	y = l2
	z = b + 72 + l2<<2
	P = O
C:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if ay == 0 {
		h = y
		goto a
	}
	Q = y + 1
	R = P + -1
	if R != 0 {
		y = Q
		z = z + 4
		P = R
		goto C
	}
	A = Q
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = A
	g = b + 72 + A<<2
D:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if az == 0 {
		h = f
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aA != 0 {
		goto E
	}
	h = f + 1
	goto a
q:
	aw = m.G1
	ax = Fn5735(m, l3, I, b+56, b+72, l2, j, aw+45922)
	a = m.M
	if ax < 0 {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	ar = m.G1
	as = Fn5735(m, l3, I, b+56, b+72, l2, j, ar+45922)
	a = m.M
	if as < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto m
E:
	aB = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aB == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aC == 0 {
		goto u
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto D
	}
	goto e
o:
	if 1073741823 < D {
		c = l
		goto g
	}
	W = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		c = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto g
w:
	V = m.Env.PyObject_Str(m, d)
	a = m.M
	if V != 0 {
		goto J
	}
	E = d
	ad = 27
	goto z
x:
	U = C + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	l = d
	D = U
	goto o
J:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	l = V
	D = aF
	goto o
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		e = c
		goto j
	}
	ac = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	o = c
	F = c
	G = ac
	goto A
y:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[310])))
	if aP == 0 {
		goto h
	}
	aQ = m.G23
	if c == aQ {
		goto p
	}
	aR = m.G24
	if c == aR {
		goto p
	}
	aS = m.G5
	if c != aS {
		goto K
	}
p:
	aT = m.G23
	aa = base.B2i32(c == aT)
L:
	if aa != 0 {
		goto h
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[313])))
	aW = m.G44
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	Fn5736(m, aX, aV)
	a = m.M
	n = 29
	goto i
K:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= Z {
		aa = Z
		goto L
	}
	n = 29
	goto i
}
func Fn6009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, ay, b, az, B, C, L, D, aA, aB, h, p, aC, aD, aE, q int32
	var N, d, aF, O, aG, P, aH, r, aI, aJ, aK, Q, R, aL, f, S int32
	var T, aM, U, aN, V, aO, aP, c, W, X, Y, Z, aa, aQ, aR, ab int32
	var ac, E, k, F, aS, ad, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, s, e, a4, G, t, a5, a6, a7, ae, g, af, a8, a9, ag, ba int32
	var bb, H, ah, ai, aj, ak, al, am, an, ao, ap, I, J, l, n, u int32
	var v, w, aq, x, y, z, ar, as, i, j, at, au, A, av, aw, ax int32
	var o int32
	var bc int64
	_, _ = aE, aK
	K = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	az = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == K {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 102944
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+102398, b)
	a = m.M
a:
	ax = m.G1
	Fn5790(m, ax+84671, 428, ax+1713)
	a = m.M
	o = 0
b:
	m.G0 = b + 80
	return o
j:
	S = 0
	if f != 0 {
		goto s
	}
	T = 0
	W = T
	X = T
t:
	Y = 0
	l = Y
	n = Y
	u = W
	v = X
	w = 429
c:
	Fn5765(m, u)
	a = m.M
	Fn5765(m, v)
	a = m.M
	aq = m.G1
	Fn5790(m, aq+84671, w, aq+1713)
	a = m.M
	if n == 0 {
		i = l
		j = S
		goto d
	}
	x = l
	y = n
	z = S
u:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		i = x
		j = z
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		i = x
		j = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	i = x
	j = z
d:
	if i == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		o = j
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		o = j
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	if aw != 0 {
		o = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = j
	goto b
v:
	aL = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	f = aL
	goto j
w:
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	aF = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[315])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if P == 0 {
		goto v
	}
	aH = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	f = aH
	goto j
h:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	d = q
	goto f
i:
	D = 0
	aA = m.G1
	aB = Fn5908(m, l3, l1+l2<<2, b+64, D, b+60, l2, B, aA+86199, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB < D {
		goto w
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 102944
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+102398, b+32)
	a = m.M
	goto a
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto i
z:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G11
	if aQ != aR {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		k = d
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
	k = d
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G11
	if F != aS {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		e = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
	e = c
m:
	a4 = m.G1
	G = 431
	t = m.Env.PyObject_Repr(m, k)
	a = m.M
	if t == 0 {
		I = e
		J = G
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[317])))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a7 = m.G11
	if a6 == a7 {
		g = t
		goto C
	}
	ae = Fn5968(m, t, a5)
	a = m.M
	if ae == 0 {
		I = e
		J = G
		goto g
	}
	g = ae
C:
	af = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = 2
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = 25
	aj = 31
	ak = 7
	al = Fn5915(m, b+64, 4, ba+bb+H, ah<<(uint(ai)%32)>>(uint(aj)%32)+int32(uint32(ah)>>(uint(H)%32))&ak|(ag<<(uint(ai)%32)>>(uint(aj)%32)+int32(uint32(ag)>>(uint(H)%32))&ak))
	a = m.M
	if al == 0 {
		l = k
		n = c
		u = g
		v = e
		w = G
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	x = k
	y = c
	z = al
	goto u
s:
	aM = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[316])))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if V == 0 {
		goto D
	}
	aO = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	c = aO
E:
	if c != 0 {
		goto z
	}
	W = f
	X = 0
	goto t
D:
	aP = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	c = aP
	goto E
A:
	ac = m.Env.PyObject_Str(m, d)
	a = m.M
	if ac != 0 {
		k = ac
		goto l
	}
	E = 0
	l = E
	n = c
	u = E
	v = E
	w = 430
	goto c
g:
	l = k
	n = c
	u = 0
	v = I
	w = J
	goto c
B:
	aT = m.G25
	if F != aT {
		goto F
	}
	aU = m.G25
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+44))
	aW = m.T0[aV].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = aW
p:
	if s != 0 {
		e = s
		goto m
	}
	I = 0
	J = 431
	goto g
F:
	aX = m.G22
	if F == aX {
		aY = m.G22
		aZ = *(*int32)(unsafe.Add(a, uint32(aY)+44))
		a0 = m.T0[aZ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = a0
		goto p
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[317])))
	a3 = m.Env.PyObject_Format(m, c, a2)
	a = m.M
	s = a3
	goto p
}
func Fn6371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, ax, b, c, A, B, e, C, D, E, ay, r, s, F, t, G int32
	var H, I, az, aA, J, u, v, K, aB, L, N, w, h, i, aC, aD int32
	var aE, aF, O, x, P, y, Q, n, aG, aH, aI, aJ, R, j, d, aK int32
	var S, aL, aM, T, U, aN, V, aO, W, aP, aQ, X, aR, Y, aS, Z int32
	var aT, aU, aa, ab, ac, ad, z, ae, k, af, ag, ah, ai, aj, ak, al int32
	var am, an, l, o, aV, aW, aX, p, ao, ap, q, aq, ar, as, at, au int32
	var av, aw, f int32
	var aY int64
	_, _ = aI, aX
	g = 0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == g {
		f = g
		goto a
	}
	A = 2
	if A < l2 {
		goto p
	}
	B = A
q:
	e = m.Env.PyTuple_FromArray(m, l1+8, B+-2)
	a = m.M
	if e != 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		f = g
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		an = g
		goto h
	}
	f = g
a:
	m.G0 = b + 80
	return f
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aw = m.G1
	Fn6320(m, aw+77505, 22, aw+2851)
	a = m.M
	f = g
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 21592
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, o+102398, b+32)
	a = m.M
	goto f
s:
	l = i + 2
	goto c
t:
	l = i + 3
	goto c
h:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = an
	goto a
r:
	E = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	aY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aY
	if l3 == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto f
	}
	if r == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
u:
	H = 2
	if l2 < H {
		goto y
	}
	I = H
z:
	az = m.G1
	aA = Fn6367(m, l3, l1+l2<<2, b+56, c, b+72, I, r, az+78734, 1)
	a = m.M
	if aA < 0 {
		goto f
	}
	if 1 < l2 {
		goto d
	}
	J = (2 - l2) & 3
	if J == 0 {
		w = l2
		goto A
	}
	u = b + 72 + l2<<2
	v = l2
	K = J
B:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB == 0 {
		l = v
		goto c
	}
	L = v + 1
	N = K + -1
	if N != 0 {
		u = u + 4
		v = L
		K = N
		goto B
	}
	w = L
A:
	if uint32(l2+1) < 3 {
		goto d
	}
	h = b + 72 + w<<2
	i = w
C:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == 0 {
		l = i
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 0 {
		goto D
	}
	l = i + 1
	goto c
p:
	B = l2
	goto q
d:
	aJ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[322])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aK)+76))
	if S == 0 {
		goto E
	}
	aL = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d, R, j)
	a = m.M
	T = aL
F:
	U = 0
	if U <= T {
		goto G
	}
	z = 23
l:
	ae = m.G1
	Fn6320(m, ae+77505, z, ae+2851)
	a = m.M
	k = U
m:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if j == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		f = k
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		f = k
		goto a
	}
	an = k
	goto h
k:
	if l2 < 2 {
		goto H
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto d
y:
	I = l2
	goto z
D:
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE == 0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aF == 0 {
		goto t
	}
	O = i + 4
	if O != 2 {
		h = h + 16
		i = O
		goto C
	}
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+102398, b)
	a = m.M
	goto b
E:
	aM = m.Env.PyObject_SetAttr(m, d, R, j)
	a = m.M
	T = aM
	goto F
G:
	aN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[323])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if W == 0 {
		goto K
	}
	aP = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, d, V, e)
	a = m.M
	X = aP
L:
	if 0 <= X {
		goto M
	}
	z = 24
	goto l
K:
	aQ = m.Env.PyObject_SetAttr(m, d, V, e)
	a = m.M
	X = aQ
	goto L
M:
	aR = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[324])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if Z == 0 {
		goto N
	}
	aT = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, Y, c)
	a = m.M
	aa = aT
O:
	if 0 <= aa {
		goto P
	}
	z = 25
	goto l
N:
	aU = m.Env.PyObject_SetAttr(m, d, Y, c)
	a = m.M
	aa = aU
	goto O
P:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		k = ab
		goto m
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	k = ad
	goto m
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, at, b, au, u, v, E, w, av, aw, h, l, ax, ay, az, n int32
	var F, i, aA, G, aB, H, aC, o, aD, aE, aF, I, J, aG, d, K int32
	var L, N, aH, aI, O, e, P, x, Q, R, S, aJ, T, aK, y, aL int32
	var j, U, V, aM, aN, aO, W, f, aP, aQ, X, aR, c, aS, Y, aT int32
	var aU, Z, aV, aW, aX, aY, aa, ab, ac, ad, ae, af, ag, ah, ai, z int32
	var aj, ak, al, am, an, p, q, ao, r, A, aZ, B, C, s, ap, g int32
	var t, aq, ar, as, k int32
	var a0 int64
	_, _ = az, aF
	D = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	au = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == D {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7570
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+102398, b)
	a = m.M
a:
	as = m.G1
	Fn7453(m, as+7536, 162, as+996)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
l:
	K = 165
	if d != 0 {
		goto u
	}
	p = 0
	q = K
e:
	ao = m.G1
	Fn7453(m, ao+7536, q, ao+996)
	a = m.M
	r = p
	A = 0
v:
	if r == 0 {
		g = A
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	B = r
	C = aZ
	s = A
w:
	if 1073741823 < C {
		g = s
		goto c
	}
	ap = C + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	if ap != 0 {
		g = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	g = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t == 0 {
		k = g
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		k = g
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = g
	goto b
x:
	aG = m.Env.PyObject_GetAttr(m, i, G)
	a = m.M
	d = aG
	goto l
y:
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
f:
	aA = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[326])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if H == 0 {
		goto x
	}
	aC = m.T0[H].(func(*base.Module, int32, int32) int32)(m, i, G)
	a = m.M
	d = aC
	goto l
j:
	if l2 != 1 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	i = n
	goto f
k:
	w = 0
	av = m.G1
	aw = Fn7638(m, l3, l1+l2<<2, b+56, w, b+52, l2, u, av+7570, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < w {
		goto y
	}
	if l2 != 0 {
		i = h
		goto f
	}
	if h != 0 {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7570
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+102398, b+32)
	a = m.M
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	goto k
u:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
B:
	N = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = 0
	e = m.Env.PyObject_VectorcallMethod(m, aI, b+56, int32(-2147483646), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto g
	}
	x = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		R = x
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto g
	}
	R = Q
C:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if e == 0 {
		p = O
		q = K
		goto e
	}
	aJ = m.G5
	if e == aJ {
		goto D
	}
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[329])))
	y = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[330])))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aK, y, aL)
	a = m.M
	if j == 0 {
		goto E
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		f = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	f = j
m:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aQ = m.G29
	if aP != aQ {
		goto F
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		c = e
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
	c = e
n:
	if c == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if Y == 0 {
		goto G
	}
	aT = m.G1
	aU = m.Env.Py_EnterRecursiveCall(m, aT+10679)
	a = m.M
	if aU != 0 {
		goto d
	}
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, f, c, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Z != 0 {
		ac = Z
		goto o
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		goto d
	}
	aW = m.G1
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+42561)
	a = m.M
d:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if c == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	p = e
	q = 167
	goto e
q:
	p = e
	q = 167
	goto e
i:
	r = e
	A = ac
	goto v
D:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		g = ah
		goto c
	}
	z = m.G5
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	B = z
	C = aj
	s = z
	goto w
E:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto H
	}
	aM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, V, aN)
	a = m.M
	if aO == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	W = Fn7469(m, y)
	a = m.M
	if W == 0 {
		goto q
	}
	f = W
	goto m
F:
	aR = m.Env.PySequence_Tuple(m, e)
	a = m.M
	c = aR
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto i
G:
	aa = 0
	ab = m.Env.PyObject_Call(m, f, c, aa)
	a = m.M
	if ab == aa {
		goto d
	}
	ac = ab
	goto o
}
func Fn7665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ai, b, aj, r, s, x, t, ak, al, h, k, am, an, ao, l int32
	var y, d, ap, aq, ar, z, as, A, at, n, au, av, aw, B, C, ax int32
	var i, ay, az, D, E, F, aA, aB, aC, aD, aE, G, aF, H, aG, aH int32
	var e, I, aI, aJ, J, aK, aL, aM, c, K, L, aN, aO, aP, N, O int32
	var aQ, aR, o, P, Q, R, S, aS, T, U, V, W, p, u, X, Y int32
	var Z, q, aa, ab, ac, ad, v, ae, f, g, af, ag, ah, j int32
	var aT int64
	_, _ = ao, aw
	w = 0
	ai = m.G0
	b = ai - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aj = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aT
	if l3 == w {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39116
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, n+102398, b)
	a = m.M
a:
	ah = m.G1
	Fn7453(m, ah+39082, 170, ah+996)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
b:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		j = g
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	goto c
h:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	ad = m.G1
	Fn7453(m, ad+39082, aa, ad+996)
	a = m.M
	v = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == v {
		j = v
		goto c
	}
	f = ae
	g = v
	goto b
j:
	Z = m.G1
	Fn7453(m, Z+39082, Y, Z+996)
	a = m.M
	f = d
	g = 0
	goto b
k:
	aE = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[326])))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if H == 0 {
		goto s
	}
	aG = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	e = aG
t:
	if e != 0 {
		goto u
	}
	Y = 173
	goto j
l:
	if i == 0 {
		goto m
	}
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[332])))
	D = m.Env.PySequence_Contains(m, i, az)
	a = m.M
	if 0 <= D {
		goto v
	}
	q = i
	aa = 172
	goto h
w:
	ax = m.Env.PyObject_GetAttr(m, d, z)
	a = m.M
	i = ax
	goto l
x:
	if h == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[331])))
	if aq == 0 {
		goto k
	}
	ar = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[326])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if A == 0 {
		goto w
	}
	at = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	i = at
	goto l
f:
	if l2 != 1 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	d = l
	goto e
g:
	t = 0
	ak = m.G1
	al = Fn7638(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ak+39116, t)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if al < t {
		goto x
	}
	if l2 != 0 {
		d = h
		goto e
	}
	if h != 0 {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 39116
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 102944
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, k+102398, b+32)
	a = m.M
	goto a
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
m:
	Y = 172
	goto j
v:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto n
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if D == 1 {
		goto k
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[333])))
	aC = m.G44
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Fn7503(m, aD, aB, 0)
	a = m.M
	goto m
s:
	aH = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	e = aH
	goto t
u:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = m.G9
	aJ = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[332])))
	if I == aI {
		goto A
	}
	aK = m.G33
	if I != aK {
		goto B
	}
A:
	aL = Fn7650(m, e, J)
	a = m.M
	c = aL
C:
	if c != 0 {
		goto D
	}
	q = e
	aa = 173
	goto h
B:
	aM = m.Env.PyObject_GetItem(m, e, J)
	a = m.M
	c = aM
	goto C
D:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto o
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[334])))
	aP = m.Env.PyObject_HasAttrWithError(m, c, aO)
	a = m.M
	switch aP + 1 {
	case 0:
		R = 175
		goto E
	case 1:
		goto d
	default:
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
F:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto p
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if o != 0 {
		goto G
	}
	R = 176
E:
	S = m.G1
	Fn7453(m, S+39082, R, S+996)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 0
	u = aS
H:
	if 1073741823 < u {
		f = d
		g = p
		goto b
	}
	X = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		f = d
		g = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = d
	g = p
	goto b
d:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V <= 1073741823 {
		goto I
	}
	f = d
	g = c
	goto b
G:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
I:
	W = V + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	p = c
	u = W
	goto H
}
func Fn7688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, as, b, g, at, au, B, av, aw, ax, ay, az, aA, aB, h, C int32
	var D, aC, aD, j, E, F, G, H, I, J, aE, n, K, L, N, s int32
	var O, aF, t, aG, k, P, Q, aH, aI, aJ, R, d, aK, S, aL, T int32
	var aM, aN, e, o, U, aO, aP, u, v, V, W, X, Y, l, i, Z int32
	var aa, aQ, ab, f, ac, ad, ae, af, p, aR, ag, w, aS, ah, aT, aU int32
	var ai, q, aj, aV, ak, x, aW, al, aX, aY, y, r, am, an, ao, z int32
	var ap, c, aZ, aq, a0, ar int32
	A = 0
	as = m.G0
	b = as - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch at {
	case 0:
		goto o
	case 1:
		goto p
	default:
		ar = A
	}
q:
	m.G0 = b + 16
	return ar
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ar = a0
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7481(m, l0)
	a = m.M
	goto g
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == 0 {
		goto b
	}
	Fn7673(m, 0)
	a = m.M
	aq = m.G1
	Fn7453(m, aq+36819, c, aq+996)
	a = m.M
	goto b
r:
	z = 269
	if 1073741823 < o {
		c = z
		goto a
	}
	ap = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		c = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = z
	goto a
s:
	if 1073741823 < q {
		c = p
		goto a
	}
	ao = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = p
	goto a
c:
	aV = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[335])))
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	al = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if al == 0 {
		goto t
	}
	aX = m.T0[al].(func(*base.Module, int32, int32) int32)(m, x, ak)
	a = m.M
	y = aX
u:
	if y != 0 {
		goto v
	}
	c = 270
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	O = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[329])))
	t = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[337])))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aF, t, aG)
	a = m.M
	if k == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	d = k
h:
	aK = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[338])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if T == 0 {
		goto x
	}
	aM = m.T0[T].(func(*base.Module, int32, int32) int32)(m, d, S)
	a = m.M
	e = aM
y:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto r
	}
	if 1073741823 < o {
		goto i
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = m.G28
	if aO == aP {
		goto z
	}
	l = e
	i = 0
	Z = -2147483647
	aa = b + 8
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	ab = 0
	f = Fn7464(m, l, aa, Z, ab)
	a = m.M
	if i == ab {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	p = 269
	if f == 0 {
		c = p
		goto a
	}
	aR = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[335])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if ah == 0 {
		goto B
	}
	aT = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, w, ag, f)
	a = m.M
	ai = aT
C:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if ai < 0 {
		goto s
	}
	if 1073741823 < q {
		goto c
	}
	aj = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
p:
	if l2 != 0 {
		goto D
	}
	c = 268
	goto a
o:
	au = m.G5
	if l2 == au {
		goto E
	}
	B = 266
	if l2 == 0 {
		c = B
		goto a
	}
	av = m.G1
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+56199)
	a = m.M
	c = B
	goto a
E:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[335])))
	aB = m.Env.PyObject_HasAttrWithError(m, az, aA)
	a = m.M
	switch aB + 1 {
	case 0:
		c = 267
		goto a
	case 1:
	default:
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
F:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	j = m.Env.PyObject_VectorcallMethod(m, aD, b+4, int32(-2147483647), D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto k
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	G = 268
	if j == 0 {
		c = G
		goto a
	}
	H = Fn7681(m, l0, j, b+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if H == 1 {
		goto G
	}
	if H != 0 {
		c = G
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = aE
	goto d
G:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
D:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < N {
		s = l2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = N + 1
	s = l2
	goto d
w:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto m
	}
	aH = m.G17
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, Q, aI)
	a = m.M
	if aJ != 0 {
		goto H
	}
	c = 269
	goto a
m:
	R = Fn7469(m, t)
	a = m.M
	if R != 0 {
		d = R
		goto h
	}
	c = 269
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
x:
	aN = m.Env.PyObject_GetAttr(m, d, S)
	a = m.M
	e = aN
	goto y
z:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
J:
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
	l = u
	i = v
	Z = 2
	aa = b + 4
	goto A
B:
	aU = m.Env.PyObject_SetAttr(m, w, ag, f)
	a = m.M
	ai = aU
	goto C
t:
	aY = m.Env.PyObject_GetAttr(m, x, ak)
	a = m.M
	y = aY
	goto u
v:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	if r == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
}
func Fn8326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, ay, b, e, az, aA, y, aB, aC, aD, z, aE, o, A, aF, aG int32
	var aH, B, C, aI, aJ, d, D, aK, aL, aM, s, t, E, F, G, H int32
	var j, g, I, J, aN, aO, K, k, L, N, O, P, Q, R, S, T int32
	var aP, p, U, V, W, h, X, aQ, f, aR, aS, u, v, Y, Z, aa int32
	var ab, l, i, ac, ad, aT, aU, aV, ae, n, af, ag, ah, ai, aj, ak int32
	var al, am, w, an, ao, q, ap, aq, ar, aW, aX, aY, r, as, at, c int32
	var aZ, au, av, aw, a0, a1, ax int32
	_, _ = aH, aY
	x = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	az = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch az {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
		ax = x
	}
s:
	m.G0 = b + 64
	return ax
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ax = a1
	goto s
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8126(m, l0)
	a = m.M
	goto d
c:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		goto b
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aw + 1
	goto b
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == 0 {
		goto b
	}
	au = m.G1
	Fn8322(m)
	a = m.M
	Fn8113(m, au+34498, c, au+2298)
	a = m.M
	goto b
t:
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 5645
	aW = m.G18
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, ar+55644, b+16)
	a = m.M
	r = 62
	if d == 0 {
		c = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		c = r
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = r
	goto a
r:
	if l2 != 0 {
		goto c
	}
	c = 63
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		f = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f = aQ
u:
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = m.G28
	if aR == aS {
		goto v
	}
	l = f
	i = 0
	ac = b + 32 | 4
	ad = -2147483645
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	ae = 0
	n = Fn8111(m, l, ac, ad, ae)
	a = m.M
	if i == ae {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aj = 63
	if n == 0 {
		c = aj
		goto a
	}
	ak = Fn8321(m, l0, n, b+60)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto k
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if ak == 1 {
		goto x
	}
	if ak != 0 {
		c = aj
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
q:
	if l2 != 0 {
		goto y
	}
	c = 62
	goto a
p:
	aA = m.G5
	if l2 == aA {
		goto z
	}
	y = 61
	if l2 == 0 {
		c = y
		goto a
	}
	aB = m.G1
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+56199)
	a = m.M
	c = y
	goto a
z:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	o = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if o == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = A + 46763
		aF = m.G18
		aG = *(*int32)(unsafe.Add(a, uint32(aF)))
		aH = m.Env.PyErr_Format(m, aG, A+55644, b)
		a = m.M
		c = 62
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		d = o
		D = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	d = aJ
	D = C
A:
	aK = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aK == 0 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = m.G28
	if aL == aM {
		goto B
	}
	j = d
	g = 0
	I = b + 36
	J = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	K = 0
	k = Fn8111(m, j, I, J, K)
	a = m.M
	if g == K {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	Q = 62
	if k == 0 {
		c = Q
		goto a
	}
	R = Fn8321(m, l0, k, b+60)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if R == 1 {
		goto D
	}
	if R != 0 {
		c = Q
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h = aP
	goto e
B:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
E:
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
F:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto n
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	j = s
	g = t
	I = b + 32
	J = 2
	goto C
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto h
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
y:
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < W {
		h = l2
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = W + 1
	h = l2
	goto e
v:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Y + 1
G:
	Z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Z + 1
H:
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
	l = u
	i = v
	ac = b + 32
	ad = 4
	goto w
x:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto d
}
func Fn8416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, t, u, D, v, aw, ax, e, o, ay, az, aA, p int32
	var E, w, F, G, aB, x, aC, h, H, q, aD, aE, aF, I, J, K int32
	var aG, aH, aI, L, c, r, N, aJ, aK, aL, O, aM, d, aN, aO, y int32
	var z, P, Q, R, S, T, f, i, U, V, j, W, X, Y, Z, aP int32
	var aQ, A, B, aa, ab, ac, ad, ae, g, k, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, l, s, ar, as, at, n int32
	var aR int64
	_, _, _ = aA, aF, aL
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	av = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	if l3 == C {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 32049
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 102944
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+102398, b+16)
	a = m.M
a:
	at = m.G1
	Fn8113(m, at+31903, 579, at+2298)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		n = l
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		n = l
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = l
	goto c
b:
	aq = m.G1
	Fn8113(m, aq+31903, 581, aq+2298)
	a = m.M
	l = 0
	goto j
d:
	r = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if r != 0 {
		goto r
	}
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 30598
	aJ = m.G18
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, N+55644, b)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
t:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto u
	}
	aG = m.G17
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, K, aH)
	a = m.M
	if aI == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	L = Fn8120(m, x)
	a = m.M
	if L == 0 {
		goto b
	}
	c = L
	goto d
v:
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[340])))
	x = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[341])))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aB, x, aC)
	a = m.M
	if h == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	c = h
	goto d
h:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	w = p
	goto e
i:
	v = 0
	aw = m.G1
	ax = Fn8310(m, l3, l1+l2<<2, b+72, v, b+68, l2, t, aw+32049, v)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax < v {
		goto v
	}
	if l2 != 0 {
		w = e
		goto e
	}
	if e != 0 {
		w = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 32049
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 102944
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+102398, b+48)
	a = m.M
	goto a
p:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto i
r:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < O {
		d = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = O + 1
	aM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d = aM
y:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = m.G28
	if aN == aO {
		goto z
	}
	T = b + 76
	f = 0
	i = d
	U = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	V = 0
	j = Fn8111(m, i, T, U, V)
	a = m.M
	if f == V {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if j == 0 {
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G28
	if aP == aQ {
		goto B
	}
	ae = -2147483647
	g = 0
	k = c
	af = b + 76
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ag = 0
	ah = Fn8111(m, k, af, ae, ag)
	a = m.M
	if g == ag {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	if ah != 0 {
		l = ah
		goto j
	}
	goto b
z:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
E:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	T = b + 72
	f = z
	i = y
	U = 2
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
F:
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ab {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ab + 1
G:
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
	ae = 2
	g = B
	k = A
	af = b + 72
	goto C
}
func Fn9263(m *base.Module) int32 {
	a := m.M
	var ac, b, u, ad, v, l, ae, w, n, af, ag, x, y, ah, z, A int32
	var ai, B, c, aj, ak, al, am, an, C, h, ao, ap, aq, D, o, ar int32
	var as, E, i, at, au, av, F, d, aw, ax, ay, az, G, H, I, j int32
	var aA, aB, aC, J, K, aD, L, aE, aF, N, p, O, q, aG, P, Q int32
	var R, aH, S, T, U, aI, e, r, aJ, aK, V, f, s, aL, aM, W int32
	var g, k, aN, aO, aP, X, t, Y, Z, aa, ab int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY int64
	ac = m.G0
	b = ac - 32
	m.G0 = b
	u = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[343]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	aQ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aQ
	w = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[346]))) = w
	if w == 0 {
		goto a
	}
	n = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[349]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[350]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[352]))) = B
	if B == 0 {
		goto a
	}
	c = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	C = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[358]))) = C
	if C == 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[359]))) = D
	if D == 0 {
		goto a
	}
	o = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[362]))) = E
	if E == 0 {
		goto a
	}
	i = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	F = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[365]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = az
	G = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[368]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aR
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[370]))) = I
	if I == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	J = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[373]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[374]))) = L
	if L == 0 {
		goto a
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = m.G1
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[375]))) = N
	if N == 0 {
		goto a
	}
	p = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	O = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[378]))) = O
	if O == 0 {
		goto a
	}
	q = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	aU = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aU
	P = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[381]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[383]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aV
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[385]))) = U
	if U == 0 {
		goto a
	}
	aI = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aI
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	r = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	V = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[388]))) = V
	if V == 0 {
		goto a
	}
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	s = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	W = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[389]))) = W
	if W == 0 {
		goto a
	}
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	k = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	X = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[391]))) = X
	if X == 0 {
		goto a
	}
	t = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aX
	Y = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[394]))) = Y
	if Y == 0 {
		goto a
	}
	Z = m.G1
	aY = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[396]))) = aa
	if aa != 0 {
		ab = 0
		goto b
	}
a:
	ab = -1
b:
	m.G0 = b + 32
	return ab
}
func Fn11129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ak, b, al, q, r, x, s, am, an, e, l, ao, ap, aq, n int32
	var y, c, f, ar, as, at, o, au, av, aw, z, A, B, C, D, p int32
	var t, ax, ay, az, E, F, aA, aB, d, G, H, I, J, aC, aD, j int32
	var K, u, L, N, O, P, Q, aE, aF, g, R, S, aG, aH, T, U int32
	var V, W, aI, aJ, X, Y, Z, aa, ab, h, ac, ad, ae, af, ag, ah int32
	var v, i, ai, aj, k int32
	var aK int64
	_, _ = aq, aw
	w = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	al = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == w {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	au = m.G15
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+102398, b)
	a = m.M
a:
	ag = m.G1
	Fn10991(m, ag+92053, 68, ag+2375)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		k = i
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = i
	goto c
e:
	ah = m.G1
	Fn10991(m, ah+92053, 69, ah+2375)
	a = m.M
	v = 0
	if c == v {
		k = v
		goto c
	}
	i = v
	goto b
q:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	C = b + 68
	D = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[398])))
	t = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[399])))
	if t != ax {
		goto s
	}
	E = 24
t:
	F = *(*int32)(unsafe.Add(a, uint32(p+E)))
	if F == 0 {
		goto j
	}
	aA = m.T0[F].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, C, -2147483646, 0)
	a = m.M
	d = aA
u:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if d == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, aD, b+64, int32(-2147483647), J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto f
	}
	u = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		N = u
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto f
	}
	N = L
w:
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if j == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
x:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, aF, b+64, int32(-2147483647), Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g != 0 {
		goto y
	}
	aa = 70
z:
	ab = m.G1
	Fn10991(m, ab+92053, aa, ab+2375)
	a = m.M
	h = 0
g:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if g == 0 {
		i = h
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		i = h
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = h
	goto b
A:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto q
	}
	ar = m.G1
	as = m.G6
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+42410)
	a = m.M
	goto e
h:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		c = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	c = n
	goto d
i:
	s = 0
	am = m.G1
	an = Fn11118(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, am+92072, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an < s {
		goto A
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+102398, b+32)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
j:
	aB = m.Env.PyObject_VectorcallDict(m, p, C, int32(-2147483646), int32(0))
	a = m.M
	d = aB
	goto u
s:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+85)))
	if ay&8 == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+28))
	E = az
	goto t
y:
	aG = m.G5
	if j == aG {
		goto C
	}
	aH = m.G5
	if g != aH {
		goto D
	}
C:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		h = T
		goto g
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	h = V
	goto g
D:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	X = m.Env.PyObject_VectorcallMethod(m, aJ, b+64, int32(-2147483645), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if X != 0 {
		h = X
		goto g
	}
	aa = 73
	goto z
}
func Fn11621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, x, ay, y, z, K, A, L, B, N, C, O, az, aA, P int32
	var aB, g, Q, h, R, aC, S, aD, T, i, aE, D, aF, E, j, U int32
	var V, k, W, F, G, H, X, I, Y, aG, l, Z, J, aH, aa, aI int32
	var ab, c, aJ, ac, ad, aK, aL, aM, d, e, aN, aO, n, o, ae, af int32
	var p, ag, ah, q, ai, aj, r, ak, al, am, s, aP, aQ, aR, t, an int32
	var ao, u, ap, aq, v, ar, as, w, at, au, av, f int32
	var aw, aS, aT int64
	_, _, _ = aJ, aM, aR
	ax = m.G0
	b = ax - 112
	m.G0 = b
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	x = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ay
	aS = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 744
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 21592
	aJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	ac = c + 4913
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 2 {
		goto w
	}
	ad = 4
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, c+102398, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	av = m.G1
	Fn11252(m, av+726, 2248, av+2891)
	a = m.M
	f = 0
c:
	m.G0 = b + 112
	return f
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21592
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+102398, b+32)
	a = m.M
	goto d
a:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = Fn11622(m, aN, aO, e, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if o == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if q == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		f = n
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		f = n
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		f = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = n
	goto c
k:
	E = 0
	switch l2 + -2 {
	case 0:
		F = E
		G = E
		goto q
	case 1:
		V = E
		goto r
	case 2:
		goto y
	default:
		goto t
	}
l:
	az = m.G1
	aA = Fn11405(m, l3, l1+l2<<2, b+64, b+96, l2, y, az+744)
	a = m.M
	if aA < 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P != 0 {
		h = P
		goto z
	}
	aB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[406])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	h = g
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R != 0 {
		i = R
		goto B
	}
	aC = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < S {
		goto C
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = S + 1
C:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	i = T
B:
	if 1 < uint32(l2) {
		d = i
		e = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aE == 0 {
		am = l2
		goto p
	}
	D = l2 + 1
	if D == 2 {
		d = i
		e = h
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+D<<2)))
	if aF == 0 {
		am = D
		goto p
	}
	d = i
	e = h
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	goto l
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	goto m
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto n
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto o
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if G != 0 {
		J = G
		goto J
	}
	aG = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[406])))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	J = l
J:
	if F != 0 {
		d = F
		e = J
		goto a
	}
	aH = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aa {
		goto L
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aa + 1
L:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	d = ab
	e = J
	goto a
r:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	F = V
	G = k
	goto q
y:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	V = j
	goto r
u:
	ac = c + 5666
	goto v
w:
	ad = 2
	goto x
}
func Fn12192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, b, e, aI, aJ, aK, aL, aM, F, G, aN, aO, aP, r, aQ, H int32
	var I, J, y, aR, d, z, K, L, aS, aT, aU, s, N, O, P, aV int32
	var A, aW, k, Q, R, aX, aY, aZ, S, f, a0, T, a1, U, a2, a3 int32
	var c, V, W, a4, g, X, a5, a6, a7, Y, Z, aa, ab, a8, a9, ac int32
	var l, ad, ae, ba, bb, B, C, af, ag, ah, ai, j, aj, n, ak, bc int32
	var bd, al, am, an, ao, ap, aq, ar, t, as, at, au, av, aw, ax, ay int32
	var az, o, p, q, u, v, w, aA, aB, h, i, aC, aD, aE, aF, D int32
	var be, aG, x, E int32
	_, _ = aP, a7
	aH = m.G0
	b = aH - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto v
	case 1:
		goto w
	default:
		E = 0
	}
j:
	m.G0 = b + 32
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12091(m, l0)
	a = m.M
	E = x
	goto j
a:
	D = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == D {
		x = D
		goto b
	}
	aG = m.G1
	Fn12198(m)
	a = m.M
	Fn12080(m, aG+26275, 81, aG+1955)
	a = m.M
	x = D
	goto b
c:
	if h == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
k:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		h = u
		i = w
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		h = u
		i = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = u
	i = w
	goto c
d:
	if p == 0 {
		h = o
		i = q
		goto c
	}
	u = o
	v = p
	w = q
	goto k
e:
	az = 0
	o = az
	p = d
	q = az
	goto d
l:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		x = aw
		goto b
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	x = ay
	goto b
x:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
y:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
z:
	ab = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	ac = 0
	l = m.Env.PyObject_VectorcallMethod(m, a9, b+20, int32(-2147483646), ac)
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
	if l == 0 {
		o = ac
		p = d
		q = c
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G28
	if ba == bb {
		goto A
	}
	j = 0
	aj = b + 24
	n = c
	ak = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bd
	al = Fn12087(m, n, aj, ak)
	a = m.M
	if j == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if al == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	E = al
	goto j
q:
	o = 0
	p = Y
	q = Z
	goto d
r:
	K = m.T0[z].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if K != 0 {
		goto C
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto l
	}
	aS = m.G30
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = Fn12102(m, L, aT)
	a = m.M
	if aU != 0 {
		goto x
	}
	goto e
w:
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	if l2 == y {
		Y = J
		Z = y
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = J
	z = aR
	goto r
v:
	aJ = m.G5
	if l2 == aJ {
		goto D
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+26685)
	a = m.M
	goto a
D:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = G + 95682
		aN = m.G43
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, G+7274, b)
		a = m.M
		goto a
	}
	r = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if r == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if H != 0 {
		d = r
		z = H
		goto r
	}
	I = 0
	u = I
	v = r
	w = I
	goto k
C:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	if s == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[407])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[408])))
	aW = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aV, A, aW)
	a = m.M
	if k == 0 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		f = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	f = k
s:
	a0 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[412])))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if U == 0 {
		goto F
	}
	a2 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	c = a2
G:
	if c != 0 {
		goto H
	}
	o = f
	p = d
	q = 0
	goto d
E:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto I
	}
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, R, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	S = Fn12105(m, A)
	a = m.M
	if S == 0 {
		goto e
	}
	f = S
	goto s
F:
	a3 = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	c = a3
	goto G
H:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if g != 0 {
		goto y
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X + 44445
	a5 = m.G18
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, X+55644, b+16)
	a = m.M
	Y = d
	Z = c
	goto q
A:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = af + 1
J:
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ag + 1
K:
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
	j = C
	aj = b + 20
	n = B
	ak = 3
	goto B
}
func Fn12327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aL, g, c, aM, aN, aO, aP, aQ, k, N, aR, aS, aT, O, aU, aV int32
	var P, Q, o, aW, R, S, T, v, aX, aY, b, l, w, h, aZ, a0 int32
	var U, a1, x, V, y, W, z, X, A, Y, Z, a2, a3, a4, aa, ab int32
	var ac, ad, ae, af, B, p, ag, ah, ai, a5, C, a6, n, aj, ak, a7 int32
	var a8, a9, al, f, ba, am, bb, an, bc, bd, d, ao, ap, aq, be, bf int32
	var bg, e, ar, D, as, at, au, bh, bi, bj, bk, av, aw, ax, ay, az int32
	var E, aA, bl, aB, q, aC, aD, F, G, H, I, J, r, s, t, aE int32
	var aF, i, j, aG, aH, aI, aJ, K, bm, aK, u, L int32
	_ = aT
	aL = m.G0
	g = aL - 16
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aM {
	case 0:
		goto v
	case 1:
		goto w
	default:
		L = 0
	}
l:
	m.G0 = g + 16
	return L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12236(m, l0)
	a = m.M
	L = u
	goto l
a:
	K = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == K {
		u = K
		goto b
	}
	aK = m.G1
	Fn12322(m)
	a = m.M
	Fn12224(m, aK+26275, 67, aK+2271)
	a = m.M
	u = K
	goto b
c:
	if i == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	if j == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
m:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		i = r
		j = t
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aF
	if aF != 0 {
		i = r
		j = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = r
	j = t
	goto c
n:
	if I == 0 {
		i = H
		j = J
		goto c
	}
	r = H
	s = I
	t = J
	goto m
g:
	H = 0
	I = F
	J = G
	goto n
h:
	h = w
x:
	if l != 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = m.G12
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aZ != a0 {
		goto z
	}
	if U <= h {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(a1+h<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V < 1073741824 {
		z = x
		X = V
		goto o
	}
	A = x
p:
	af = A
	B = h + 1
A:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	if p == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	ai = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[413])))
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[414])))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a5, C, a6)
	a = m.M
	if n == 0 {
		goto B
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		f = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aj + 1
	f = n
q:
	ba = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[415])))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if an == 0 {
		goto C
	}
	bc = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	d = bc
D:
	if d == 0 {
		F = b
		G = f
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
E:
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = be
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bg, g+8, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto j
	}
	D = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		at = D
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto j
	}
	at = as
F:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if e == 0 {
		goto e
	}
	bh = m.G23
	if e == bh {
		goto s
	}
	bi = m.G24
	if e == bi {
		goto s
	}
	bj = m.G5
	if e != bj {
		goto G
	}
s:
	bk = m.G23
	ax = base.B2i32(e == bk)
H:
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if ax != 0 {
		h = B
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		aB = E
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aA + 1
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = bl
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = aB
	goto l
w:
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if l2 == v {
		F = T
		G = v
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = T
	l = aX
	w = aY
	goto h
v:
	aN = m.G5
	if l2 == aN {
		goto J
	}
	if l2 == 0 {
		goto a
	}
	aO = m.G1
	aP = m.G15
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+26685)
	a = m.M
	goto a
J:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = N + 95682
		aR = m.G43
		aS = *(*int32)(unsafe.Add(a, uint32(aR)))
		aT = m.Env.PyErr_Format(m, aS, N+7274, g)
		a = m.M
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aU = m.G12
	if O == aU {
		goto K
	}
	aV = m.G29
	if O != aV {
		goto L
	}
K:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		Q = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
	Q = 0
M:
	b = k
	l = Q
	w = 0
	goto h
L:
	o = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if o == 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	if R != 0 {
		b = o
		l = R
		w = -1
		goto h
	}
	S = 0
	r = S
	s = o
	t = S
	goto m
e:
	F = b
	G = 0
	goto g
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto u
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		u = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	u = ae
	goto b
y:
	Y = m.T0[l].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Y != 0 {
		af = Y
		B = h
		goto A
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto d
	}
	a2 = m.G30
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn12247(m, Z, a3)
	a = m.M
	if a4 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
	A = z
	goto p
z:
	if U <= h {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		A = y
		goto p
	}
	z = y
	X = W
	goto o
B:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto N
	}
	a7 = m.G17
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ak, a8)
	a = m.M
	if a9 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	al = Fn12231(m, C)
	a = m.M
	if al == 0 {
		goto e
	}
	f = al
	goto q
C:
	bd = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	d = bd
	goto D
G:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aw < av {
		H = e
		I = b
		J = av
		goto n
	}
	ax = aw
	goto H
}
