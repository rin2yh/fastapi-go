//go:build !arm64 && !amd64

package p122

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p121"
	"unsafe"
)

func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aF, b, I, y, z, J, A, K, B, L, aG, aH, N, aI, O int32
	var aJ, P, j, aK, C, aL, k, Q, D, E, R, F, S, aM, T, aN int32
	var U, g, aO, V, W, aP, aQ, aR, f, X, l, G, H, Y, aS, Z int32
	var aa, d, aT, aU, ab, ac, ad, ae, c, af, ag, ah, aV, n, aW, aX int32
	var ai, aY, o, aj, ak, h, al, am, an, ao, ap, aq, e, p, ar, as int32
	var q, at, au, r, av, aw, ax, s, aZ, a0, a1, t, ay, az, u, aA int32
	var aB, v, aC, aD, aE, i int32
	var a2, a3, w int64
	_, _, _, _ = aO, aR, aT, a1
	x = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 25109
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	aO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6388
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+122245, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aE = m.G1
	Fn256(m, aE+25075, 51, aE+3800)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 25109
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, s+122245, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[2])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[3])))
	if Y < 1 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aS != 36 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[3]))) = aa
	d = *(*int32)(unsafe.Add(a, uint32(Z+899572+aa<<2)+872))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = w
	aT = m.Env.PyObject_Init(m, d, l)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
B:
	aV = m.G2
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	o = Fn365(m, aW, aV+19, aX, c, ai, ai, aY)
	a = m.M
	if o == 0 {
		h = c
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = o
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = o
		goto q
	}
	e = o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		i = e
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		i = e
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = e
	goto c
k:
	switch l2 + -2 {
	case 0:
		D = x
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aG = m.G1
	aH = Fn354(m, l3, l1+l2<<2, b+64, b+80, l2, y, aG+25109)
	a = m.M
	if aH < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		j = N
		goto D
	}
	aI = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto E
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	j = P
D:
	if 1 < uint32(l2) {
		f = j
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		ax = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		f = j
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aL == 0 {
		ax = C
		goto o
	}
	f = j
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		f = D
		goto a
	}
	aM = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < T {
		goto K
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	f = U
	goto a
C:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	D = k
	goto r
u:
	V = g + 6849
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto d
h:
	al = m.G1
	Fn256(m, al+25075, 51, al+3800)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		e = 0
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto d
	}
	ap = h
	aq = ao
	goto q
p:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+152))
	ab = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		h = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	h = ae
	goto h
}
func Fn1808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, u, aA, i, G, v, H, w, I, x, J, y, K, aB, aC int32
	var z, L, A, N, B, O, C, P, j, aD, aE, aF, aG, aH, Q, R int32
	var D, S, E, aI, T, U, F, d, e, aJ, aK, aL, aM, V, W, c int32
	var X, Y, aN, aO, k, Z, aa, ab, ac, ad, ae, af, ag, f, ah, ai int32
	var l, aj, ak, n, al, am, o, an, ao, g, p, aP, aQ, aR, q, ap int32
	var aq, r, ar, as, s, at, au, t, av, aw, ax, h int32
	var ay, aS, aT int64
	_, _ = aF, aR
	az = m.G0
	b = az - 112
	m.G0 = b
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	u = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aS = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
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
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 85988
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, j+122245, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	ax = m.G1
	Fn1707(m, ax+85958, 188, ax+3009)
	a = m.M
	h = 0
d:
	m.G0 = b + 112
	return h
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 85988
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27185
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+122245, b+32)
	a = m.M
	goto b
w:
	g = e + 2
	goto a
x:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
y:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		f = ad
		goto q
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	f = af
q:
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if l == 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if n == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o == 0 {
		h = f
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		h = f
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = f
	goto d
s:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		F = l2
		goto A
	}
	D = b + 96 + l2<<2
	S = R
	E = l2
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		g = E
		goto a
	}
	T = E + 1
	U = S + -1
	if U != 0 {
		D = D + 4
		S = U
		E = T
		goto B
	}
	F = T
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + F<<2
	e = F
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ == 0 {
		g = e
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aK != 0 {
		goto D
	}
	g = e + 1
	goto a
t:
	aG = m.G1
	aH = Fn1792(m, l3, G, b+64, b+96, l2, i, aG+85988)
	a = m.M
	if aH < 0 {
		goto b
	}
	goto s
k:
	if l2 != 4 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	aB = m.G1
	aC = Fn1792(m, l3, G, b+64, b+96, l2, i, aB+85988)
	a = m.M
	if aC < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto s
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	goto n
D:
	aL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aL == 0 {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aM == 0 {
		goto x
	}
	V = 4
	W = e + V
	if W != V {
		d = d + 16
		e = W
		goto C
	}
	goto e
z:
	ag = m.G1
	Fn1707(m, ag+85958, 196, ag+3009)
	a = m.M
	f = 0
	goto q
}
func Fn1828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var D, d, E, F, G, H, I, e, o, J, p, f, q, K, r, s int32
	var L, g, N, O, h, P, Q, i, t, u, R, j, v, k, w, b int32
	var S, T, x, l, y, n, z, A, B, C, U, c int32
	D = m.G0
	d = D - 16
	m.G0 = d
	if l5 == 0 {
		goto f
	}
	E = m.Env.PyDict_Size(m, l0)
	a = m.M
	if l1 == E {
		goto g
	}
	F = m.G1
	G = m.G6
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+48271)
	a = m.M
h:
	c = -1
a:
	m.G0 = d + 16
	return c
c:
	c = 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = m.G29
	if s != L {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < N {
		goto j
	}
	c = 0
	goto a
g:
	I = m.Env.PyDict_Next(m, l0, l2, d+12, d+8)
	a = m.M
	if I == 0 {
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		p = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = J
k:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	f = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		r = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = K
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = r
	c = 1
	goto a
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if T&4 == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 2 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
o:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	b = k
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+g<<2+16)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= v {
		b = j
		goto b
	}
	k = j
	w = v
	goto e
i:
	O = m.G28
	if s != O {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < P {
		goto r
	}
	c = 0
	goto a
q:
	u = m.Env.PyIter_Next(m, l0)
	a = m.M
	if u != 0 {
		b = u
		goto b
	}
	R = Fn1822(m)
	a = m.M
	c = R
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		k = i
		w = t
		goto e
	}
	b = i
	goto b
m:
	U = Fn1830(m, b, l3, l4)
	a = m.M
	if U == 0 {
		goto c
	}
	goto h
n:
	C = -1
	if x < 0 {
		c = C
		goto a
	}
	Fn1829(m, b)
	a = m.M
	c = C
	goto a
}
func Fn1836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, B, C, F, av, aw, f, q, ax, ay, az, r, G int32
	var g, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, d, j, L int32
	var t, N, aH, O, P, h, aI, aJ, Q, R, S, T, e, U, k, u int32
	var v, w, x, aK, c, aL, V, y, W, X, Y, Z, aa, ab, ac, ad int32
	var aM, aN, D, aO, aP, aQ, l, ae, af, ag, aR, aS, aT, i, ah, ai int32
	var aU, aV, aj, ak, al, n, o, am, an, z, A, ao, ap, aq, p int32
	var aW, ar, as int64
	_, _, _, _ = az, aF, aI, aS
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	au = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == E {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 44112
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122704
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+122245, b)
	a = m.M
a:
	aq = m.G1
	Fn1707(m, aq+44076, 372, aq+3009)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
i:
	j = 0
	if d == j {
		n = j
		o = j
		goto c
	}
	L = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[15])))
	if N < 1 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aH != 20 {
		goto j
	}
	O = m.G1
	P = N + -1
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[15]))) = P
	h = *(*int32)(unsafe.Add(a, uint32(O+911060+P<<2)+1668))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(h))) = ar
	aI = m.Env.PyObject_Init(m, h, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
u:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
v:
	k = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16])))
	v = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	w = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	x = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	c = m.Env.X_PyObject_GC_New(m, aK)
	a = m.M
	if c == 0 {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aL = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL + 835
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
w:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = y
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(y)
	as = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	if v == y {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	if w == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w
	if u == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Y {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	if x == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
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
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aN)
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	if aM == D {
		goto x
	}
	aO = m.G1
	aP = m.G17
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+54409)
	a = m.M
	n = D
	o = c
c:
	Fn1684(m, n)
	a = m.M
	Fn1684(m, o)
	a = m.M
	am = m.G1
	Fn1707(m, am+44076, 379, am+3009)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an == 0 {
		p = j
		goto b
	}
	z = an
	A = j
y:
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ao {
		p = A
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ap
	if ap != 0 {
		p = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = A
	goto b
z:
	aG = m.Env.PyObject_GetAttr(m, g, H)
	a = m.M
	d = aG
	goto i
A:
	if f == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[13])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto z
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	d = aC
	goto i
g:
	if l2 != 1 {
		goto t
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	g = r
	goto e
h:
	av = m.G1
	aw = Fn1792(m, l3, l1+l2<<2, b+64, b+76, l2, B, av+44112)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw < 0 {
		goto A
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 44112
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122704
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+122245, b+32)
	a = m.M
	goto a
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto h
f:
	n = d
	o = 0
	goto c
x:
	aR = m.G5
	aS = Fn1725(m, c, aR, b+64)
	a = m.M
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aT)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i != 0 {
		goto D
	}
	n = 0
	o = c
	goto c
d:
	ae = m.G1
	Fn1707(m, ae+33610, 379, ae+3009)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+152))
	Q = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if Q != 0 {
		e = Q
		goto u
	}
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		l = R
		goto d
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	l = T
	goto d
D:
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
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	aj = m.Env.PyUnicode_Join(m, aV, i)
	a = m.M
	if aj == 0 {
		n = i
		o = 0
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	z = g
	A = aj
	goto y
}
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, aH, b, D, E, g, aI, x, y, F, G, H, aJ, aK, I, J int32
	var K, L, N, O, P, Q, R, o, S, T, z, U, p, aL, aM, aN int32
	var V, aO, A, aP, i, W, X, aQ, aR, aS, Y, d, aT, Z, aU, aa int32
	var aV, aW, f, q, ab, aX, aY, j, k, ac, ad, B, C, ae, af, e int32
	var c, r, s, aZ, ag, a0, h, ah, t, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, l, u, aA, aB, aC int32
	var aD, v, a1, a2, a3, aE, aF, aG, n int32
	var a4 int64
	_, _ = aN, a3
	w = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	D = 1
	if D < l2 {
		goto s
	}
	E = D
t:
	g = m.Env.PyTuple_FromArray(m, l1+4, E+-1)
	a = m.M
	if g == 0 {
		n = w
		goto c
	}
	aI = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	if l2 == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
u:
	G = 1
	if l2 < G {
		goto w
	}
	H = G
x:
	aJ = m.G1
	aK = Fn1792(m, l3, l1+l2<<2, b+64, b+60, H, x, aJ+95776)
	a = m.M
	if aK < 0 {
		goto y
	}
	if 0 < l2 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	J = (1 - l2) & 7
	if J == 0 {
		P = l2
		goto z
	}
	K = l2
	L = J
A:
	if I == 0 {
		goto j
	}
	N = K + 1
	O = L + -1
	if O != 0 {
		K = N
		L = O
		goto A
	}
	P = N
z:
	if uint32(l2+6) < 7 {
		goto d
	}
	Q = P + -1
B:
	if I == 0 {
		goto j
	}
	R = Q + 8
	if R != 0 {
		Q = R
		goto B
	}
d:
	V = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[22])))
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[23])))
	aP = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aO, A, aP)
	a = m.M
	if i == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
k:
	aT = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[24])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if aa == 0 {
		goto D
	}
	aV = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = aV
E:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto F
	}
	if 1073741823 < q {
		goto l
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aY = m.G27
	if aX == aY {
		goto G
	}
	e = f
	c = 0
	r = -2147483647
	s = b + 68
e:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aZ = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	ag = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	h = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[26])))
	if h == 0 {
		goto H
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
I:
	t = m.Env.PyObject_Vectorcall(m, e, s, r, h)
	a = m.M
	if c == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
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
	if t == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		l = aq
		goto p
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	l = as
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		n = l
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = l
c:
	m.G0 = b + 80
	return n
s:
	E = l2
	goto t
b:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aG = m.G1
	Fn1707(m, aG+95739, 513, aG+3009)
	a = m.M
	n = w
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 95776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122704
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+122245, b+32)
	a = m.M
	goto b
i:
	if l2 < 1 {
		goto J
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto d
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
w:
	H = l2
	goto x
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+122245, b)
	a = m.M
	goto b
a:
	az = m.G1
	Fn1707(m, az+95739, 514, az+3009)
	a = m.M
	l = 0
	goto p
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto L
	}
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, X, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Y = Fn1710(m, A)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto k
D:
	aW = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	f = aW
	goto E
r:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto a
F:
	if 1073741823 < q {
		goto a
	}
	ax = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto a
	}
	ay = d
	goto r
G:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
M:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
N:
	B = 2
	C = b + 64
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		e = j
		c = k
		r = B
		s = C
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		e = j
		c = k
		r = B
		s = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	c = k
	r = B
	s = C
	goto e
H:
	if c == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw == 0 {
		ay = e
		goto r
	}
	goto a
	goto a
}
func Fn2901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, D, as, l, E, s, F, t, G, u, at, au, v, H, w int32
	var I, n, av, aw, ax, x, ay, az, J, y, z, K, aA, L, N, A int32
	var h, i, aB, aC, aD, aE, O, c, f, P, aF, aG, e, Q, R, S int32
	var aH, aI, aJ, aK, T, U, V, aL, B, W, aM, aN, d, aO, X, aP int32
	var Y, aQ, aR, Z, aa, ab, ac, ad, ae, af, ag, aS, o, C, ah, g int32
	var ai, aj, ak, al, j, p, aT, aU, aV, q, am, an, r, ao, ap, aq int32
	var k int32
	var aW int64
	_, _ = ax, aV
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aW = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 54725
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+122245, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aq = m.G1
	Fn2709(m, aq+54708, 279, aq+4148)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 54725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27185
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+122245, b+32)
	a = m.M
	goto c
u:
	j = h + 2
	goto a
v:
	j = h + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aG, b+56, int32(-2147483646), int32(0))
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if e != 0 {
		goto x
	}
	S = m.G1
	Fn2709(m, S+54708, 280, S+4148)
	a = m.M
	g = 0
g:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if c == 0 {
		k = g
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		k = g
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		k = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto e
n:
	J = (2 - l2) & 3
	if J == 0 {
		A = l2
		goto y
	}
	y = l2
	z = b + 72 + l2<<2
	K = J
z:
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if aA == 0 {
		j = y
		goto a
	}
	L = y + 1
	N = K + -1
	if N != 0 {
		y = L
		z = z + 4
		K = N
		goto z
	}
	A = L
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = A
	i = b + 72 + A<<2
A:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB == 0 {
		j = h
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aC != 0 {
		goto B
	}
	j = h + 1
	goto a
r:
	x = 0
	ay = m.G1
	az = Fn2835(m, l3, E, b+56, x, b+72, l2, l, ay+54725, x)
	a = m.M
	if az < x {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = 0
	at = m.G1
	au = Fn2835(m, l3, E, b+56, u, b+72, l2, l, at+54725, u)
	a = m.M
	if au < u {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto k
B:
	aD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aD == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aE == 0 {
		goto v
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto A
	}
	goto f
x:
	aH = m.G22
	if c == aH {
		goto o
	}
	aI = m.G21
	if c == aI {
		goto o
	}
	aJ = m.G5
	if c != aJ {
		goto G
	}
o:
	aK = m.G22
	U = base.B2i32(c == aK)
H:
	if U == 0 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		d = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
	d = c
i:
	aO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[30])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if Y == 0 {
		goto J
	}
	aQ = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e, X, d)
	a = m.M
	Z = aQ
K:
	if Z < 0 {
		goto L
	}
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
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac <= 1073741823 {
		goto M
	}
	g = e
	goto g
q:
	if 1073741823 < C {
		g = o
		goto g
	}
	ah = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		g = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = o
	goto g
b:
	ag = m.G1
	Fn2709(m, ag+54708, 281, ag+4148)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	o = 0
	C = aS
	goto q
G:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto b
	}
	U = T
	goto H
I:
	aL = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[31])))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		d = B
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[31])))
	d = aN
	goto i
J:
	aR = m.Env.PyObject_SetAttr(m, e, X, d)
	a = m.M
	Z = aR
	goto K
L:
	if d == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
M:
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	o = e
	C = ad
	goto q
}
func Fn2937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, ax, b, C, t, u, D, v, E, w, F, x, ay, az, G, aA int32
	var H, aB, I, h, aC, y, aD, i, J, z, A, K, B, L, aE, N int32
	var aF, O, f, aG, P, Q, aH, aI, aJ, d, aK, R, S, c, aL, T int32
	var aM, aN, U, V, aO, W, aP, X, aQ, aR, Y, aS, Z, aT, aa, aU int32
	var aV, aW, aX, ab, aY, ac, aZ, ad, a0, a1, a2, a3, ae, af, ag, ah int32
	var j, ai, e, k, aj, ak, l, al, am, n, an, ao, ap, o, a4, a5 int32
	var a6, p, aq, ar, q, as, at, r, au, av, aw, g int32
	var a7, a8 int64
	_, _, _ = aG, aJ, a6
	s = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == s {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 27185
	aG = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	P = f + 6388
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	if l2 < 2 {
		goto u
	}
	Q = 3
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, f+122245, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	aw = m.G1
	Fn2709(m, aw+90220, 624, aw+4148)
	a = m.M
	g = 0
c:
	m.G0 = b + 96
	return g
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, o+122245, b+32)
	a = m.M
	goto d
a:
	aK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[34])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if T == 0 {
		goto w
	}
	aM = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, R, S)
	a = m.M
	U = aM
x:
	V = 0
	if V <= U {
		goto y
	}
	j = 625
g:
	ai = m.G1
	Fn2709(m, ai+90220, j, ai+4148)
	a = m.M
	e = V
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if n == 0 {
		g = e
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		g = e
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = e
	goto c
j:
	switch l2 + -2 {
	case 0:
		z = s
		goto p
	case 1:
		goto z
	default:
		goto r
	}
k:
	x = 0
	ay = m.G1
	az = Fn2835(m, l3, l1+l2<<2, b+64, x, b+80, l2, t, ay+92332, x)
	a = m.M
	if az < x {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G != 0 {
		h = G
		goto A
	}
	aA = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < H {
		goto B
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = H + 1
B:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	h = I
A:
	if 1 < uint32(l2) {
		d = h
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aC == 0 {
		ap = l2
		goto n
	}
	y = l2 + 1
	if y == 2 {
		d = h
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+80+y<<2)))
	if aD == 0 {
		ap = y
		goto n
	}
	d = h
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto k
m:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto l
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto m
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if z != 0 {
		d = z
		goto a
	}
	aE = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < N {
		goto H
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = N + 1
H:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	d = O
	goto a
z:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	z = i
	goto p
s:
	P = f + 6849
	goto t
u:
	Q = 2
	goto v
w:
	aN = m.Env.PyObject_SetAttr(m, c, R, S)
	a = m.M
	U = aN
	goto x
y:
	aO = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[35])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if X == 0 {
		goto J
	}
	aQ = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, c, W, d)
	a = m.M
	Y = aQ
K:
	if 0 <= Y {
		goto L
	}
	j = 626
	goto g
J:
	aR = m.Env.PyObject_SetAttr(m, c, W, d)
	a = m.M
	Y = aR
	goto K
L:
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[36])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if aa == 0 {
		goto M
	}
	aU = m.G5
	aV = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, aU)
	a = m.M
	ab = aV
N:
	if 0 <= ab {
		goto O
	}
	j = 627
	goto g
M:
	aW = m.G5
	aX = m.Env.PyObject_SetAttr(m, c, Z, aW)
	a = m.M
	ab = aX
	goto N
O:
	aY = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[37])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ad == 0 {
		goto P
	}
	a0 = m.G5
	a1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, a0)
	a = m.M
	ae = a1
Q:
	if 0 <= ae {
		goto R
	}
	j = 628
	goto g
P:
	a2 = m.G5
	a3 = m.Env.PyObject_SetAttr(m, c, ac, a2)
	a = m.M
	ae = a3
	goto Q
R:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		e = af
		goto o
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	e = ah
	goto o
}
func Fn2938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aD, b, aE, o, O, u, P, v, aF, aG, w, aH, aI, aJ, p int32
	var aK, aL, aM, x, Q, R, aN, y, aO, j, S, q, aP, aQ, aR, T int32
	var aS, aT, aU, U, e, aV, V, aW, W, aX, aY, c, z, X, Y, aZ int32
	var k, a0, a1, A, a2, a3, a4, f, a5, a6, a7, a8, a9, B, Z, aa int32
	var ab, ac, ba, l, ad, ae, af, C, ag, ah, D, ai, aj, ak, al, bb int32
	var g, bc, bd, be, d, am, an, bf, bg, bh, ao, ap, r, aq, ar, as int32
	var at, E, F, G, au, H, I, J, K, L, av, h, i, aw, ax, s int32
	var ay, az, t, aA, aB, aC, n int32
	var bi int64
	_, _ = aM, aR
	N = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aE = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == N {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122704
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, q+122245, b)
	a = m.M
a:
	aC = m.G1
	Fn2709(m, aC+96767, 630, aC+4148)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
c:
	if i == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = h
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		n = h
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		n = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = h
	goto b
g:
	Fn2690(m, J)
	a = m.M
	Fn2690(m, I)
	a = m.M
	Fn2690(m, H)
	a = m.M
	av = m.G1
	Fn2709(m, av+96767, L, av+4148)
	a = m.M
	h = 0
	i = K
	goto c
h:
	au = 0
	H = E
	I = F
	J = au
	K = au
	L = G
	goto g
m:
	at = 0
	E = at
	F = at
	G = 631
	goto h
i:
	aV = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[41])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if W == 0 {
		goto v
	}
	aX = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	c = aX
w:
	z = 631
	if c != 0 {
		goto x
	}
	E = 0
	F = e
	G = z
	goto h
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto z
	}
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, T, aT)
	a = m.M
	if aU == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	U = Fn2728(m, y)
	a = m.M
	if U == 0 {
		goto m
	}
	e = U
	goto i
j:
	R = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[39])))
	y = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aN, y, aO)
	a = m.M
	if j == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		e = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	e = j
	goto i
k:
	if l2 != 1 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
s:
	w = 0
	aH = m.G1
	aI = Fn2835(m, l3, O, b+64, w, b+60, l2, o, aH+97689, w)
	a = m.M
	if aI < w {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+122245, b+32)
	a = m.M
	goto a
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = 0
	aF = m.G1
	aG = Fn2835(m, l3, O, b+64, v, b+60, l2, o, aF+97689, v)
	a = m.M
	if v <= aG {
		goto j
	}
	goto l
v:
	aY = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	c = aY
	goto w
x:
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
	aZ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[42])))
	a0 = m.G5
	if k != a0 {
		goto C
	}
	a1 = m.G5
	if c != a1 {
		goto d
	}
	l = 1
e:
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
	if l == 0 {
		goto D
	}
	af = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[43])))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= ag {
		g = C
		goto p
	}
	aj = af + 919128
	ak = ag
	al = C
E:
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	g = bb
p:
	bc = m.G5
	if g != bc {
		d = g
		goto F
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[44])))
	d = be
F:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
G:
	an = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = 7
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = Fn2926(m, b+64, 3, bh+ao, ap<<25>>31+int32(uint32(ap)>>2)&ao)
	a = m.M
	if r != 0 {
		goto H
	}
	aq = 0
	H = aq
	I = aq
	J = d
	K = g
	L = 632
	goto g
I:
	ba = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(ba != 0)
	goto e
d:
	f = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if f != 0 {
		goto J
	}
	E = c
	F = 0
	G = z
	goto h
C:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G25
	if A == a2 {
		goto d
	}
	a3 = m.G24
	if A != a3 {
		goto K
	}
	if c != k {
		goto d
	}
	l = 1
	goto e
K:
	a4 = m.G26
	if A != a4 {
		goto d
	}
	if c != k {
		goto I
	}
	l = 1
	goto e
J:
	a5 = m.G22
	if f == a5 {
		goto q
	}
	a6 = m.G21
	if f == a6 {
		goto q
	}
	a7 = m.G5
	if f != a7 {
		goto L
	}
q:
	a8 = m.G22
	B = base.B2i32(f == a8)
M:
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
	ab = 0
	if ab <= B {
		l = B
		goto e
	}
	ac = 0
	H = c
	I = ac
	J = ab
	K = ac
	L = z
	goto g
L:
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	B = a9
	goto M
D:
	ah = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[47])))
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		g = D
		goto p
	}
	aj = ah + 918884
	ak = ai
	al = D
	goto E
H:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		h = r
		i = g
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		h = r
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = r
	i = g
	goto c
}
func Fn2960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, D, aB, w, x, E, y, aC, aD, F, aE, G, aF, H, z int32
	var aG, o, aH, aI, aJ, p, I, J, A, K, aK, L, aL, N, q, O int32
	var P, aM, B, aN, i, Q, r, aO, aP, aQ, s, R, S, T, U, aR int32
	var aS, aT, V, c, aU, W, aV, X, aW, aX, d, t, Y, aY, aZ, g int32
	var e, Z, aa, ab, ac, a0, ad, C, a1, ae, f, j, k, af, ag, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ar, h, as, at, au, av, l int32
	var u, aw, ax, v, ay, az, n int32
	var a2 int64
	_, _ = aJ, aQ
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	a2 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 13126
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122704
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, r+122245, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	T = m.G1
	Fn2709(m, T+13113, 848, T+4148)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		n = l
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		n = l
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = l
	goto c
a:
	av = m.G1
	Fn2709(m, av+13113, 853, av+4148)
	a = m.M
	l = 0
	goto m
h:
	aU = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[50])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if X == 0 {
		goto u
	}
	aW = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = aW
v:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto w
	}
	if 1073741823 < t {
		goto n
	}
	Y = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = m.G27
	if aY != aZ {
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
y:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	a0 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[51])))
	if ad == 0 {
		goto A
	}
	f = ad
	j = g
	k = e
	af = b + 64
	ag = 2
B:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
C:
	ai = m.Env.PyObject_Vectorcall(m, j, af, ag, f)
	a = m.M
	if k == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if ai == 0 {
		goto a
	}
	l = ai
	goto m
D:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto E
	}
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	V = Fn2728(m, B)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto h
j:
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aM = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	B = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	aN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aM, B, aN)
	a = m.M
	if i == 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		c = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
	c = i
	goto h
k:
	if l2 != 1 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aK = m.G22
	L = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < L {
		goto G
	}
	aL = m.G22
	*(*int32)(unsafe.Add(a, uint32(aL))) = L + 1
G:
	N = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	q = N
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
l:
	y = 0
	aC = m.G1
	aD = Fn2835(m, l3, l1+l2<<2, b+64, y, b+56, l2, w, aC+13126, y)
	a = m.M
	if aD < y {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F != 0 {
		z = F
		goto H
	}
	aE = m.G22
	G = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < G {
		goto I
	}
	aF = m.G22
	*(*int32)(unsafe.Add(a, uint32(aF))) = G + 1
I:
	H = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	z = H
H:
	if l2 != 0 {
		q = z
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG != 0 {
		q = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 13126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+122245, b+32)
	a = m.M
	goto e
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	goto l
u:
	aX = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = aX
	goto v
r:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto a
d:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto a
	}
	au = h
	goto r
K:
	h = d
	goto d
w:
	if 1073741823 < t {
		goto a
	}
	ar = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar == 0 {
		au = c
		goto r
	}
	goto a
A:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		h = g
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		h = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = g
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	a1 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[51])))
	if ae == C {
		goto K
	}
	f = ae
	j = d
	k = C
	af = b + 68
	ag = -2147483647
	goto B
}
func Fn3469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aw, b, ax, t, u, A, ay, az, g, n, aA, aB, aC, o, B int32
	var c, aD, C, aE, D, aF, p, aG, aH, aI, E, F, aJ, d, q, aK int32
	var aL, aM, aN, G, H, I, J, aO, K, aP, L, aQ, aR, e, N, O int32
	var aS, aT, i, P, v, Q, R, S, aU, aV, T, U, V, w, W, x int32
	var aW, aX, h, X, aY, aZ, r, Y, Z, aa, ab, ac, ad, a0, ae, a1 int32
	var af, a2, a3, a4, a5, ag, ah, ai, s, aj, ak, al, am, an, f, ao int32
	var y, ap, aq, ar, as, j, k, at, au, av, l int32
	var a6 int64
	_, _ = aC, aI
	z = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	ax = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	if l3 == z {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 55197
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, p+122245, b)
	a = m.M
b:
	av = m.G1
	Fn3370(m, av+55182, 209, av+3301)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
i:
	q = 210
	if d == 0 {
		f = q
		goto a
	}
	aK = m.G22
	if d == aK {
		goto j
	}
	aL = m.G21
	if d == aL {
		goto j
	}
	aM = m.G5
	if d != aM {
		goto s
	}
j:
	aN = m.G22
	H = base.B2i32(d == aN)
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if H == 0 {
		goto d
	}
	aO = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[53])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if L == 0 {
		goto u
	}
	aQ = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	e = aQ
v:
	if e == 0 {
		f = q
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
w:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	i = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483647), O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto e
	}
	v = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		R = v
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto e
	}
	R = Q
x:
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if i == 0 {
		f = q
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[55])))
	T = Fn3470(m, i, aV)
	a = m.M
	if 0 <= T {
		goto y
	}
	s = i
z:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		f = q
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	al = 210
	if ak != 0 {
		f = al
		goto a
	}
	am = s
	an = al
A:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	f = an
a:
	ao = m.G1
	Fn3370(m, ao+55182, f, ao+3301)
	a = m.M
	y = 0
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == y {
		l = y
		goto c
	}
	j = y
	k = ap
l:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		l = j
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		l = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto c
B:
	aJ = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = aJ
	goto i
C:
	if g == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	aD = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[53])))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if D == 0 {
		goto B
	}
	aF = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = aF
	goto i
g:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto f
h:
	ay = m.G1
	az = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, t, ay+55197)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto C
	}
	if l2 != 0 {
		c = g
		goto f
	}
	if g != 0 {
		c = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 55197
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122704
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, n+122245, b+32)
	a = m.M
	goto b
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto h
d:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		j = aq
		k = c
		goto l
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	j = as
	k = c
	goto l
s:
	G = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= G {
		H = G
		goto t
	}
	s = d
	goto z
u:
	aR = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	e = aR
	goto v
y:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if T == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto F
	}
	W = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	x = W
F:
	aW = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aX = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[56])))
	if h == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = X + 1
H:
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[57])))
	r = m.Env.PyObject_VectorcallMethod(m, aZ, b+56, int32(-2147483647), h)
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
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if r != 0 {
		goto I
	}
	f = 211
	goto a
G:
	if x <= 1073741823 {
		goto J
	}
	f = 211
	goto a
I:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a0 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[53])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if af == 0 {
		goto K
	}
	a2 = m.G5
	a3 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, a2)
	a = m.M
	ag = a3
L:
	if 0 <= ag {
		goto d
	}
	f = 212
	goto a
K:
	a4 = m.G5
	a5 = m.Env.PyObject_SetAttr(m, c, ae, a4)
	a = m.M
	ag = a5
	goto L
J:
	ah = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ai = 211
	if ah != 0 {
		f = ai
		goto a
	}
	am = c
	an = ai
	goto A
}
func Fn3483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, B, at, n, C, t, D, u, E, au, av, v, F, w, G int32
	var o, aw, ax, ay, az, aA, H, x, y, I, aB, J, K, z, g, h int32
	var aC, aD, aE, aF, L, aG, N, i, c, aH, O, aI, aJ, d, p, aK int32
	var aL, aM, aN, P, Q, R, S, aO, T, aP, U, aQ, aR, e, V, W int32
	var aS, aT, X, Y, A, Z, aa, ab, ac, aU, aV, ad, ae, af, ag, ah int32
	var f, ai, j, aj, ak, al, am, k, q, aW, aX, aY, r, an, ao, s int32
	var ap, aq, ar, l int32
	var aZ int64
	_, _ = ay, aY
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aZ = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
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
	C = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 59058
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+122245, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ar = m.G1
	Fn3370(m, ar+59043, 238, ar+3301)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 27185
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, q+122245, b+32)
	a = m.M
	goto c
t:
	k = g + 2
	goto b
u:
	k = g + 3
	goto b
f:
	aG = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[53])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if O == 0 {
		goto v
	}
	aI = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aI
w:
	p = 239
	if d == 0 {
		f = p
		goto a
	}
	aK = m.G22
	if d == aK {
		goto k
	}
	aL = m.G21
	if d == aL {
		goto k
	}
	aM = m.G5
	if d != aM {
		goto x
	}
k:
	aN = m.G22
	Q = base.B2i32(d == aN)
y:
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
	if Q == 0 {
		goto z
	}
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[53])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if U == 0 {
		goto A
	}
	aQ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aQ
B:
	V = 240
	if e == 0 {
		f = V
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = W + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	X = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto h
	}
	A = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		aa = A
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
D:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if X == 0 {
		f = V
		goto a
	}
	j = X
m:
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
	if i == 0 {
		l = j
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		l = j
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto e
o:
	H = (2 - l2) & 3
	if H == 0 {
		z = l2
		goto E
	}
	x = l2
	y = b + 72 + l2<<2
	I = H
F:
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if aB == 0 {
		k = x
		goto b
	}
	J = x + 1
	K = I + -1
	if K != 0 {
		x = J
		y = y + 4
		I = K
		goto F
	}
	z = J
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = z
	h = b + 72 + z<<2
G:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == 0 {
		k = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 0 {
		goto H
	}
	k = g + 1
	goto b
q:
	az = m.G1
	aA = Fn3462(m, l3, C, b+56, b+72, l2, n, az+59058)
	a = m.M
	if aA < 0 {
		goto c
	}
	goto o
i:
	if l2 != 2 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto f
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	au = m.G1
	av = Fn3462(m, l3, C, b+56, b+72, l2, n, au+59058)
	a = m.M
	if av < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
H:
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE == 0 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aF == 0 {
		goto u
	}
	L = g + 4
	if L != 2 {
		g = L
		h = h + 16
		goto G
	}
	goto f
v:
	aJ = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = aJ
	goto w
a:
	ai = m.G1
	Fn3370(m, ai+59043, f, ai+3301)
	a = m.M
	j = 0
	goto m
M:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		f = p
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		f = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = p
	goto a
x:
	P = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if P < 0 {
		goto M
	}
	Q = P
	goto y
z:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ad = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if ad != 0 {
		j = ad
		goto m
	}
	f = 242
	goto a
A:
	aR = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = aR
	goto B
}
func Fn3588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ar, b, as, v, w, D, at, au, g, p, av, aw, ax, q, E int32
	var c, F, G, ay, az, h, H, I, x, d, r, J, K, y, aA, aB int32
	var L, N, aC, z, aD, l, O, s, aE, aF, aG, P, Q, R, aH, aI int32
	var aJ, S, f, T, t, U, aK, A, aL, V, aM, aN, aO, aP, j, n int32
	var aQ, aR, o, W, X, B, Y, Z, aS, aa, aT, ab, aU, aV, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, e, al, k, am, an, i, ao, ap, aq int32
	var u int32
	var aW int64
	_, _ = ax, aG
	C = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	as = m.G1
	aW = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == C {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 45202
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122704
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, s+122245, b)
	a = m.M
b:
	aq = m.G1
	Fn3370(m, aq+45184, 1362, aq+3301)
	a = m.M
	u = 0
f:
	m.G0 = b + 64
	return u
c:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		u = i
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		u = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = i
	goto f
d:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		i = k
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		i = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = k
	goto c
a:
	al = m.G1
	Fn3370(m, al+45184, e, al+3301)
	a = m.M
	k = K
	goto d
t:
	ak = m.G1
	Fn3370(m, ak+45184, 1363, ak+3301)
	a = m.M
	i = 0
	goto c
u:
	if 1073741823 < t {
		goto j
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aj = m.G1
	Fn3370(m, aj+45184, 1364, aj+3301)
	a = m.M
	k = 0
	goto d
v:
	if 1073741823 < r {
		goto k
	}
	ag = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	ah = m.G1
	Fn3370(m, ah+45184, 1363, ah+3301)
	a = m.M
	i = 0
	goto c
w:
	aS = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[65])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if ab == 0 {
		goto x
	}
	aU = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, d)
	a = m.M
	ac = aU
y:
	if 0 <= ac {
		goto z
	}
	e = 1366
	goto a
l:
	aK = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[64])))
	aL = m.G5
	if A == aL {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(V)+84))
	aN = m.G26
	if V == aN {
		goto m
	}
	if aM&268435456 == 0 {
		goto m
	}
A:
	aO = m.Env.PyNumber_Remainder(m, A, d)
	a = m.M
	j = aO
B:
	n = 1365
	if j == 0 {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	o = Fn3379(m, aR, b+60, -2147483647)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if o == 0 {
		e = n
		goto a
	}
	B = 0
	Fn3418(m, o, B, B, B)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		e = n
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = n
	goto a
g:
	T = Fn3530(m, d, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if T < 0 {
		goto u
	}
	if 1073741823 < t {
		goto o
	}
	U = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if T != 0 {
		goto w
	}
	goto l
C:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto D
	}
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_GivenExceptionMatches(m, R, aI)
	a = m.M
	if aJ == 0 {
		e = y
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	S = Fn3383(m, z)
	a = m.M
	if S == 0 {
		e = y
		goto a
	}
	f = S
	goto g
E:
	if g == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
F:
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto p
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if h == 0 {
		goto t
	}
	x = 0
	d = Fn3380(m, h, x, x)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if d == x {
		goto v
	}
	if 1073741823 < r {
		goto q
	}
	J = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	K = 0
	y = 1364
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[55])))
	L = Fn3529(m, aB, d)
	a = m.M
	if L < K {
		e = y
		goto a
	}
	if L == 0 {
		goto l
	}
	N = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[66])))
	z = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[67])))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aC, z, aD)
	a = m.M
	if l == 0 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		f = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = O + 1
	f = l
	goto g
h:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		c = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	c = q
	goto e
i:
	at = m.G1
	au = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, v, at+45202)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < 0 {
		goto E
	}
	if l2 != 0 {
		c = g
		goto e
	}
	if g != 0 {
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 45202
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+122245, b+32)
	a = m.M
	goto b
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
m:
	aP = m.Env.PyUnicode_Format(m, A, d)
	a = m.M
	j = aP
	goto B
x:
	aV = m.Env.PyObject_SetAttr(m, c, aa, d)
	a = m.M
	ac = aV
	goto y
z:
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		k = ad
		goto d
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	k = af
	goto d
}
func Fn3603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, aw, ax, f, p, ay, az, aA, q, E int32
	var c, F, aB, y, aC, j, G, r, aD, aE, aF, H, I, J, aG, aH int32
	var aI, K, e, L, N, aJ, aK, k, O, P, aL, aM, z, A, Q, R int32
	var S, T, l, U, h, V, aN, aO, g, W, X, Y, Z, aa, ab, B int32
	var d, s, ac, aP, aQ, ad, t, ae, aR, aS, aT, aU, u, af, ag, ah int32
	var ai, aj, ak, al, am, n, an, ao, ap, aq, i, v, ar, as, at, o int32
	var aV int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == C {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 112895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122704
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+122245, b)
	a = m.M
b:
	at = m.G1
	Fn3370(m, at+112877, 1421, at+3301)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = i
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = i
	goto c
a:
	aq = m.G1
	Fn3370(m, aq+112877, 1422, aq+3301)
	a = m.M
	i = 0
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), int32(0))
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
	if k != 0 {
		goto v
	}
	n = e
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	ap = n
w:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn3383(m, y)
	a = m.M
	if K == 0 {
		goto a
	}
	e = K
	goto f
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[66])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[68])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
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
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto g
j:
	aw = m.G1
	ax = Fn3462(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+112895)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < 0 {
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 112895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+122245, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G27
	if aL == aM {
		goto C
	}
	l = e
	U = b + 68
	h = 0
	V = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	g = Fn3379(m, l, U, V)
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
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if g == 0 {
		goto a
	}
	B = 0
	d = Fn3380(m, g, B, B)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == B {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G28
	if aP != aQ {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= t {
		goto p
	}
	if t <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = d
d:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto e
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
	goto e
C:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	l = z
	U = b + 64
	h = A
	V = 3
	goto D
E:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	ap = g
	goto w
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto J
	}
	n = d
	goto l
p:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto d
	}
	n = d
	goto l
J:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
}
func Fn3613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, au, b, av, w, x, D, aw, ax, f, p, ay, az, aA, q, E int32
	var c, F, aB, y, aC, j, G, r, aD, aE, aF, H, I, J, aG, aH int32
	var aI, K, e, L, N, aJ, aK, k, O, P, aL, aM, z, A, Q, R int32
	var S, T, l, U, h, V, aN, aO, g, W, X, Y, Z, aa, ab, B int32
	var d, s, ac, aP, aQ, ad, t, ae, aR, aS, aT, aU, u, af, ag, ah int32
	var ai, aj, ak, al, am, n, an, ao, ap, aq, i, v, ar, as, at, o int32
	var aV int64
	_, _ = aA, aF
	C = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	av = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == C {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 13205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122704
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+122245, b)
	a = m.M
b:
	at = m.G1
	Fn3370(m, at+13187, 1451, at+3301)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		o = i
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		o = i
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		o = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = i
	goto c
a:
	aq = m.G1
	Fn3370(m, aq+13187, 1452, aq+3301)
	a = m.M
	i = 0
	goto e
f:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
u:
	N = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aK, b+64, int32(-2147483646), int32(0))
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
	if k != 0 {
		goto v
	}
	n = e
l:
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto a
	}
	ap = n
w:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
x:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto y
	}
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_GivenExceptionMatches(m, J, aH)
	a = m.M
	if aI == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	K = Fn3383(m, y)
	a = m.M
	if K == 0 {
		goto a
	}
	e = K
	goto f
z:
	if f == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[66])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[68])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aB, y, aC)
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
		goto t
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = q
	goto g
j:
	aw = m.G1
	ax = Fn3462(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+13205)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax < 0 {
		goto z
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 13205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, p+122245, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = m.G27
	if aL == aM {
		goto C
	}
	l = e
	U = b + 68
	h = 0
	V = -2147483646
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	g = Fn3379(m, l, U, V)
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
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if g == 0 {
		goto a
	}
	B = 0
	d = Fn3380(m, g, B, B)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == B {
		goto E
	}
	if 1073741823 < s {
		goto o
	}
	ac = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G28
	if aP != aQ {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad <= t {
		goto p
	}
	if t <= ad>>1 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aR+t<<2))) = d
d:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		i = aj
		goto e
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	i = al
	goto e
C:
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto r
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	l = z
	U = b + 64
	h = A
	V = 3
	goto D
E:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto a
	}
	ap = g
	goto w
F:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	if u != 0 {
		goto J
	}
	n = d
	goto l
p:
	aS = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aS {
		goto d
	}
	n = d
	goto l
J:
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
}
func Fn3628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, al, b, am, s, t, w, an, ao, f, k, ap, aq, ar, l, x int32
	var c, y, z, as, at, g, A, B, u, j, n, C, D, au, av, h int32
	var E, F, o, aw, ax, ay, G, H, I, az, aA, d, J, K, aB, aC int32
	var L, p, N, aD, aE, aF, O, q, P, Q, R, S, aG, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, i, af, ag, ah, ai, e, aj int32
	var ak, r int32
	var aH int64
	_, _ = ar, ay
	v = 0
	al = m.G0
	b = al - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	am = m.G1
	aH = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	if l3 == v {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54483
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+122245, b)
	a = m.M
a:
	ac = m.G1
	Fn3370(m, ac+54465, 1552, ac+3301)
	a = m.M
	r = 0
e:
	m.G0 = b + 64
	return r
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		r = e
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = e
	goto e
f:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if h == 0 {
		e = i
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		e = i
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		e = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = i
	goto b
j:
	i = 0
	goto f
k:
	ae = m.G1
	Fn3370(m, ae+54465, ad, ae+3301)
	a = m.M
	goto j
c:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		i = Z
		goto f
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	i = ab
	goto f
w:
	W = m.G1
	Fn3370(m, W+54465, 1553, W+3301)
	a = m.M
	e = 0
	goto b
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto n
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	V = m.G1
	Fn3370(m, V+54465, 1555, V+3301)
	a = m.M
	goto j
o:
	aG = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aG {
		goto c
	}
	goto m
x:
	if 1073741823 < n {
		goto p
	}
	R = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	S = m.G1
	Fn3370(m, S+54465, 1553, S+3301)
	a = m.M
	e = 0
	goto b
y:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aA, b+56, int32(-2147483646), int32(0))
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto q
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d != 0 {
		goto A
	}
	ad = 1555
	goto k
B:
	if f == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
C:
	z = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	at = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, at, b+56, int32(-2147483646), int32(0))
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto w
	}
	u = 0
	j = Fn3380(m, g, u, u)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == u {
		goto x
	}
	if 1073741823 < n {
		goto s
	}
	C = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	h = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto t
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h != 0 {
		goto y
	}
	ad = 1554
	goto k
g:
	if l2 != 1 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	c = l
	goto d
h:
	an = m.G1
	ao = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, s, an+54483)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao < 0 {
		goto B
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 54483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, k+122245, b+32)
	a = m.M
	goto a
u:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
A:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = m.G28
	if aB != aC {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L <= p {
		goto o
	}
	if p <= L>>1 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aD+p<<2))) = d
	goto c
F:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	O = 0
	q = m.Env.PyObject_VectorcallMethod(m, aF, b+56, int32(-2147483646), O)
	a = m.M
	if q == O {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
}
func Fn3635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aF, b, aG, D, E, L, aH, aI, f, w, aJ, aK, aL, x, N int32
	var c, aM, O, aN, P, aO, y, aP, aQ, aR, Q, R, aS, g, h, S int32
	var T, aT, U, aU, V, aV, aW, i, W, q, X, Y, aX, Z, aY, aa int32
	var aZ, a0, j, F, ab, ac, l, G, d, a1, a2, ad, a3, ae, a4, a5 int32
	var e, af, ag, ah, a6, a7, a8, a9, ba, ai, bb, bc, bd, aj, ak, al int32
	var am, an, ao, ap, aq, H, I, ar, z, r, A, B, as, at, n, o int32
	var p, au, av, s, k, aw, ax, C, ay, az, aA, J, aB, t, u, aC int32
	var aD, aE, v int32
	var be int64
	_, _, _ = aL, aR, ba
	K = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	aG = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	if l3 == K {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 111901
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 122704
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, y+122245, b+16)
	a = m.M
a:
	aE = m.G1
	Fn3370(m, aE+111883, 1585, aE+3301)
	a = m.M
	v = 0
b:
	m.G0 = b + 96
	return v
j:
	if g == 0 {
		goto c
	}
	h = Fn3380(m, g, -3, 1)
	a = m.M
	if h != 0 {
		goto v
	}
	H = g
	I = 0
k:
	ar = 0
	z = ar
	r = H
	A = I
	B = ar
l:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if A == 0 {
		s = z
		k = B
		goto d
	}
	n = z
	o = A
	p = B
e:
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		s = n
		k = p
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		s = n
		k = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = n
	k = p
d:
	if k == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	if s == 0 {
		goto c
	}
	C = s
w:
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
c:
	aA = m.G1
	Fn3370(m, aA+111883, 1586, aA+3301)
	a = m.M
	J = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aB == J {
		v = J
		goto b
	}
	t = aB
	u = J
n:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		v = u
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		v = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	v = u
	goto b
x:
	aS = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	g = aS
	goto j
y:
	if f == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	aM = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[75])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if P == 0 {
		goto x
	}
	aO = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	g = aO
	goto j
h:
	if l2 != 1 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	c = x
	goto g
i:
	aH = m.G1
	aI = Fn3462(m, l3, l1+l2<<2, b+80, b+92, l2, D, aH+111901)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aI < 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 111901
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 122704
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, w+122245, b+48)
	a = m.M
	goto a
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	goto i
v:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto o
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aT = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[75])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if V == 0 {
		goto B
	}
	aV = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	i = aV
C:
	if i != 0 {
		goto D
	}
	W = 0
	n = W
	o = h
	p = W
	goto e
B:
	aW = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	i = aW
	goto C
D:
	q = Fn3380(m, i, -2, 1)
	a = m.M
	if q == 0 {
		H = i
		I = h
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aX = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[75])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if aa == 0 {
		goto E
	}
	aZ = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	j = aZ
F:
	if j != 0 {
		goto G
	}
	n = 0
	o = h
	p = q
	goto e
E:
	a0 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	j = a0
	goto F
G:
	F = Fn3380(m, j, -1, 1)
	a = m.M
	if F == 0 {
		z = 0
		r = j
		A = h
		B = q
		goto l
	}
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
	l = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if l == 0 {
		n = F
		o = h
		p = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = h
	G = 0
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == G {
		H = l
		I = G
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	a2 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[75])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ae == 0 {
		goto H
	}
	a4 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	e = a4
I:
	if e == 0 {
		C = d
		goto w
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if ag == 0 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if ah != 0 {
		goto K
	}
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a6
	a7 = m.G1
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, a7+8766, b)
	a = m.M
	aq = G
L:
	z = d
	r = e
	A = aq
	B = 0
	goto l
H:
	a5 = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	e = a5
	goto I
K:
	ai = 0
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[76])))
	bd = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, e, bc, d)
	a = m.M
	if bd < ai {
		aq = ai
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		t = c
		u = an
		goto n
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	t = c
	u = ap
	goto n
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aC, b, aD, E, F, K, aE, aF, f, r, aG, aH, aI, s, L int32
	var j, aJ, N, aK, O, aL, t, aM, aN, aO, P, Q, aP, c, u, G int32
	var R, v, S, aQ, T, U, h, aR, aS, V, W, X, Y, g, Z, aT int32
	var k, aU, aV, aW, aX, aY, d, aa, ab, ac, ad, aZ, a0, H, a1, a2 int32
	var a3, l, w, ae, af, ag, a4, a5, I, i, ah, ai, a6, a7, n, x int32
	var y, aj, ak, al, a8, a9, ba, e, am, an, bb, bc, bd, ao, ap, aq int32
	var ar, as, z, A, B, C, at, au, av, o, p, aw, ax, D, ay, az int32
	var aA, q int32
	var be, aB int64
	_, _, _, _ = aI, aO, aR, a5
	J = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	aD = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	if l3 == J {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto a
	}
	if E == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+122245, b)
	a = m.M
a:
	aA = m.G1
	Fn3766(m, aA+96686, 230, aA+3044)
	a = m.M
	q = 0
b:
	m.G0 = b + 80
	return q
j:
	u = 231
	if c != 0 {
		goto t
	}
	G = 0
	z = G
	A = G
	B = G
	C = u
d:
	Fn3749(m, A)
	a = m.M
	Fn3749(m, B)
	a = m.M
	at = m.G1
	Fn3766(m, at+96686, C, at+3044)
	a = m.M
	o = z
	p = 0
u:
	if o == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		q = p
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ay {
		q = p
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = az
	if az != 0 {
		q = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = p
	goto b
v:
	aP = m.Env.PyObject_GetAttr(m, j, N)
	a = m.M
	c = aP
	goto j
w:
	if f == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
f:
	aJ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[78])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if O == 0 {
		goto v
	}
	aL = m.T0[O].(func(*base.Module, int32, int32) int32)(m, j, N)
	a = m.M
	c = aL
	goto j
h:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	j = s
	goto f
i:
	aE = m.G1
	aF = Fn3849(m, l3, l1+l2<<2, b+64, b+60, l2, E, aE+97689)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF < 0 {
		goto w
	}
	if l2 != 0 {
		j = f
		goto f
	}
	if f != 0 {
		j = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+122245, b+32)
	a = m.M
	goto a
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto i
z:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	o = n
	p = ap
	goto u
t:
	R = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[79])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[80])))
	if S < 1 {
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aQ != 20 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[80]))) = U
	h = *(*int32)(unsafe.Add(a, uint32(T+929636+U<<2)+1336))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(h))) = aB
	aR = m.Env.PyObject_Init(m, h, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	g = h
A:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
B:
	aT = m.G2
	k = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	d = Fn3877(m, aU, aT+2007, aV, g, aW, aX, aY)
	a = m.M
	if d == 0 {
		l = g
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(a0)
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	if aZ == H {
		goto C
	}
	a1 = m.G1
	a2 = m.G17
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.Env.PyErr_SetString(m, a3, a1+54409)
	a = m.M
	z = 0
	A = H
	B = d
	C = u
	goto d
o:
	z = aq
	A = 0
	B = ar
	C = as
	goto d
D:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a8 = m.G5
	if n != a8 {
		e = n
		goto E
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[86])))
	e = ba
E:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
F:
	an = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = Fn3878(m, b+64, 3, bd+15, ao<<25>>31+int32(uint32(ao)>>2)&7)
	a = m.M
	if ap != 0 {
		goto z
	}
	aq = n
	ar = e
	as = 232
	goto o
c:
	aj = 0
	z = aj
	A = x
	B = aj
	C = y
	goto d
C:
	a4 = m.G5
	a5 = Fn3782(m, d, a4, b+64)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(I)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if i == I {
		aq = I
		ar = d
		as = u
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[89])))
	n = m.Env.PyUnicode_Join(m, a7, i)
	a = m.M
	if n != 0 {
		goto D
	}
	x = i
	y = u
	goto c
g:
	w = 231
	ae = m.G1
	Fn3766(m, ae+35227, w, ae+3044)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		x = c
		y = w
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		x = c
		y = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	x = c
	y = w
	goto c
l:
	aS = *(*int32)(unsafe.Add(a, uint32(v)+152))
	V = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if V != 0 {
		g = V
		goto A
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		l = W
		goto g
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	l = Y
	goto g
}
func Fn5183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, o, H, w, I, x, J, az, aA, y, K, z, L int32
	var p, aB, aC, aD, aE, aF, N, A, B, O, aG, P, Q, C, f, g int32
	var aH, aI, aJ, aK, R, c, S, aL, T, aM, D, aN, j, U, V, aO int32
	var aP, aQ, W, d, X, aR, E, aS, k, Y, Z, aT, aU, aV, aa, h int32
	var aW, aX, ab, ac, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, F int32
	var an, q, r, ao, ap, e, s, aq, ar, l, t, aY, aZ, a0, u, as int32
	var at, v, au, av, aw, n int32
	var a1 int64
	_, _ = aD, a0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 112840
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+122245, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aw = m.G1
	Fn4944(m, aw+112789, 458, aw+3579)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 112840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+122245, b+32)
	a = m.M
	goto b
w:
	l = f + 2
	goto a
x:
	l = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, D, aN)
	a = m.M
	if j == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	d = j
l:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[92])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[93])))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, E, aS)
	a = m.M
	if k == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		h = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	h = k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483644), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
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
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if ab != 0 {
		q = ab
		r = c
		goto B
	}
f:
	am = m.G1
	Fn4944(m, am+112789, 458, am+3579)
	a = m.M
	F = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == F {
		e = F
		goto h
	}
	q = F
	r = an
B:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		e = q
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		e = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = e
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		n = e
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = e
	goto d
q:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
D:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == 0 {
		l = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto D
	}
	C = P
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 56 + C<<2
E:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		l = f
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aI != 0 {
		goto F
	}
	l = f + 1
	goto a
t:
	aE = m.G1
	aF = Fn5146(m, l3, H, b+64, b+56, l2, o, aE+112840)
	a = m.M
	if aF < 0 {
		goto b
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	az = m.G1
	aA = Fn5146(m, l3, H, b+64, b+56, l2, o, az+112840)
	a = m.M
	if aA < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aJ == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aK == 0 {
		goto x
	}
	R = f + 4
	if R != 2 {
		f = R
		g = g + 16
		goto E
	}
	goto e
i:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if i == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
s:
	i = 0
	goto i
z:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, V, aP)
	a = m.M
	if aQ == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn4947(m, D)
	a = m.M
	if W == 0 {
		goto s
	}
	d = W
	goto l
A:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto L
	}
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		i = d
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aa = Fn4947(m, E)
	a = m.M
	if aa == 0 {
		i = d
		goto i
	}
	h = aa
	goto m
}
func Fn5184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, o, H, w, I, x, J, az, aA, y, K, z, L int32
	var p, aB, aC, aD, aE, aF, N, A, B, O, aG, P, Q, C, f, g int32
	var aH, aI, aJ, aK, R, c, S, aL, T, aM, D, aN, j, U, V, aO int32
	var aP, aQ, W, d, X, aR, E, aS, k, Y, Z, aT, aU, aV, aa, h int32
	var aW, aX, ab, ac, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, F int32
	var an, q, r, ao, ap, e, s, aq, ar, l, t, aY, aZ, a0, u, as int32
	var at, v, au, av, aw, n int32
	var a1 int64
	_, _ = aD, a0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 111842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+122245, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aw = m.G1
	Fn4944(m, aw+111791, 459, aw+3579)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 111842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+122245, b+32)
	a = m.M
	goto b
w:
	l = f + 2
	goto a
x:
	l = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, D, aN)
	a = m.M
	if j == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	d = j
l:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[92])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[93])))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, E, aS)
	a = m.M
	if k == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		h = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	h = k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483644), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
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
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if ab != 0 {
		q = ab
		r = c
		goto B
	}
f:
	am = m.G1
	Fn4944(m, am+111791, 459, am+3579)
	a = m.M
	F = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == F {
		e = F
		goto h
	}
	q = F
	r = an
B:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		e = q
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		e = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = e
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		n = e
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = e
	goto d
q:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
D:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == 0 {
		l = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto D
	}
	C = P
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 56 + C<<2
E:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		l = f
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aI != 0 {
		goto F
	}
	l = f + 1
	goto a
t:
	aE = m.G1
	aF = Fn5146(m, l3, H, b+64, b+56, l2, o, aE+111842)
	a = m.M
	if aF < 0 {
		goto b
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	az = m.G1
	aA = Fn5146(m, l3, H, b+64, b+56, l2, o, az+111842)
	a = m.M
	if aA < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aJ == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aK == 0 {
		goto x
	}
	R = f + 4
	if R != 2 {
		f = R
		g = g + 16
		goto E
	}
	goto e
i:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if i == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
s:
	i = 0
	goto i
z:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, V, aP)
	a = m.M
	if aQ == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn4947(m, D)
	a = m.M
	if W == 0 {
		goto s
	}
	d = W
	goto l
A:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto L
	}
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		i = d
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aa = Fn4947(m, E)
	a = m.M
	if aa == 0 {
		i = d
		goto i
	}
	h = aa
	goto m
}
func Fn5186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, o, H, w, I, x, J, az, aA, y, K, z, L int32
	var p, aB, aC, aD, aE, aF, N, A, B, O, aG, P, Q, C, f, g int32
	var aH, aI, aJ, aK, R, c, S, aL, T, aM, D, aN, j, U, V, aO int32
	var aP, aQ, W, d, X, aR, E, aS, k, Y, Z, aT, aU, aV, aa, h int32
	var aW, aX, ab, ac, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, F int32
	var an, q, r, ao, ap, e, s, aq, ar, l, t, aY, aZ, a0, u, as int32
	var at, v, au, av, aw, n int32
	var a1 int64
	_, _ = aD, a0
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a1 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 110137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+122245, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aw = m.G1
	Fn4944(m, aw+110086, 461, aw+3579)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 110137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, t+122245, b+32)
	a = m.M
	goto b
w:
	l = f + 2
	goto a
x:
	l = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	T = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[92])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[93])))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, D, aN)
	a = m.M
	if j == 0 {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		d = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	d = j
l:
	X = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[92])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[93])))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aR, E, aS)
	a = m.M
	if k == 0 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		h = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
	h = k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483644), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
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
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if ab != 0 {
		q = ab
		r = c
		goto B
	}
f:
	am = m.G1
	Fn4944(m, am+110086, 461, am+3579)
	a = m.M
	F = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if an == F {
		e = F
		goto h
	}
	q = F
	r = an
B:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		e = q
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		e = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = q
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = e
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		n = e
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = e
	goto d
q:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
D:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == 0 {
		l = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto D
	}
	C = P
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 56 + C<<2
E:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		l = f
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aI != 0 {
		goto F
	}
	l = f + 1
	goto a
t:
	aE = m.G1
	aF = Fn5146(m, l3, H, b+64, b+56, l2, o, aE+110137)
	a = m.M
	if aF < 0 {
		goto b
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	az = m.G1
	aA = Fn5146(m, l3, H, b+64, b+56, l2, o, az+110137)
	a = m.M
	if aA < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aJ == 0 {
		goto w
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aK == 0 {
		goto x
	}
	R = f + 4
	if R != 2 {
		f = R
		g = g + 16
		goto E
	}
	goto e
i:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if i == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
s:
	i = 0
	goto i
z:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto K
	}
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_GivenExceptionMatches(m, V, aP)
	a = m.M
	if aQ == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn4947(m, D)
	a = m.M
	if W == 0 {
		goto s
	}
	d = W
	goto l
A:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto L
	}
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, Z, aU)
	a = m.M
	if aV == 0 {
		i = d
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aa = Fn4947(m, E)
	a = m.M
	if aa == 0 {
		i = d
		goto i
	}
	h = aa
	goto m
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, aK, C, aL, h, S, T, aM, aN int32
	var aO, U, c, aP, V, aQ, W, aR, aS, d, p, X, aT, aU, D, E int32
	var Y, Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j int32
	var q, al, am, r, an, ao, k, s, aV, aW, aX, t, ap, aq, u, ar int32
	var as, at, l int32
	var aY int64
	_, _ = aA, aX
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aY = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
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
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 107877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn4944(m, at+107841, 2658, at+3579)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 107877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+122245, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto b
u:
	k = e + 3
	goto b
f:
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[97])))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aK, C, aL)
	a = m.M
	if h == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	c = h
l:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[98])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto w
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aR
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto m
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G27
	if aT == aU {
		goto z
	}
	i = d
	g = 0
	ac = b + 68
	ad = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ae = Fn4931(m, i, ac, ad)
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
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
o:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	N = L
D:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		k = z
		goto b
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto D
	}
	B = O
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = B
	f = b + 56 + B<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		k = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	k = e + 1
	goto b
q:
	aB = m.G1
	aC = Fn5146(m, l3, G, b+64, b+56, l2, n, aB+107877)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aw = m.G1
	ax = Fn5146(m, l3, G, b+64, b+56, l2, n, aw+107877)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto u
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn4944(m, ak+107841, 2658, ak+3579)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, T, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4947(m, C)
	a = m.M
	if U == 0 {
		goto a
	}
	c = U
	goto l
w:
	aS = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aS
	goto x
y:
	if 1073741823 < p {
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
M:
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
	i = D
	g = E
	ac = b + 64
	ad = 3
	goto A
}
func Fn5375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, aK, C, aL, h, S, T, aM, aN int32
	var aO, U, c, aP, V, aQ, W, aR, aS, d, p, X, aT, aU, D, E int32
	var Y, Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j int32
	var q, al, am, r, an, ao, k, s, aV, aW, aX, t, ap, aq, u, ar int32
	var as, at, l int32
	var aY int64
	_, _ = aA, aX
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aY = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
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
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 114741
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn4944(m, at+114705, 2659, at+3579)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 114741
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+122245, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto b
u:
	k = e + 3
	goto b
f:
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[97])))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aK, C, aL)
	a = m.M
	if h == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	c = h
l:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[99])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto w
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aR
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto m
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G27
	if aT == aU {
		goto z
	}
	i = d
	g = 0
	ac = b + 68
	ad = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ae = Fn4931(m, i, ac, ad)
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
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
o:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	N = L
D:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		k = z
		goto b
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto D
	}
	B = O
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = B
	f = b + 56 + B<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		k = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	k = e + 1
	goto b
q:
	aB = m.G1
	aC = Fn5146(m, l3, G, b+64, b+56, l2, n, aB+114741)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aw = m.G1
	ax = Fn5146(m, l3, G, b+64, b+56, l2, n, aw+114741)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto u
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn4944(m, ak+114705, 2659, ak+3579)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, T, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4947(m, C)
	a = m.M
	if U == 0 {
		goto a
	}
	c = U
	goto l
w:
	aS = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aS
	goto x
y:
	if 1073741823 < p {
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
M:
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
	i = D
	g = E
	ac = b + 64
	ad = 3
	goto A
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, aK, C, aL, h, S, T, aM, aN int32
	var aO, U, c, aP, V, aQ, W, aR, aS, d, p, X, aT, aU, D, E int32
	var Y, Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j int32
	var q, al, am, r, an, ao, k, s, aV, aW, aX, t, ap, aq, u, ar int32
	var as, at, l int32
	var aY int64
	_, _ = aA, aX
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aY = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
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
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 113317
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn4944(m, at+113281, 2661, at+3579)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 113317
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+122245, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto b
u:
	k = e + 3
	goto b
f:
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[97])))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aK, C, aL)
	a = m.M
	if h == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	c = h
l:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[100])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto w
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aR
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto m
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G27
	if aT == aU {
		goto z
	}
	i = d
	g = 0
	ac = b + 68
	ad = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ae = Fn4931(m, i, ac, ad)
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
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
o:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	N = L
D:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		k = z
		goto b
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto D
	}
	B = O
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = B
	f = b + 56 + B<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		k = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	k = e + 1
	goto b
q:
	aB = m.G1
	aC = Fn5146(m, l3, G, b+64, b+56, l2, n, aB+113317)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aw = m.G1
	ax = Fn5146(m, l3, G, b+64, b+56, l2, n, aw+113317)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto u
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn4944(m, ak+113281, 2661, ak+3579)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, T, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4947(m, C)
	a = m.M
	if U == 0 {
		goto a
	}
	c = U
	goto l
w:
	aS = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aS
	goto x
y:
	if 1073741823 < p {
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
M:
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
	i = D
	g = E
	ac = b + 64
	ad = 3
	goto A
}
func Fn5378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, aK, C, aL, h, S, T, aM, aN int32
	var aO, U, c, aP, V, aQ, W, aR, aS, d, p, X, aT, aU, D, E int32
	var Y, Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j int32
	var q, al, am, r, an, ao, k, s, aV, aW, aX, t, ap, aq, u, ar int32
	var as, at, l int32
	var aY int64
	_, _ = aA, aX
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aY = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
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
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 112330
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn4944(m, at+112294, 2662, at+3579)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 112330
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+122245, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto b
u:
	k = e + 3
	goto b
f:
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[97])))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aK, C, aL)
	a = m.M
	if h == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	c = h
l:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[101])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto w
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aR
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto m
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G27
	if aT == aU {
		goto z
	}
	i = d
	g = 0
	ac = b + 68
	ad = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ae = Fn4931(m, i, ac, ad)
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
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
o:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	N = L
D:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		k = z
		goto b
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto D
	}
	B = O
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = B
	f = b + 56 + B<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		k = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	k = e + 1
	goto b
q:
	aB = m.G1
	aC = Fn5146(m, l3, G, b+64, b+56, l2, n, aB+112330)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aw = m.G1
	ax = Fn5146(m, l3, G, b+64, b+56, l2, n, aw+112330)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto u
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn4944(m, ak+112294, 2662, ak+3579)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, T, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4947(m, C)
	a = m.M
	if U == 0 {
		goto a
	}
	c = U
	goto l
w:
	aS = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aS
	goto x
y:
	if 1073741823 < p {
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
M:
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
	i = D
	g = E
	ac = b + 64
	ad = 3
	goto A
}
func Fn5379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, aK, C, aL, h, S, T, aM, aN int32
	var aO, U, c, aP, V, aQ, W, aR, aS, d, p, X, aT, aU, D, E int32
	var Y, Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j int32
	var q, al, am, r, an, ao, k, s, aV, aW, aX, t, ap, aq, u, ar int32
	var as, at, l int32
	var aY int64
	_, _ = aA, aX
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aY = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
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
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 111406
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn4944(m, at+111370, 2663, at+3579)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 111406
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+122245, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto b
u:
	k = e + 3
	goto b
f:
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[97])))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aK, C, aL)
	a = m.M
	if h == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	c = h
l:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[102])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto w
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aR
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto m
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G27
	if aT == aU {
		goto z
	}
	i = d
	g = 0
	ac = b + 68
	ad = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ae = Fn4931(m, i, ac, ad)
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
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
o:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	N = L
D:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		k = z
		goto b
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto D
	}
	B = O
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = B
	f = b + 56 + B<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		k = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	k = e + 1
	goto b
q:
	aB = m.G1
	aC = Fn5146(m, l3, G, b+64, b+56, l2, n, aB+111406)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aw = m.G1
	ax = Fn5146(m, l3, G, b+64, b+56, l2, n, aw+111406)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto u
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn4944(m, ak+111370, 2663, ak+3579)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, T, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4947(m, C)
	a = m.M
	if U == 0 {
		goto a
	}
	c = U
	goto l
w:
	aS = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aS
	goto x
y:
	if 1073741823 < p {
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
M:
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
	i = D
	g = E
	ac = b + 64
	ad = 3
	goto A
}
func Fn5381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, aK, C, aL, h, S, T, aM, aN int32
	var aO, U, c, aP, V, aQ, W, aR, aS, d, p, X, aT, aU, D, E int32
	var Y, Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j int32
	var q, al, am, r, an, ao, k, s, aV, aW, aX, t, ap, aq, u, ar int32
	var as, at, l int32
	var aY int64
	_, _ = aA, aX
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aY = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aY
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
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto k
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 109774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn4944(m, at+109738, 2665, at+3579)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 109774
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, s+122245, b+32)
	a = m.M
	goto c
t:
	k = e + 2
	goto b
u:
	k = e + 3
	goto b
f:
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[97])))
	aL = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aK, C, aL)
	a = m.M
	if h == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	c = h
l:
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[103])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if W == 0 {
		goto w
	}
	aR = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aR
x:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto y
	}
	if 1073741823 < p {
		goto m
	}
	X = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G27
	if aT == aU {
		goto z
	}
	i = d
	g = 0
	ac = b + 68
	ad = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ae = Fn4931(m, i, ac, ad)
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
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = j
	goto e
o:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	N = L
D:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if aD == 0 {
		k = z
		goto b
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto D
	}
	B = O
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = B
	f = b + 56 + B<<2
E:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		k = e
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto F
	}
	k = e + 1
	goto b
q:
	aB = m.G1
	aC = Fn5146(m, l3, G, b+64, b+56, l2, n, aB+109774)
	a = m.M
	if aC < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aw = m.G1
	ax = Fn5146(m, l3, G, b+64, b+56, l2, n, aw+109774)
	a = m.M
	if ax < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
F:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto u
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto E
	}
	goto f
a:
	ak = m.G1
	Fn4944(m, ak+109738, 2665, ak+3579)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, T, aN)
	a = m.M
	if aO == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4947(m, C)
	a = m.M
	if U == 0 {
		goto a
	}
	c = U
	goto l
w:
	aS = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aS
	goto x
y:
	if 1073741823 < p {
		goto a
	}
	aj = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
z:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
L:
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
M:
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
	i = D
	g = E
	ac = b + 64
	ad = 3
	goto A
}
func Fn6667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, at, b, au, w, x, D, y, av, aw, i, q, ax, ay, az, r int32
	var E, g, F, G, aA, aB, c, H, I, aC, aD, aE, aF, s, aG, aH int32
	var aI, J, K, L, N, j, O, P, aJ, z, aK, l, Q, R, aL, aM int32
	var aN, S, d, aO, T, aP, U, aQ, aR, h, t, V, aS, aT, A, B int32
	var W, X, Y, Z, n, aa, k, ab, e, ac, ad, ae, af, aU, aV, aW int32
	var aX, ag, ah, ai, aj, aY, aZ, o, ak, u, al, am, an, ao, ap, f int32
	var v, aq, ar, as, p int32
	var a0 int64
	_, _ = az, aI
	C = 0
	at = m.G0
	b = at - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	au = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == C {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 42341
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 122704
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+122245, b)
	a = m.M
c:
	as = m.G1
	Fn6592(m, as+42315, 120, as+1845)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = f
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		p = f
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
a:
	ap = m.G1
	Fn6592(m, ap+42315, 125, ap+1845)
	a = m.M
	f = 0
	goto b
i:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto a
w:
	if 1073741823 < t {
		goto a
	}
	an = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto a
	}
	ao = d
	goto i
j:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am == 0 {
		ao = u
		goto i
	}
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		goto x
	}
	if 1073741823 < j {
		goto l
	}
	O = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[107])))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, z, aK)
	a = m.M
	if l == 0 {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		d = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
	d = l
m:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[108])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if U == 0 {
		goto z
	}
	aQ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	h = aQ
A:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto w
	}
	if 1073741823 < t {
		goto n
	}
	V = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = m.G27
	if aS == aT {
		goto B
	}
	n = h
	aa = b + 60
	k = 0
	ab = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	e = Fn6585(m, n, aa, ab)
	a = m.M
	if k == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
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
	if e == 0 {
		goto a
	}
	aU = m.G22
	if e == aU {
		goto p
	}
	aV = m.G21
	if e == aV {
		goto p
	}
	aW = m.G5
	if e != aW {
		goto D
	}
p:
	aX = m.G22
	ah = base.B2i32(e == aX)
E:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aY = m.G22
	aZ = m.G21
	if ah != 0 {
		goto F
	}
	o = aY
G:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		f = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ak + 1
	f = o
	goto b
H:
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if L < 0 {
		u = c
		goto j
	}
	N = L
	goto k
I:
	if i == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
J:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto r
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if c == 0 {
		goto a
	}
	aC = m.G22
	if c == aC {
		goto s
	}
	aD = m.G21
	if c == aD {
		goto s
	}
	aE = m.G5
	if c != aE {
		goto H
	}
s:
	aF = m.G22
	N = base.B2i32(c == aF)
	goto k
g:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	g = r
	goto f
h:
	y = 0
	av = m.G1
	aw = Fn6643(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, av+42341, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < y {
		goto I
	}
	if l2 != 0 {
		g = i
		goto f
	}
	if i != 0 {
		g = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 42341
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122704
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+122245, b+32)
	a = m.M
	goto c
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < D {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto h
x:
	if 1073741823 < j {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto b
y:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto M
	}
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, R, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	S = Fn6594(m, z)
	a = m.M
	if S != 0 {
		d = S
		goto m
	}
	goto a
z:
	aR = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	h = aR
	goto A
B:
	A = *(*int32)(unsafe.Add(a, uint32(h)+8))
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
N:
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
O:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	n = A
	aa = b + 56
	k = B
	ab = 2
	goto C
D:
	ag = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ag < 0 {
		u = e
		goto j
	}
	ah = ag
	goto E
F:
	o = aZ
	goto G
}
func Fn6839(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, g, H, aK, z, aL, n, I, J, aM, aN, aO, K, d, aP, L int32
	var aQ, N, aR, aS, f, O, P, Q, R, S, aT, T, aU, U, aV, aW int32
	var h, aX, aY, V, W, X, aZ, a0, i, a1, a2, o, Y, Z, A, aa int32
	var ab, ac, a3, ad, ae, a4, B, a5, p, af, ag, a6, a7, a8, ah, a9 int32
	var ba, c, bb, bc, q, ai, aj, C, ak, al, am, D, bd, be, r, t int32
	var an, E, ao, ap, aq, ar, as, e, bf, bg, F, G, at, au, av, aw int32
	var s, j, ax, ay, az, aA, aB, aC, aD, u, v, aE, aF, w, x, aG int32
	var aH, k, l, b, aI, y int32
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[109])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[110])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aK, z, aL)
	a = m.M
	if n == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		d = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	d = n
e:
	aP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if N == 0 {
		goto r
	}
	aR = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	f = aR
s:
	if f != 0 {
		goto t
	}
	w = 144
	x = d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		b = w
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		b = w
		goto a
	}
	k = w
	l = x
b:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = k
a:
	aI = m.G1
	Fn6726(m, aI+37069, b, aI+1482)
	a = m.M
	y = 0
c:
	m.G0 = g + 16
	return y
q:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto f
	}
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, J, aN)
	a = m.M
	if aO != 0 {
		goto v
	}
	b = 144
	goto a
f:
	K = Fn6733(m, z)
	a = m.M
	if K != 0 {
		d = K
		goto e
	}
	b = 144
	goto a
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
r:
	aS = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	f = aS
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	Q = m.Env.PyObject_IsInstance(m, l1, f)
	a = m.M
	if Q != -1 {
		goto w
	}
	u = 144
	v = f
x:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		b = u
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF == 0 {
		k = u
		l = v
		goto b
	}
	b = u
	goto a
w:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if Q == 0 {
		goto y
	}
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[114])))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto z
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l1, T)
	a = m.M
	h = aV
A:
	if h != 0 {
		goto B
	}
	b = 145
	goto a
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if ad&268435456 == 0 {
		goto C
	}
	ae = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[109])))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[115])))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a4, B, a5)
	a = m.M
	if p == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		e = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	e = p
i:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G27
	if bf == bg {
		goto E
	}
	s = e
	j = 0
	ax = g + 12
	ay = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	az = Fn6723(m, s, ax, ay)
	a = m.M
	if j == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if az != 0 {
		y = az
		goto c
	}
	b = 150
	goto a
z:
	aW = m.Env.PyObject_GetAttr(m, l1, T)
	a = m.M
	h = aW
	goto A
B:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if aY&268435456 == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X {
		y = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
	y = l1
	goto c
G:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[112])))
	i = Fn6722(m, a0)
	a = m.M
	if i == 0 {
		b = 148
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[116])))
	o = Fn6760(m, i, a2)
	a = m.M
	if o == 0 {
		u = 148
		v = i
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	A = 0
	Fn6759(m, o, A, A, A)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(aa <= 1073741823) {
		b = 148
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	ac = 148
	if ab == 0 {
		k = ac
		l = o
		goto b
	}
	b = ac
	goto a
C:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[112])))
	c = Fn6722(m, ba)
	a = m.M
	if ad&134217728 == 0 {
		goto H
	}
	if c != 0 {
		goto I
	}
	b = 152
	goto a
D:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto m
	}
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ag, a7)
	a = m.M
	if a8 != 0 {
		goto J
	}
	b = 150
	goto a
m:
	ah = Fn6733(m, B)
	a = m.M
	if ah != 0 {
		e = ah
		goto i
	}
	b = 150
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
H:
	D = 154
	if c == 0 {
		b = D
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[113])))
	r = Fn6760(m, c, be)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto K
	}
	if 1073741823 < t {
		goto n
	}
	an = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	E = 0
	Fn6759(m, r, E, E, E)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		b = D
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	aq = 154
	if ap == 0 {
		k = aq
		l = r
		goto b
	}
	b = aq
	goto a
I:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[116])))
	q = Fn6760(m, c, bc)
	a = m.M
	if q == 0 {
		w = 152
		x = c
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	C = 0
	Fn6759(m, q, C, C, C)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(ak <= 1073741823) {
		b = 152
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	am = 152
	if al == 0 {
		k = am
		l = q
		goto b
	}
	b = am
	goto a
K:
	if 1073741823 < t {
		b = D
		goto a
	}
	ar = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = 154
	if ar != 0 {
		b = as
		goto a
	}
	k = as
	l = c
	goto b
E:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
L:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
M:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	s = F
	j = G
	ax = g + 8
	ay = 2
	goto F
}
func Fn6840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, g, H, aK, z, aL, n, I, J, aM, aN, aO, K, d, aP, L int32
	var aQ, N, aR, aS, f, O, P, Q, R, S, aT, T, aU, U, aV, aW int32
	var h, aX, aY, V, W, X, aZ, a0, i, a1, a2, o, Y, Z, A, aa int32
	var ab, ac, a3, ad, ae, a4, B, a5, p, af, ag, a6, a7, a8, ah, a9 int32
	var ba, c, bb, bc, q, ai, aj, C, ak, al, am, D, bd, be, r, t int32
	var an, E, ao, ap, aq, ar, as, e, bf, bg, F, G, at, au, av, aw int32
	var s, j, ax, ay, az, aA, aB, aC, aD, u, v, aE, aF, w, x, aG int32
	var aH, k, l, b, aI, y int32
	aJ = m.G0
	g = aJ - 16
	m.G0 = g
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[109])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[110])))
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aK, z, aL)
	a = m.M
	if n == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		d = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	d = n
e:
	aP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if N == 0 {
		goto r
	}
	aR = m.T0[N].(func(*base.Module, int32, int32) int32)(m, d, L)
	a = m.M
	f = aR
s:
	if f != 0 {
		goto t
	}
	w = 158
	x = d
u:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		b = w
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		b = w
		goto a
	}
	k = w
	l = x
b:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = k
a:
	aI = m.G1
	Fn6726(m, aI+36958, b, aI+1482)
	a = m.M
	y = 0
c:
	m.G0 = g + 16
	return y
q:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto f
	}
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_GivenExceptionMatches(m, J, aN)
	a = m.M
	if aO != 0 {
		goto v
	}
	b = 158
	goto a
f:
	K = Fn6733(m, z)
	a = m.M
	if K != 0 {
		d = K
		goto e
	}
	b = 158
	goto a
v:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
r:
	aS = m.Env.PyObject_GetAttr(m, d, L)
	a = m.M
	f = aS
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	Q = m.Env.PyObject_IsInstance(m, l1, f)
	a = m.M
	if Q != -1 {
		goto w
	}
	u = 158
	v = f
x:
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		b = u
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF == 0 {
		k = u
		l = v
		goto b
	}
	b = u
	goto a
w:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if Q == 0 {
		goto y
	}
	aT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[114])))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if U == 0 {
		goto z
	}
	aV = m.T0[U].(func(*base.Module, int32, int32) int32)(m, l1, T)
	a = m.M
	h = aV
A:
	if h != 0 {
		goto B
	}
	b = 159
	goto a
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if ad&134217728 == 0 {
		goto C
	}
	ae = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[109])))
	B = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[115])))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a4, B, a5)
	a = m.M
	if p == 0 {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		e = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = af + 1
	e = p
i:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = m.G27
	if bf == bg {
		goto E
	}
	s = e
	j = 0
	ax = g + 12
	ay = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	az = Fn6723(m, s, ax, ay)
	a = m.M
	if j == 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if az != 0 {
		y = az
		goto c
	}
	b = 164
	goto a
z:
	aW = m.Env.PyObject_GetAttr(m, l1, T)
	a = m.M
	h = aW
	goto A
B:
	aX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if aY&134217728 == 0 {
		goto G
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X {
		y = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = X + 1
	y = l1
	goto c
G:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[112])))
	i = Fn6722(m, a0)
	a = m.M
	if i == 0 {
		b = 162
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[117])))
	o = Fn6760(m, i, a2)
	a = m.M
	if o == 0 {
		u = 162
		v = i
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	A = 0
	Fn6759(m, o, A, A, A)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(aa <= 1073741823) {
		b = 162
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	ac = 162
	if ab == 0 {
		k = ac
		l = o
		goto b
	}
	b = ac
	goto a
C:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[112])))
	c = Fn6722(m, ba)
	a = m.M
	if ad&268435456 == 0 {
		goto H
	}
	if c != 0 {
		goto I
	}
	b = 166
	goto a
D:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto m
	}
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ag, a7)
	a = m.M
	if a8 != 0 {
		goto J
	}
	b = 164
	goto a
m:
	ah = Fn6733(m, B)
	a = m.M
	if ah != 0 {
		e = ah
		goto i
	}
	b = 164
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
H:
	D = 168
	if c == 0 {
		b = D
		goto a
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[113])))
	r = Fn6760(m, c, be)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == 0 {
		goto K
	}
	if 1073741823 < t {
		goto n
	}
	an = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	E = 0
	Fn6759(m, r, E, E, E)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		b = D
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	aq = 168
	if ap == 0 {
		k = aq
		l = r
		goto b
	}
	b = aq
	goto a
I:
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[117])))
	q = Fn6760(m, c, bc)
	a = m.M
	if q == 0 {
		w = 166
		x = c
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	C = 0
	Fn6759(m, q, C, C, C)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if !(ak <= 1073741823) {
		b = 166
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	am = 166
	if al == 0 {
		k = am
		l = q
		goto b
	}
	b = am
	goto a
K:
	if 1073741823 < t {
		b = D
		goto a
	}
	ar = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	as = 168
	if ar != 0 {
		b = as
		goto a
	}
	k = as
	l = c
	goto b
E:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
L:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
M:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	s = F
	j = G
	ax = g + 8
	ay = 2
	goto F
}
func Fn7770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ap, c, aq, x, y, E, z, ar, as, j, p, at, au, av, q int32
	var F, b, aw, G, ax, H, ay, r, az, aA, aB, I, J, aC, k, K int32
	var L, aD, N, O, P, aE, Q, aF, R, aG, aH, l, aI, S, T, aJ int32
	var aK, s, aL, t, aM, aN, e, U, aO, aP, aQ, aR, V, W, X, Y int32
	var aS, A, Z, aT, aU, aa, ab, ac, aV, aW, n, u, aX, aY, ad, ae int32
	var aZ, v, a0, w, a1, a2, B, a3, a4, g, a5, af, a6, ag, a7, a8 int32
	var o, ah, ai, h, i, aj, ak, al, d, f, am, an, ao, C int32
	var a9 int64
	_, _ = av, aB
	D = 0
	ap = m.G0
	c = ap - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = D
	aq = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a9
	if l3 == D {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 65534
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+122245, c)
	a = m.M
c:
	ao = m.G1
	Fn7562(m, ao+65454, 1778, ao+2283)
	a = m.M
	C = 0
g:
	m.G0 = c + 80
	return C
h:
	if k != 0 {
		goto q
	}
	h = 0
	i = 1781
b:
	Fn7518(m, h)
	a = m.M
	aj = m.G1
	Fn7562(m, aj+65454, i, aj+2283)
	a = m.M
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al == ak {
		C = 0
		goto g
	}
	d = al
	f = ak
a:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	C = f
	goto g
r:
	aC = m.Env.PyObject_GetAttr(m, b, G)
	a = m.M
	k = aC
	goto h
s:
	if j == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
d:
	aw = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[119])))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if H == 0 {
		goto r
	}
	ay = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, G)
	a = m.M
	k = ay
	goto h
e:
	if l2 != 1 {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = q
	b = q
	goto d
f:
	z = 0
	ar = m.G1
	as = Fn7687(m, l3, l1+l2<<2, c+64, z, c+76, l2, x, ar+65534, z)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if as < z {
		goto s
	}
	if l2 != 0 {
		b = j
		goto d
	}
	if j != 0 {
		b = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p + 65534
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+122245, c+32)
	a = m.M
	goto c
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = y
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aD = m.G5
	if k != aD {
		goto v
	}
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		d = b
		f = N
		goto a
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	d = b
	f = P
	goto a
v:
	aE = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[119])))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if R == 0 {
		goto w
	}
	aG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, b, Q)
	a = m.M
	l = aG
x:
	if l != 0 {
		goto y
	}
	h = 0
	i = 1783
	goto b
w:
	aH = m.Env.PyObject_GetAttr(m, b, Q)
	a = m.M
	l = aH
	goto x
y:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aJ = m.G42
	aK = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[119])))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if aI != aJ {
		goto z
	}
	if t == 0 {
		goto A
	}
	aM = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	e = aM
B:
	U = 1784
	if e != 0 {
		goto C
	}
	h = 0
	i = U
	goto b
z:
	if t == 0 {
		goto D
	}
	aV = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	n = aV
E:
	u = 1785
	if n != 0 {
		goto F
	}
	h = 0
	i = u
	goto b
A:
	aN = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	e = aN
	goto B
C:
	aO = m.G22
	if e == aO {
		goto l
	}
	aP = m.G21
	if e == aP {
		goto l
	}
	aQ = m.G5
	if e != aQ {
		goto G
	}
l:
	aR = m.G22
	W = base.B2i32(e == aR)
H:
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
	if W == 0 {
		goto I
	}
	aS = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[119])))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		d = b
		f = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Z + 1
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[119])))
	d = b
	f = aU
	goto a
G:
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if V < 0 {
		h = e
		i = U
		goto b
	}
	W = V
	goto H
I:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		d = b
		f = aa
		goto a
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	d = b
	f = ac
	goto a
D:
	aW = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	n = aW
	goto E
F:
	aX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	aZ = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[119])))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aY&268435456 == 0 {
		goto J
	}
	if w == 0 {
		goto K
	}
	a1 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	B = a1
L:
	if B != 0 {
		d = b
		f = B
		goto a
	}
	h = 0
	i = u
	goto b
J:
	if w == 0 {
		goto M
	}
	a3 = m.T0[w].(func(*base.Module, int32, int32) int32)(m, b, v)
	a = m.M
	g = a3
N:
	if g != 0 {
		goto O
	}
	h = 0
	i = u
	goto b
K:
	a2 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	B = a2
	goto L
M:
	a4 = m.Env.PyObject_GetAttr(m, b, v)
	a = m.M
	g = a4
	goto N
O:
	a5 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[120])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ag == 0 {
		goto P
	}
	a7 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	o = a7
Q:
	if o == 0 {
		h = g
		i = u
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		d = b
		f = o
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		d = b
		f = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = b
	f = o
	goto a
P:
	a8 = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	o = a8
	goto Q
}
func Fn8476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, av, b, aw, z, A, H, ax, ay, j, r, az, aA, aB, s, I int32
	var h, aC, J, aD, K, aE, t, aF, aG, aH, L, N, aI, f, o, aJ int32
	var O, aK, P, aL, aM, c, Q, R, S, B, aN, T, U, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, u, V, aZ, v, C, W, d, a0 int32
	var X, a1, Y, a2, a3, e, a4, a5, Z, aa, ab, a6, D, w, ac, g int32
	var a7, x, a8, a9, ba, ad, i, ae, af, ag, bb, bc, ah, bd, be, E int32
	var ai, aj, ak, al, am, an, ao, ap, aq, F, k, l, n, ar, p, y int32
	var as, at, au, q int32
	var bf int64
	_, _ = aB, aH
	G = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aw = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == G {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, t+122245, b)
	a = m.M
a:
	au = m.G1
	Fn8389(m, au+97029, 266, au+1881)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
i:
	o = 0
	if f == o {
		k = o
		l = o
		n = o
		goto b
	}
	aJ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[123])))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if P == 0 {
		goto t
	}
	aL = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	c = aL
u:
	if c != 0 {
		goto v
	}
	Q = 0
	k = f
	l = Q
	n = Q
b:
	Fn8367(m, k)
	a = m.M
	Fn8367(m, l)
	a = m.M
	Fn8367(m, n)
	a = m.M
	ar = m.G1
	Fn8389(m, ar+97029, 267, ar+1881)
	a = m.M
	p = o
w:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		q = p
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		q = p
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = p
	goto c
x:
	aI = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	f = aI
	goto i
y:
	if j == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	aC = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[122])))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if K == 0 {
		goto x
	}
	aE = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	f = aE
	goto i
g:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	h = s
	goto d
h:
	ax = m.G1
	ay = Fn8446(m, l3, l1+l2<<2, b+64, b+60, l2, z, ax+97689)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay < 0 {
		goto y
	}
	if l2 != 0 {
		h = j
		goto d
	}
	if j != 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+122245, b+32)
	a = m.M
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto h
t:
	aM = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	c = aM
	goto u
v:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G26
	if B != aN {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T <= 1073741823 {
		goto C
	}
	d = c
e:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[125])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto D
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, h, X)
	a = m.M
	e = a2
E:
	if e != 0 {
		goto F
	}
	F = 0
k:
	k = d
	l = 0
	n = F
	goto b
l:
	if 1073741823 < C {
		d = v
		goto e
	}
	W = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		d = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = v
	goto e
B:
	aO = m.G24
	if B != aO {
		goto G
	}
	aP = m.G24
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = aR
m:
	if u != 0 {
		goto H
	}
	V = 0
	k = V
	l = c
	n = V
	goto b
C:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	v = c
	C = U
	goto l
G:
	aS = m.G25
	if B == aS {
		aT = m.G25
		aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
		aV = m.T0[aU].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		u = aV
		goto m
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[124])))
	aY = m.Env.PyObject_Format(m, c, aX)
	a = m.M
	u = aY
	goto m
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u
	C = aZ
	goto l
D:
	a3 = m.Env.PyObject_GetAttr(m, h, X)
	a = m.M
	e = a3
	goto E
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G26
	if a4 != a5 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z <= 1073741823 {
		goto J
	}
	g = e
f:
	a7 = m.G1
	x = m.Env.PyObject_Repr(m, g)
	a = m.M
	if x == 0 {
		F = g
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[124])))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = m.G26
	if a9 == ba {
		i = x
		goto K
	}
	ad = Fn8477(m, x, a8)
	a = m.M
	if ad == 0 {
		F = g
		goto k
	}
	i = ad
K:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ag = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	E = 2
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aj = 25
	ak = 31
	al = 7
	am = Fn8457(m, b+64, 4, bd+be+E, ai<<(uint(aj)%32)>>(uint(ak)%32)+int32(uint32(ai)>>(uint(E)%32))&al|(ah<<(uint(aj)%32)>>(uint(ak)%32)+int32(uint32(ah)>>(uint(E)%32))&al))
	a = m.M
	if am != 0 {
		goto L
	}
	k = d
	l = i
	n = 0
	goto b
o:
	if 1073741823 < D {
		g = w
		goto f
	}
	ac = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		g = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = w
	goto f
I:
	ab = m.Env.PyObject_Str(m, e)
	a = m.M
	if ab != 0 {
		goto M
	}
	k = d
	l = e
	n = 0
	goto b
J:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	D = aa
	w = e
	goto o
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	D = a6
	w = ab
	goto o
L:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	p = am
	goto w
}
func Fn8479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, J, aD, q, K, x, L, y, N, aE, aF, z, O, A, P int32
	var r, aG, aH, aI, aJ, aK, Q, B, C, R, aL, S, T, D, h, i int32
	var aM, aN, aO, aP, U, aQ, V, j, c, aR, W, aS, aT, e, E, X int32
	var aU, Y, aV, Z, aW, aX, k, aa, ab, ac, ad, aY, s, ae, aZ, af int32
	var a0, ag, a1, a2, d, F, a3, ah, a4, ai, a5, a6, f, aj, ak, al int32
	var am, an, ao, ap, aq, G, H, I, ar, as, l, n, at, au, g, t int32
	var av, aw, o, u, a7, a8, a9, v, ax, ay, w, az, aA, aB, p int32
	var ba int64
	_, _ = aI, a9
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	ba = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	K = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+122245, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	aB = m.G1
	Fn8389(m, aB+98978, 272, aB+1881)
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
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+122245, b+32)
	a = m.M
	goto b
v:
	o = h + 2
	goto a
w:
	o = h + 3
	goto a
e:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[122])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto x
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	e = aS
y:
	E = 0
	X = 273
	if e == E {
		ao = X
		goto k
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[122])))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto z
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, j, Y)
	a = m.M
	k = aW
A:
	if k != 0 {
		goto B
	}
	G = 0
	H = e
	I = X
l:
	Fn8367(m, H)
	a = m.M
	Fn8367(m, G)
	a = m.M
	ar = m.G1
	Fn8389(m, ar+98978, I, ar+1881)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		g = E
		goto g
	}
	l = E
	n = as
h:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		g = l
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		g = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = l
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = g
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		p = g
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		p = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = g
	goto d
m:
	Q = (2 - l2) & 3
	if Q == 0 {
		D = l2
		goto C
	}
	B = l2
	C = b + 72 + l2<<2
	R = Q
D:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if aL == 0 {
		o = B
		goto a
	}
	S = B + 1
	T = R + -1
	if T != 0 {
		B = S
		C = C + 4
		R = T
		goto D
	}
	D = S
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = D
	i = b + 72 + D<<2
E:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if aM == 0 {
		o = h
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aN != 0 {
		goto F
	}
	o = h + 1
	goto a
s:
	aJ = m.G1
	aK = Fn8446(m, l3, K, b+56, b+72, l2, q, aJ+99132)
	a = m.M
	if aK < 0 {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aE = m.G1
	aF = Fn8446(m, l3, K, b+56, b+72, l2, q, aE+99132)
	a = m.M
	if aF < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto j
F:
	aO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aO == 0 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aP == 0 {
		goto w
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto E
	}
	goto e
x:
	aT = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	e = aT
	goto y
n:
	G = ap
	H = 0
	I = aq
	goto l
k:
	ap = 0
	aq = ao
	goto n
z:
	aX = m.Env.PyObject_GetAttr(m, j, Y)
	a = m.M
	k = aX
	goto A
B:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if e == k {
		goto K
	}
	aY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[130])))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		l = s
		n = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ae + 1
	l = s
	n = c
	goto h
K:
	aZ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[125])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ag == 0 {
		goto L
	}
	a1 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = a1
M:
	F = 275
	if d == 0 {
		ao = F
		goto k
	}
	a3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[125])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ai == 0 {
		goto N
	}
	a5 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, j, ah)
	a = m.M
	f = a5
O:
	if f == 0 {
		ap = d
		aq = F
		goto n
	}
	aj = Fn8480(m, d, f)
	a = m.M
	if aj == 0 {
		G = d
		H = f
		I = F
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	l = aj
	n = c
	goto h
L:
	a2 = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = a2
	goto M
N:
	a6 = m.Env.PyObject_GetAttr(m, j, ah)
	a = m.M
	f = a6
	goto O
}
func Fn8522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, av, b, aw, z, A, H, ax, ay, j, r, az, aA, aB, s, I int32
	var h, aC, J, aD, K, aE, t, aF, aG, aH, L, N, aI, f, o, aJ int32
	var O, aK, P, aL, aM, c, Q, R, S, B, aN, T, U, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, aY, u, V, aZ, v, C, W, d, a0 int32
	var X, a1, Y, a2, a3, e, a4, a5, Z, aa, ab, a6, D, w, ac, g int32
	var a7, x, a8, a9, ba, ad, i, ae, af, ag, bb, bc, ah, bd, be, E int32
	var ai, aj, ak, al, am, an, ao, ap, aq, F, k, l, n, ar, p, y int32
	var as, at, au, q int32
	var bf int64
	_, _ = aB, aH
	G = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aw = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == G {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, t+122245, b)
	a = m.M
a:
	au = m.G1
	Fn8389(m, au+96984, 468, au+1881)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
i:
	o = 0
	if f == o {
		k = o
		l = o
		n = o
		goto b
	}
	aJ = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[123])))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if P == 0 {
		goto t
	}
	aL = m.T0[P].(func(*base.Module, int32, int32) int32)(m, f, O)
	a = m.M
	c = aL
u:
	if c != 0 {
		goto v
	}
	Q = 0
	k = f
	l = Q
	n = Q
b:
	Fn8367(m, k)
	a = m.M
	Fn8367(m, l)
	a = m.M
	Fn8367(m, n)
	a = m.M
	ar = m.G1
	Fn8389(m, ar+96984, 469, ar+1881)
	a = m.M
	p = o
w:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		q = p
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < as {
		q = p
		goto c
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = at
	if at != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	q = p
	goto c
x:
	aI = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	f = aI
	goto i
y:
	if j == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	aC = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[122])))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if K == 0 {
		goto x
	}
	aE = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	f = aE
	goto i
g:
	if l2 != 1 {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	h = s
	goto d
h:
	ax = m.G1
	ay = Fn8446(m, l3, l1+l2<<2, b+64, b+60, l2, z, ax+97689)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay < 0 {
		goto y
	}
	if l2 != 0 {
		h = j
		goto d
	}
	if j != 0 {
		h = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+122245, b+32)
	a = m.M
	goto a
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto h
t:
	aM = m.Env.PyObject_GetAttr(m, f, O)
	a = m.M
	c = aM
	goto u
v:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G26
	if B != aN {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T <= 1073741823 {
		goto C
	}
	d = c
e:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[125])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto D
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, h, X)
	a = m.M
	e = a2
E:
	if e != 0 {
		goto F
	}
	F = 0
k:
	k = d
	l = 0
	n = F
	goto b
l:
	if 1073741823 < C {
		d = v
		goto e
	}
	W = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		d = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = v
	goto e
B:
	aO = m.G24
	if B != aO {
		goto G
	}
	aP = m.G24
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = aR
m:
	if u != 0 {
		goto H
	}
	V = 0
	k = V
	l = c
	n = V
	goto b
C:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	v = c
	C = U
	goto l
G:
	aS = m.G25
	if B == aS {
		aT = m.G25
		aU = *(*int32)(unsafe.Add(a, uint32(aT)+44))
		aV = m.T0[aU].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		u = aV
		goto m
	}
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[124])))
	aY = m.Env.PyObject_Format(m, c, aX)
	a = m.M
	u = aY
	goto m
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u
	C = aZ
	goto l
D:
	a3 = m.Env.PyObject_GetAttr(m, h, X)
	a = m.M
	e = a3
	goto E
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G26
	if a4 != a5 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z <= 1073741823 {
		goto J
	}
	g = e
f:
	a7 = m.G1
	x = m.Env.PyObject_Repr(m, g)
	a = m.M
	if x == 0 {
		F = g
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[124])))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ba = m.G26
	if a9 == ba {
		i = x
		goto K
	}
	ad = Fn8477(m, x, a8)
	a = m.M
	if ad == 0 {
		F = g
		goto k
	}
	i = ad
K:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ag = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	E = 2
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aj = 25
	ak = 31
	al = 7
	am = Fn8457(m, b+64, 4, bd+be+E, ai<<(uint(aj)%32)>>(uint(ak)%32)+int32(uint32(ai)>>(uint(E)%32))&al|(ah<<(uint(aj)%32)>>(uint(ak)%32)+int32(uint32(ah)>>(uint(E)%32))&al))
	a = m.M
	if am != 0 {
		goto L
	}
	k = d
	l = i
	n = 0
	goto b
o:
	if 1073741823 < D {
		g = w
		goto f
	}
	ac = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		g = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = w
	goto f
I:
	ab = m.Env.PyObject_Str(m, e)
	a = m.M
	if ab != 0 {
		goto M
	}
	k = d
	l = e
	n = 0
	goto b
J:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	D = aa
	w = e
	goto o
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	D = a6
	w = ab
	goto o
L:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	p = am
	goto w
}
func Fn8524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, J, aD, q, K, x, L, y, N, aE, aF, z, O, A, P int32
	var r, aG, aH, aI, aJ, aK, Q, B, C, R, aL, S, T, D, h, i int32
	var aM, aN, aO, aP, U, aQ, V, j, c, aR, W, aS, aT, e, E, X int32
	var aU, Y, aV, Z, aW, aX, k, aa, ab, ac, ad, aY, s, ae, aZ, af int32
	var a0, ag, a1, a2, d, F, a3, ah, a4, ai, a5, a6, f, aj, ak, al int32
	var am, an, ao, ap, aq, G, H, I, ar, as, l, n, at, au, g, t int32
	var av, aw, o, u, a7, a8, a9, v, ax, ay, w, az, aA, aB, p int32
	var ba int64
	_, _ = aI, a9
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	ba = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto i
	}
	K = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, r+122245, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	aB = m.G1
	Fn8389(m, aB+98935, 474, aB+1881)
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
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+122245, b+32)
	a = m.M
	goto b
v:
	o = h + 2
	goto a
w:
	o = h + 3
	goto a
e:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[122])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if W == 0 {
		goto x
	}
	aS = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	e = aS
y:
	E = 0
	X = 475
	if e == E {
		ao = X
		goto k
	}
	aU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[122])))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if Z == 0 {
		goto z
	}
	aW = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, j, Y)
	a = m.M
	k = aW
A:
	if k != 0 {
		goto B
	}
	G = 0
	H = e
	I = X
l:
	Fn8367(m, H)
	a = m.M
	Fn8367(m, G)
	a = m.M
	ar = m.G1
	Fn8389(m, ar+98935, I, ar+1881)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		g = E
		goto g
	}
	l = E
	n = as
h:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		g = l
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		g = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = l
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = g
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		p = g
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		p = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = g
	goto d
m:
	Q = (2 - l2) & 3
	if Q == 0 {
		D = l2
		goto C
	}
	B = l2
	C = b + 72 + l2<<2
	R = Q
D:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if aL == 0 {
		o = B
		goto a
	}
	S = B + 1
	T = R + -1
	if T != 0 {
		B = S
		C = C + 4
		R = T
		goto D
	}
	D = S
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = D
	i = b + 72 + D<<2
E:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if aM == 0 {
		o = h
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aN != 0 {
		goto F
	}
	o = h + 1
	goto a
s:
	aJ = m.G1
	aK = Fn8446(m, l3, K, b+56, b+72, l2, q, aJ+99132)
	a = m.M
	if aK < 0 {
		goto b
	}
	goto m
i:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
j:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aE = m.G1
	aF = Fn8446(m, l3, K, b+56, b+72, l2, q, aE+99132)
	a = m.M
	if aF < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto j
F:
	aO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aO == 0 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aP == 0 {
		goto w
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto E
	}
	goto e
x:
	aT = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	e = aT
	goto y
n:
	G = ap
	H = 0
	I = aq
	goto l
k:
	ap = 0
	aq = ao
	goto n
z:
	aX = m.Env.PyObject_GetAttr(m, j, Y)
	a = m.M
	k = aX
	goto A
B:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if e == k {
		goto K
	}
	aY = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[130])))
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		l = s
		n = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ae + 1
	l = s
	n = c
	goto h
K:
	aZ = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[125])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ag == 0 {
		goto L
	}
	a1 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = a1
M:
	F = 477
	if d == 0 {
		ao = F
		goto k
	}
	a3 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[125])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ai == 0 {
		goto N
	}
	a5 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, j, ah)
	a = m.M
	f = a5
O:
	if f == 0 {
		ap = d
		aq = F
		goto n
	}
	aj = Fn8480(m, d, f)
	a = m.M
	if aj == 0 {
		G = d
		H = f
		I = F
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	l = aj
	n = c
	goto h
L:
	a2 = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = a2
	goto M
N:
	a6 = m.Env.PyObject_GetAttr(m, j, ah)
	a = m.M
	f = a6
	goto O
}
func Fn8717(m *base.Module) int32 {
	a := m.M
	var L, b, t, d, j, N, O, P, Q, R, u, k, S, T, U, V int32
	var W, v, l, X, Y, Z, aa, ab, w, n, ac, ad, ae, af, ag, x int32
	var f, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, y, e int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, z, c, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, A, o, a2, a3, a4, a5, a6, B, i, a7, a8, a9 int32
	var ba, bb, bc, C, g, bd, be, bf, bg, bh, bi, D, q, bj, bk, bl int32
	var bm, E, h, bn, bo, bp, bq, br, bs, bt, F, G, H, r, I, s int32
	var J, K, p int32
	var bu int64
	L = m.G0
	b = L - 128
	m.G0 = b
	t = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		p = t
		goto b
	}
	j = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	u = Fn8733(m, b+44, b+48, P, Q, R, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	v = Fn8733(m, b+40, b+48, U, V, W, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	w = Fn8733(m, b+36, b+48, Z, aa, ab, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141]))) = w
	if w == 0 {
		goto a
	}
	n = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	x = Fn8733(m, b+32, b+48, ae, af, ag, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144]))) = x
	if x == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	y = Fn8733(m, b+28, b+48, ar, as, at, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	bu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
	z = Fn8733(m, b+24, b+48, aE, aF, aG, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))) = z
	if z == 0 {
		goto a
	}
	c = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	A = Fn8733(m, b+20, b+48, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = A
	if A == 0 {
		goto a
	}
	o = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187])))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	B = Fn8733(m, b+16, b+48, a4, a5, a6, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193])))
	C = Fn8733(m, b+12, b+48, ba, bb, bc, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	E = Fn8733(m, b+8, b+48, bk, bl, bm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204]))) = E
	if E == 0 {
		goto a
	}
	h = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	F = Fn8733(m, b+4, b+48, br, bs, bt, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211]))) = F
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		p = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	r = 0
	if H == r {
		K = r
		goto c
	}
	p = r
b:
	m.G0 = b + 128
	return p
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = K
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		p = t
		goto b
	}
	s = -1
	J = I + s
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		p = s
		goto b
	}
	K = s
	goto c
}
func Fn9440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a1, j, b, a2, a3, U, H, a4, a5, a6, f, V, a7, a8, a9, t int32
	var ba, bb, W, X, Y, I, u, Z, bc, aa, v, ab, ac, ad, bd, g int32
	var J, e, be, ae, bf, K, af, L, ag, N, ah, O, ai, k, P, aj int32
	var ak, bg, bh, bi, al, am, l, an, w, ao, ap, bj, x, aq, bk, bl int32
	var bm, bn, ar, bo, as, bp, bq, c, at, Q, au, av, aw, ax, br, bs int32
	var bt, bu, d, ay, az, aA, y, aB, bv, aC, aD, h, bw, bx, aE, aF int32
	var aG, aH, o, p, q, n, aI, aJ, aK, aL, aM, i, aN, by, r, bz int32
	var bA, bB, bC, bD, aO, aP, aQ, aR, aS, z, aT, aU, s, aV, aW, aX int32
	var aY, A, B, aZ, C, D, E, F, R, bE, a0, G, S int32
	var T int64
	_, _, _ = a9, bm, bw
	a1 = m.G0
	j = a1 - 32
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		S = 0
	}
j:
	m.G0 = j + 32
	return S
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9304(m, l0)
	a = m.M
	S = G
	goto j
c:
	Fn9267(m, E)
	a = m.M
	Fn9267(m, D)
	a = m.M
	Fn9267(m, F)
	a = m.M
	R = 0
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bE == R {
		G = R
		goto b
	}
	a0 = m.G1
	Fn9422(m)
	a = m.M
	Fn9291(m, a0+35496, C, a0+1402)
	a = m.M
	G = R
	goto b
d:
	aZ = 0
	C = A
	D = B
	E = aZ
	F = aZ
	goto c
f:
	aV = 180
	aW = m.G1
	Fn9291(m, aW+33238, aV, aW+1402)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	C = aV
	D = 0
	E = l
	F = d
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
z:
	by = m.G2
	r = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216])))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[217])))
	aO = Fn9421(m, bz, by+5139, bA, i, bB, bC, bD)
	a = m.M
	if aO == 0 {
		s = i
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = aO
	goto j
e:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		G = aK
		goto b
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	G = aM
	goto b
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	n = k
	goto e
a:
	C = o
	D = p
	E = q
	F = 0
	goto c
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	if w == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if x != 0 {
		goto B
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aq + 56383
	bk = m.G11
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, aq+61685, j+16)
	a = m.M
	o = 181
	p = 0
	q = l
	goto a
q:
	aj = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aj != 0 {
		al = ai
		am = aj
		l = k
		an = P
		goto p
	}
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		n = k
		goto e
	}
	bg = m.G18
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = Fn9315(m, ak, bh)
	a = m.M
	if bi != 0 {
		goto A
	}
	o = 184
	p = 0
	q = k
	goto a
i:
	be = m.G28
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if J != be {
		goto C
	}
	if ae <= g {
		n = e
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(bf+g<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af < 1073741824 {
		N = K
		ah = af
		goto r
	}
	O = K
s:
	al = g + 1
	am = O
	l = e
	an = 0
	goto p
y:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	if l2 != 0 {
		goto D
	}
	o = 180
	p = ab
	q = v
	goto a
x:
	a3 = m.G5
	if l2 == a3 {
		goto E
	}
	U = 180
	H = 0
	if l2 == H {
		A = U
		B = H
		goto d
	}
	a4 = m.G1
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+36199)
	a = m.M
	A = U
	B = H
	goto d
E:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		V = m.G1
		*(*int32)(unsafe.Add(a, uint32(j))) = V + 115234
		a7 = m.G41
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
		a9 = m.Env.PyErr_Format(m, a8, V+8717, j)
		a = m.M
		A = 184
		B = 0
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ba = m.G28
	if t == ba {
		goto F
	}
	bb = m.G29
	if t != bb {
		goto G
	}
F:
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		g = W
		J = t
		e = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	g = W
	J = t
	e = f
	goto i
G:
	Y = 184
	I = 0
	u = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if u == I {
		A = Y
		B = I
		goto d
	}
	Z = 0
	bc = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	if aa == Z {
		C = Y
		D = I
		E = u
		F = Z
		goto c
	}
	ai = -1
	k = u
	P = aa
	goto q
D:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ad != 0 {
		ai = ac
		k = v
		P = ad
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = ac
	J = bd
	e = v
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
	O = N
	goto s
C:
	if ae <= g {
		n = e
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		O = L
		goto s
	}
	N = L
	ah = ag
	goto r
B:
	bn = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[212])))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if as == 0 {
		goto H
	}
	bp = m.T0[as].(func(*base.Module, int32, int32) int32)(m, x, ar)
	a = m.M
	c = bp
I:
	at = 181
	if c != 0 {
		goto J
	}
	o = at
	p = 0
	q = l
	goto a
H:
	bq = m.Env.PyObject_GetAttr(m, x, ar)
	a = m.M
	c = bq
	goto I
J:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto t
	}
	br = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	d = br
u:
	if d == 0 {
		o = at
		p = c
		q = l
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aA = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[218])))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[219])))
	if aB < 1 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bv != 28 {
		goto w
	}
	aC = m.G1
	aD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[219]))) = aD
	h = *(*int32)(unsafe.Add(a, uint32(aC+989636+aD<<2)+1528))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	T = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(h))) = T
	bw = m.Env.PyObject_Init(m, h, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	i = h
	goto l
t:
	if av == 0 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bs != 0 {
		bt = Fn9299(m, c, Q)
		a = m.M
		d = bt
		goto u
	}
K:
	bu = Fn9300(m, c, Q)
	a = m.M
	d = bu
	goto u
w:
	bx = *(*int32)(unsafe.Add(a, uint32(y)+152))
	aE = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if aE != 0 {
		i = aE
		goto l
	}
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		s = aF
		goto f
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	s = aH
	goto f
}
func Fn10207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, G, aH, y, z, H, A, aI, aJ, i, aK, I, aL, J, q int32
	var K, aM, L, aN, B, N, aO, aP, aQ, O, P, Q, R, C, r, aR int32
	var j, aS, S, T, aT, aU, aV, U, V, s, W, X, Y, k, Z, t int32
	var g, aa, u, ab, aW, ac, ad, l, aX, aY, ae, af, ag, ah, ai, e int32
	var aj, c, D, E, ak, al, aZ, a0, a1, am, a2, a3, a4, n, a5, a6 int32
	var a7, a8, d, o, a9, ba, bb, bc, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, bd, ax, ay, v, F, az, h, f, aA, aB, w, aC, aD, x int32
	var aE, aF, p int32
	var be int64
	_, _ = aV, aX
	aG = m.G0
	b = aG - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	G = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	be = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = be
	if l3 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto a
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 14630
	aS = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if -1 < l2 {
		goto x
	}
	S = j + 6849
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if -1 < l2 {
		goto z
	}
	T = j + 27185
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, j+122245, b)
	a = m.M
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	Y = m.G1
	Fn10133(m, Y+14608, 30, Y+2413)
	a = m.M
	p = 0
c:
	m.G0 = b + 48
	return p
k:
	aa = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[222])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[223])))
	if ab < 1 {
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aW != 12 {
		goto l
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[223]))) = ad
	l = *(*int32)(unsafe.Add(a, uint32(ac+998084+ad<<2)+1072))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aX = m.Env.PyObject_Init(m, l, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, l)
	a = m.M
	e = l
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
C:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto D
	}
	D = e
	E = 35
m:
	ak = m.G1
	Fn10133(m, ak+14608, E, ak+2413)
	a = m.M
	ar = D
E:
	h = ar
	f = 0
d:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if w == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x == 0 {
		p = f
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		p = f
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		p = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto c
b:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	t = Z
	g = k
	goto k
F:
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	switch l2 {
	case 0:
		goto G
	case 1:
		goto H
	default:
		goto w
	}
j:
	A = 0
	aI = m.G1
	aJ = Fn10199(m, l3, l1+l2<<2, b+24, A, b+40, l2, y, aI+14630, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ < A {
		goto F
	}
	if i != 0 {
		q = i
		goto I
	}
	aK = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < I {
		goto J
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = I + 1
J:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	q = J
I:
	K = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if K != 0 {
		t = K
		g = q
		goto k
	}
	aM = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < L {
		k = q
		goto b
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = L + 1
	k = q
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if 1073741823 < C {
		k = r
		goto b
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = C + 1
	k = r
	goto b
G:
	aQ = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if O < 1073741824 {
		goto L
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	k = P
	goto b
H:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
M:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	C = aP
	r = B
	goto o
L:
	Q = m.G5
	R = O + 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	C = R
	r = Q
	goto o
x:
	S = j + 6388
	goto y
z:
	T = j + 122704
	goto A
p:
	if 1073741823 < F {
		h = e
		f = v
		goto d
	}
	az = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		h = e
		f = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = e
	f = v
	goto d
N:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax <= 1073741823 {
		goto O
	}
	h = e
	f = d
	goto d
q:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	v = aw
	F = bd
	goto p
r:
	av = m.G1
	Fn10133(m, av+14608, au, av+2413)
	a = m.M
	aw = 0
	goto q
s:
	if as == 0 {
		goto N
	}
	at = Fn10208(m, d, g)
	a = m.M
	if at != 0 {
		aw = at
		goto q
	}
	au = 49
	goto r
D:
	al = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[224])))
	a0 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[225])))
	a1 = m.Env.PyDict_SetItem(m, c, aZ, a0)
	a = m.M
	if a1 < 0 {
		goto g
	}
	am = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[225])))
	a4 = m.Env.PyDict_SetItem(m, c, a2, a3)
	a = m.M
	if a4 < 0 {
		goto g
	}
	n = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[230])))
	d = Fn10129(m, n+882132, a5, e, a6, a7, a8)
	a = m.M
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = c
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	a9 = m.G22
	if g == a9 {
		goto t
	}
	ba = m.G21
	if g == ba {
		goto t
	}
	bb = m.G5
	if g != bb {
		goto P
	}
t:
	bc = m.G22
	as = base.B2i32(g == bc)
	goto s
l:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ae = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ae != 0 {
		e = ae
		goto B
	}
	af = 30
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		D = ag
		E = af
		goto m
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	D = ai
	E = af
	goto m
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aq = m.G1
	Fn10133(m, aq+14608, 35, aq+2413)
	a = m.M
	ar = e
	goto E
P:
	an = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= an {
		as = an
		goto s
	}
	au = 48
	goto r
O:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	v = d
	F = ay
	goto p
}
func Fn10591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aF, b, I, y, z, J, A, K, B, L, aG, aH, N, aI, O int32
	var aJ, P, k, aK, C, aL, l, Q, D, E, R, F, S, aM, T, aN int32
	var U, g, aO, V, W, aP, aQ, aR, f, X, n, G, H, Y, aS, Z int32
	var aa, d, aT, aU, ab, ac, ad, ae, c, af, ag, ah, aV, o, aW, aX int32
	var ai, aY, p, aj, ak, h, al, am, an, ao, ap, aq, e, q, ar, as int32
	var r, at, au, s, av, aw, ax, t, aZ, a0, a1, u, ay, az, v, aA int32
	var aB, w, aC, aD, aE, i int32
	var a2, a3, j int64
	_, _, _, _ = aO, aR, aT, a1
	x = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == x {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 17775
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	aO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto u
	}
	V = g + 6388
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto w
	}
	W = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+122245, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aE = m.G1
	Fn10462(m, aE+17748, 99, aE+1578)
	a = m.M
	i = 0
c:
	m.G0 = b + 96
	return i
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 17775
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, t+122245, b+32)
	a = m.M
	goto e
a:
	X = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[233])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[234])))
	if Y < 1 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aS != 40 {
		goto p
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[234]))) = aa
	d = *(*int32)(unsafe.Add(a, uint32(Z+1000884+aa<<2)+1072))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	aT = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ah + 1
B:
	aV = m.G2
	o = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[235])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237])))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	p = Fn10582(m, aW, aV+5748, aX, c, ai, ai, aY)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = p
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto q
	}
	e = p
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		i = e
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		i = e
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = e
	goto c
k:
	switch l2 + -2 {
	case 0:
		D = x
		goto r
	case 1:
		goto C
	default:
		goto t
	}
l:
	aG = m.G1
	aH = Fn10563(m, l3, l1+l2<<2, b+64, b+80, l2, y, aG+17775)
	a = m.M
	if aH < 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		k = N
		goto D
	}
	aI = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto E
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
E:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	k = P
D:
	if 1 < uint32(l2) {
		f = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		ax = l2
		goto o
	}
	C = l2 + 1
	if C == 2 {
		f = k
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+C<<2)))
	if aL == 0 {
		ax = C
		goto o
	}
	f = k
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		f = D
		goto a
	}
	aM = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < T {
		goto K
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = T + 1
K:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	f = U
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	D = l
	goto r
u:
	V = g + 6849
	goto v
w:
	W = 2
	goto x
q:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto d
h:
	al = m.G1
	Fn10462(m, al+17748, 99, al+1578)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		e = 0
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto d
	}
	ap = h
	aq = ao
	goto q
p:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ab = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto y
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		h = ac
		goto h
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	h = ae
	goto h
}
func Fn11300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, F, ar, o, G, u, H, v, I, w, as, at, x, J, y int32
	var K, p, au, av, aw, z, ax, ay, L, A, B, N, az, O, P, C int32
	var g, h, aA, aB, aC, aD, Q, aE, j, i, aF, aG, R, S, T, f int32
	var aH, aI, aJ, U, V, W, q, D, aK, aL, aM, X, Y, aN, aO, c int32
	var Z, aa, ab, aP, aQ, e, ac, E, ad, ae, af, k, ag, d, ah, ai int32
	var aj, ak, l, r, aR, aS, aT, s, al, am, t, an, ao, ap, n int32
	var aU int64
	_, _ = aw, aT
	aq = m.G0
	b = aq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	aU = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto k
	}
	G = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 102171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, p+122245, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ap = m.G1
	Fn11121(m, ap+102139, 321, ap+2982)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 102171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+122245, b+32)
	a = m.M
	goto c
s:
	l = g + 2
	goto b
t:
	l = g + 3
	goto b
f:
	aE = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[241])))
	aG = m.Env.PyObject_HasAttrWithError(m, i, aF)
	a = m.M
	switch aG + 1 {
	case 0:
		goto h
	case 1:
		goto u
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto v
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
h:
	ag = m.G1
	Fn11121(m, ag+102139, 327, ag+2982)
	a = m.M
	d = 0
a:
	if j == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		n = d
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		n = d
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = d
	goto e
m:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 56 + l2<<2
	N = L
x:
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if az == 0 {
		l = A
		goto b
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
		goto f
	}
	g = C
	h = b + 56 + C<<2
y:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if aA == 0 {
		l = g
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aB != 0 {
		goto z
	}
	l = g + 1
	goto b
p:
	z = 0
	ax = m.G1
	ay = Fn11252(m, l3, G, b+64, z, b+56, l2, o, ax+102171, z)
	a = m.M
	if ay < z {
		goto c
	}
	goto m
k:
	if l2 != 2 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	as = m.G1
	at = Fn11252(m, l3, G, b+64, w, b+56, l2, o, as+102171, w)
	a = m.M
	if at < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
q:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto l
z:
	aC = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aC == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aD == 0 {
		goto t
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto y
	}
	goto f
u:
	R = m.G21
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		d = R
		goto a
	}
	T = m.G21
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	d = T
	goto a
v:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	V = b + 68
	W = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[242])))
	D = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[243])))
	if D != aK {
		goto F
	}
	X = 24
G:
	Y = *(*int32)(unsafe.Add(a, uint32(q+X)))
	if Y == 0 {
		goto n
	}
	aN = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, V, -2147483646, 0)
	a = m.M
	c = aN
H:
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
	if c == 0 {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto j
	}
	E = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		ae = E
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad
J:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if e == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	if k == 1073741823 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = e
	goto a
n:
	aO = m.Env.PyObject_VectorcallDict(m, q, V, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto H
F:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aL&8 == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)+28))
	X = aM
	goto G
}
