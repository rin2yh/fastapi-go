//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p106"
	"unsafe"
)

func Fn277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, t, aE, l, G, u, H, v, I, w, J, x, K, aF, aG int32
	var y, L, z, N, A, O, B, P, n, aH, aI, aJ, aK, aL, Q, R int32
	var C, S, D, aM, T, U, E, d, e, aN, aO, aP, aQ, V, W, aR int32
	var X, f, g, h, c, aS, Y, aT, aU, Z, aa, aV, ab, aW, ac, aX int32
	var aY, ad, aZ, ae, a0, af, a1, a2, ag, ah, ai, aj, F, ak, i, al int32
	var am, an, ao, ap, aq, ar, as, j, o, a3, a4, a5, p, at, au, q int32
	var av, aw, r, ax, ay, s, az, aA, aB, k int32
	var aC, a6, a7 int64
	_, _ = aJ, a5
	aD = m.G0
	b = aD - 112
	m.G0 = b
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aC
	t = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE
	a6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto k
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+122397, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aB = m.G1
	Fn238(m, aB+101812, 83, aB+2900)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 30144
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, o+122397, b+32)
	a = m.M
	goto b
v:
	j = e + 2
	goto a
w:
	j = e + 3
	goto a
e:
	aR = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[3])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if Y == 0 {
		goto x
	}
	aT = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, h)
	a = m.M
	Z = aT
y:
	aa = 0
	if aa <= Z {
		goto z
	}
	F = 84
o:
	ak = m.G1
	Fn238(m, ak+101812, F, ak+2900)
	a = m.M
	i = aa
p:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto q
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if h == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if g == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if f == 0 {
		k = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		k = i
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = i
	goto d
r:
	Q = 0
	R = (Q - l2) & 3
	if R == Q {
		E = l2
		goto A
	}
	C = b + 96 + l2<<2
	S = R
	D = l2
B:
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if aM == 0 {
		j = D
		goto a
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		C = C + 4
		S = U
		D = T
		goto B
	}
	E = T
A:
	if uint32(l2+-1) < 3 {
		goto e
	}
	d = b + 96 + E<<2
	e = E
C:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if aN == 0 {
		j = e
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aO != 0 {
		goto D
	}
	j = e + 1
	goto a
s:
	aK = m.G1
	aL = Fn278(m, l3, G, b+64, b+96, l2, l, aK+102489)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto r
k:
	if l2 != 4 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aF = m.G1
	aG = Fn278(m, l3, G, b+64, b+96, l2, l, aF+102489)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto r
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto m
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto n
D:
	aP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aP == 0 {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aQ == 0 {
		goto w
	}
	V = 4
	W = e + V
	if W != V {
		d = d + 16
		e = W
		goto C
	}
	goto e
x:
	aU = m.Env.PyObject_SetAttr(m, c, X, h)
	a = m.M
	Z = aU
	goto y
z:
	aV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[4])))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	if ac == 0 {
		goto M
	}
	aX = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, c, ab, g)
	a = m.M
	ad = aX
N:
	if 0 <= ad {
		goto O
	}
	F = 85
	goto o
M:
	aY = m.Env.PyObject_SetAttr(m, c, ab, g)
	a = m.M
	ad = aY
	goto N
O:
	aZ = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[5])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if af == 0 {
		goto P
	}
	a1 = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, c, ae, f)
	a = m.M
	ag = a1
Q:
	if 0 <= ag {
		goto R
	}
	F = 86
	goto o
P:
	a2 = m.Env.PyObject_SetAttr(m, c, ae, f)
	a = m.M
	ag = a2
	goto Q
R:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		i = ah
		goto p
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	i = aj
	goto p
}
func Fn1574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ax, b, ay, u, v, C, w, az, aA, f, q, aB, aC, aD, r int32
	var D, c, E, F, G, aE, x, aF, j, H, s, aG, aH, aI, I, J int32
	var K, aJ, aK, aL, L, e, aM, N, aN, O, aO, aP, d, P, Q, aQ int32
	var R, aR, aS, aT, S, y, aU, aV, k, T, U, aW, aX, z, A, V int32
	var W, X, Y, l, i, Z, aa, aY, n, ab, ac, ad, ae, af, ag, aZ int32
	var a0, ah, ai, aj, ak, al, am, g, h, an, ao, ap, aq, ar, as, at int32
	var o, t, au, av, aw, p int32
	var a1 int64
	_, _, _ = aD, aI, aT
	B = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	ay = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a1
	if l3 == B {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s + 43330
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + 122975
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+122397, b+16)
	a = m.M
a:
	aw = m.G1
	Fn1370(m, aw+43288, 611, aw+2711)
	a = m.M
	p = 0
c:
	m.G0 = b + 96
	return p
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = o
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		p = o
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = o
	goto c
b:
	at = m.G1
	Fn1370(m, at+43288, 612, at+2711)
	a = m.M
	o = 0
	goto l
d:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto m
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if h == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	if g == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	am = 0
	g = am
	h = am
	goto d
g:
	aM = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[9])))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if O == 0 {
		goto w
	}
	aO = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	d = aO
x:
	if d != 0 {
		goto y
	}
	g = 0
	h = e
	goto d
z:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto A
	}
	aJ = m.G11
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_GivenExceptionMatches(m, K, aK)
	a = m.M
	if aL == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	L = Fn1373(m, x)
	a = m.M
	if L == 0 {
		goto f
	}
	e = L
	goto g
B:
	if f == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
C:
	G = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	x = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[8])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aE, x, aF)
	a = m.M
	if j == 0 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < H {
		e = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 1
	e = j
	goto g
j:
	if l2 != 1 {
		goto v
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	c = r
	goto h
k:
	w = 0
	az = m.G1
	aA = Fn1495(m, l3, l1+l2<<2, b+80, w, b+76, l2, u, az+43330, w)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA < w {
		goto B
	}
	if l2 != 0 {
		c = f
		goto h
	}
	if f != 0 {
		c = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 43330
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 122975
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, q+122397, b+48)
	a = m.M
	goto a
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
w:
	aP = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	d = aP
	goto x
y:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if aQ == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = R + 43336
		aR = m.G15
		aS = *(*int32)(unsafe.Add(a, uint32(aR)))
		aT = m.Env.PyErr_Format(m, aS, R+76502, b)
		a = m.M
		g = d
		h = 0
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
F:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	k = m.Env.PyObject_VectorcallMethod(m, aV, b+80, int32(-2147483647), y)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if k == 0 {
		g = d
		h = y
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G43
	if aW == aX {
		goto G
	}
	l = d
	i = 0
	Z = b + 84
	aa = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	aY = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	n = Fn1362(m, l, Z, aa)
	a = m.M
	if i == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, a0, b+80, int32(-2147483646), int32(0))
	a = m.M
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
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if ah != 0 {
		o = ah
		goto l
	}
	goto b
G:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto t
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	l = z
	i = A
	Z = b + 80
	aa = 3
	goto H
}
func Fn2137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, aG, b, L, aH, aI, N, aJ, aK, aL, aM, e, aN, h, O, aO int32
	var x, aP, P, f, aQ, aR, aS, aT, aU, t, Q, R, aV, k, y, S int32
	var z, T, U, V, W, l, X, A, B, C, aW, aX, D, Y, aY, aZ int32
	var n, Z, a0, a1, o, aa, u, ab, ac, a2, E, a3, p, ad, ae, a4 int32
	var a5, a6, af, g, a7, a8, F, G, ag, ah, ai, aj, ak, q, i, al int32
	var am, d, an, ao, ap, aq, H, ar, a9, ba, bb, r, as, I, at, au int32
	var av, aw, ax, ay, v, az, aA, aB, bc, bd, w, be, bf, s, J, aC int32
	var aD, c, bg, aE, bh, aF int32
	var j float64
	K = 0
	aG = m.G0
	b = aG - 16
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aH {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aF = K
	}
v:
	m.G0 = b + 16
	return aF
k:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aF = bh
	goto v
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2035(m, l0)
	a = m.M
	goto k
a:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bg == 0 {
		goto d
	}
	aE = m.G1
	Fn2140(m)
	a = m.M
	Fn2018(m, aE+44053, c, aE+2120)
	a = m.M
	goto d
c:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	w = 97
	be = m.G25
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	s = Fn2021(m, bf, b+8, -2147483647)
	a = m.M
	if s == aB {
		c = w
		goto a
	}
	J = 0
	Fn2055(m, s, J, J, J)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		c = w
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		c = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = w
	goto a
b:
	ac = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[13])))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[14])))
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a2, E, a3)
	a = m.M
	if p == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		g = p
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	g = p
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a8 = m.G43
	if a7 == a8 {
		goto x
	}
	ak = b + 8
	q = g
	i = 0
	al = -2147483648
y:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	d = Fn2021(m, q, ak, al)
	a = m.M
	if i == am {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	H = 99
	if d == 0 {
		c = H
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	r = m.Env.PyObject_VectorcallMethod(m, bb, b+4, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto h
	}
	I = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		au = I
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto h
	}
	au = at
A:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if r == 0 {
		c = H
		goto a
	}
	aw = Fn2139(m, l0, r, b+12)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if aw == 1 {
		goto B
	}
	if aw != 0 {
		c = H
		goto a
	}
	goto d
o:
	if ab == 0 {
		goto c
	}
	goto b
e:
	ab = int32(uint32(u^-1) >> 31)
	goto o
i:
	if o == 0 {
		goto b
	}
	if k&2 != 0 {
		goto C
	}
	aa = o
D:
	u = aa
	goto e
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = a0 - a1
	goto i
u:
	if l2 != 0 {
		goto F
	}
	c = 99
	goto a
t:
	aI = m.G5
	if l2 == aI {
		goto G
	}
	N = 88
	if l2 == 0 {
		c = N
		goto a
	}
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+77816)
	a = m.M
	c = N
	goto a
G:
	aM = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[16])))
	aN = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if e == aN {
		goto p
	}
	if h == e {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = m.G35
	if O != aO {
		goto H
	}
	j = *(*float64)(unsafe.Add(a, uint32(h)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(x) {
		goto I
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if base.F64_ge(j, base.F64_convert_i32_s(aP*(1-x&3))) != 0 {
		goto b
	}
	goto c
f:
	if 0 <= n {
		ab = n
		goto o
	}
	c = 96
	goto a
p:
	aY = m.Env.PyObject_RichCompare(m, h, e, int32(5))
	a = m.M
	aZ = Fn2015(m, aY)
	a = m.M
	n = aZ
	goto f
H:
	aV = m.G36
	if O != aV {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if k != y {
		goto J
	}
	l = int32(uint32(k) >> 3)
K:
	if l == 0 {
		goto b
	}
	if l == 1 {
		goto E
	}
	X = l<<2 + 8
	A = h + X
	B = l
	C = e + X
L:
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	D = aW - aX
	if uint32(B) < 2 {
		o = D
		goto i
	}
	Y = -4
	if D == 0 {
		A = A + Y
		B = B + -1
		C = C + Y
		goto L
	}
	o = D
	goto i
I:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto M
	}
	if base.F64_ge(j, float64(0)) == 0 {
		goto c
	}
	goto b
M:
	P = x & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto N
	}
	if 1 < uint32(P) {
		goto b
	}
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		goto c
	}
O:
	f = m.Env.PyObject_RichCompare(m, h, e, int32(5))
	a = m.M
	if f != 0 {
		goto P
	}
	c = 96
	goto a
N:
	if P == 0 {
		goto c
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto O
P:
	aQ = m.G31
	if f == aQ {
		goto q
	}
	aR = m.G30
	if f == aR {
		goto q
	}
	aS = m.G5
	if f != aS {
		goto Q
	}
q:
	aT = m.G31
	t = base.B2i32(f == aT)
R:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		n = t
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		n = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = t
	goto f
Q:
	aU = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	t = aU
	goto R
J:
	S = 3
	z = k & S
	T = y & S
	if !(uint32(z) <= uint32(T)) {
		u = -1
		goto e
	}
	if !(uint32(T) <= uint32(z)) {
		u = 1
		goto e
	}
	U = 3
	V = int32(uint32(k) >> (uint(U) % 32))
	W = (V - int32(uint32(y)>>(uint(U)%32))) * (1 - z)
	if W != 0 {
		u = W
		goto e
	}
	l = V
	goto K
F:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto d
C:
	aa = 0 - o
	goto D
w:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto r
	}
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, ae, a5)
	a = m.M
	if a6 != 0 {
		goto T
	}
	c = 99
	goto a
r:
	af = Fn2025(m, E)
	a = m.M
	if af != 0 {
		g = af
		goto l
	}
	c = 99
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
x:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
U:
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ah + 1
V:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ak = b + 4
	q = F
	i = G
	al = 1
	goto y
B:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
}
func Fn2282(m *base.Module) int32 {
	a := m.M
	var ao, b, v, ap, w, x, aq, y, g, ar, z, h, as, at, A, B int32
	var au, C, i, av, aw, D, E, ax, F, j, ay, az, G, k, aA, aB int32
	var H, I, aC, J, K, L, l, aD, aE, N, O, aF, P, Q, aG, R int32
	var aH, aI, S, d, T, c, aJ, U, e, aK, n, aL, aM, V, W, aN int32
	var X, o, aO, Y, p, aP, aQ, Z, q, aR, aS, aa, ab, ac, aT, ad int32
	var r, ae, f, aU, af, s, t, aV, aW, ag, ah, ai, aX, aY, aj, aZ int32
	var ak, a0, al, u, a1, am, an int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int64
	ao = m.G0
	b = ao - 32
	m.G0 = b
	v = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27]))) = C
	if C == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	D = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31]))) = F
	if F == 0 {
		goto a
	}
	j = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[39]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[41]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[45]))) = R
	if R == 0 {
		goto a
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = m.G1
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[46]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b))) = a6
	T = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = T
	if T == 0 {
		goto a
	}
	c = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	U = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = U
	if U == 0 {
		goto a
	}
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	aK = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	n = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	V = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[59]))) = X
	if X == 0 {
		goto a
	}
	o = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	ba = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ba
	Y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62]))) = Y
	if Y == 0 {
		goto a
	}
	p = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64]))) = Z
	if Z == 0 {
		goto a
	}
	q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[66]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	ad = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68]))) = ad
	if ad == 0 {
		goto a
	}
	r = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bc
	ae = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71]))) = ae
	if ae == 0 {
		goto a
	}
	f = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	bd = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b))) = be
	af = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = af
	if af == 0 {
		goto a
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	ag = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[76]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	ai = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[78]))) = ai
	if ai == 0 {
		goto a
	}
	aX = m.G30
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	aY = m.G1
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[79]))) = aj
	if aj == 0 {
		goto a
	}
	aZ = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	ak = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	al = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[81]))) = al
	if al == 0 {
		goto a
	}
	u = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	bg = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bg
	am = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[84]))) = am
	if am != 0 {
		an = 0
		goto b
	}
a:
	an = -1
b:
	m.G0 = b + 32
	return an
}
func Fn2948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aL, b, aM, D, E, O, aN, aO, i, r, aP, aQ, aR, s, P int32
	var l, Q, t, R, aS, S, T, n, aT, u, aU, aV, aW, U, V, F int32
	var aX, W, X, Y, Z, aa, ab, c, ac, aY, v, aZ, ad, a0, ae, a1 int32
	var a2, e, G, af, a3, ag, a4, ah, a5, a6, f, ai, aj, ak, w, al int32
	var a7, am, an, j, a8, a9, ao, ap, aq, ar, g, as, at, ba, o, bb int32
	var bc, bd, be, bf, d, au, av, aw, ax, bg, bh, ay, p, az, aA, aB int32
	var aC, aD, aE, bi, x, H, aF, y, z, A, I, J, K, L, aG, k int32
	var h, aH, aI, B, aJ, aK, q int32
	var bj, C int64
	_, _, _, _ = aR, aT, aW, a8
	N = 0
	aL = m.G0
	b = aL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	aM = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 20738
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+122397, b)
	a = m.M
a:
	ab = m.G1
	Fn2373(m, ab+20713, 444, ab+2228)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
b:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		q = h
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		q = h
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		q = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	q = h
	goto c
e:
	Fn2278(m, J)
	a = m.M
	Fn2278(m, K)
	a = m.M
	aG = m.G1
	Fn2373(m, aG+20713, L, aG+2228)
	a = m.M
	k = I
	h = 0
	goto b
d:
	I = y
	J = z
	K = 0
	L = A
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		v = l
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aY
u:
	aZ = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[88])))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ae == 0 {
		goto v
	}
	a1 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, v, ad)
	a = m.M
	e = a1
w:
	G = 446
	if e != 0 {
		goto x
	}
	af = 0
	I = c
	J = af
	K = af
	L = G
	goto e
l:
	F = 0
	aX = *(*int32)(unsafe.Add(a, uint32(t)+152))
	W = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, t, F)
	a = m.M
	if W != 0 {
		c = W
		goto k
	}
	X = 444
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		y = Y
		z = F
		A = X
		goto d
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	y = aa
	z = F
	A = X
	goto d
y:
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
f:
	Q = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[86])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[87])))
	if R < 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aS != 12 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[87]))) = T
	n = *(*int32)(unsafe.Add(a, uint32(S+905908+T<<2)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	aT = m.Env.PyObject_Init(m, n, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
	goto k
h:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = P + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	l = s
	goto f
i:
	aN = m.G1
	aO = Fn2868(m, l3, l1+l2<<2, b+64, b+76, l2, D, aN+20738)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aO < 0 {
		goto y
	}
	if l2 != 0 {
		l = i
		goto f
	}
	if i != 0 {
		l = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 20738
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122975
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+122397, b+32)
	a = m.M
	goto a
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto i
v:
	a2 = m.Env.PyObject_GetAttr(m, v, ad)
	a = m.M
	e = a2
	goto w
x:
	a3 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[89])))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if ah == 0 {
		goto B
	}
	a5 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, e, ag)
	a = m.M
	f = a5
C:
	if f == 0 {
		y = c
		z = e
		A = G
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto m
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ak = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[91])))
	if al < 1 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a7 != 32 {
		goto n
	}
	am = m.G1
	an = al + -1
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[91]))) = an
	j = *(*int32)(unsafe.Add(a, uint32(am+905908+an<<2)+uint32(_consts[98])))
	C = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(j))) = C
	a8 = m.Env.PyObject_Init(m, j, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	g = j
D:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
E:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
F:
	ba = m.G2
	o = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	be = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	bf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	d = Fn2885(m, bb, ba+1388, bc, g, bd, be, bf)
	a = m.M
	if d == 0 {
		p = g
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		goto o
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = m.G21
	if bg != bh {
		goto G
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay <= 1073741823 {
		goto H
	}
	k = c
	h = d
	goto b
B:
	a6 = m.Env.PyObject_GetAttr(m, e, ag)
	a = m.M
	f = a6
	goto C
q:
	if 1073741823 < H {
		k = c
		h = x
		goto b
	}
	aF = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		k = c
		h = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = c
	h = x
	goto b
G:
	aE = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if aE == 0 {
		y = c
		z = d
		A = G
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aE
	H = bi
	goto q
H:
	aD = ay + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	x = d
	H = aD
	goto q
g:
	az = 446
	aA = m.G1
	Fn2373(m, aA+32249, az, aA+2228)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	I = c
	J = 0
	K = f
	L = az
	goto e
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+152))
	ao = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if ao != 0 {
		g = ao
		goto D
	}
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		p = ap
		goto g
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	p = ar
	goto g
}
func Fn3043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aM, b, J, y, z, K, A, L, B, N, aN, aO, O, aP, P int32
	var aQ, Q, C, R, aR, S, aS, T, D, aT, n, aU, aV, aW, o, U int32
	var V, p, W, X, q, Y, E, F, G, Z, aX, aa, aY, ab, H, aZ int32
	var ac, a0, ad, e, f, ae, r, I, af, a1, ag, ah, g, a2, h, a3 int32
	var ai, aj, ak, a4, a5, a6, s, al, am, t, an, ao, ap, a7, aq, ar int32
	var as, at, c, au, av, aw, a8, i, a9, ba, bb, bc, bd, u, ax, ay int32
	var j, az, aA, aB, aC, aD, aE, d, v, aF, aG, w, aH, aI, x, aJ int32
	var aK, k int32
	var be, bf, aL int64
	_, _, _, _ = aW, a2, a3, a6
	l = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == l {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5520
	a3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	ai = h + 6181
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto x
	}
	aj = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto z
	}
	ak = h + 30144
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, h+122397, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn2373(m, ap+5495, 849, ap+2228)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		k = d
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		k = d
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = d
	goto c
o:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = aE
	goto a
j:
	az = m.G1
	Fn2373(m, az+5495, 849, az+2228)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		d = 0
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	aC = 0
	if aB != 0 {
		d = aC
		goto a
	}
	aD = j
	aE = aC
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
D:
	a8 = m.G2
	i = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	u = Fn2885(m, a9, a8+1425, ba, c, bb, bc, bd)
	a = m.M
	if u == 0 {
		j = c
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = u
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		aD = c
		aE = u
		goto o
	}
	d = u
	goto a
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	aq = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if aq != 0 {
		c = aq
		goto p
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto j
d:
	ae = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[101])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[102])))
	if af < 1 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a1 != 20 {
		goto q
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[102]))) = ah
	g = *(*int32)(unsafe.Add(a, uint32(ag+905908+ah<<2)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(g))) = aL
	a2 = m.Env.PyObject_Init(m, g, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto p
k:
	switch l2 + -1 {
	case 0:
		E = 0
		F = l
		goto r
	case 1:
		X = l
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	aN = m.G1
	aO = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, y, aN+5520)
	a = m.M
	if aO < 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O != 0 {
		C = O
		goto F
	}
	aP = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < P {
		goto G
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P + 1
G:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	C = Q
F:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R != 0 {
		D = R
		goto H
	}
	aR = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < S {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = S + 1
I:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	D = T
H:
	if l2 != 0 {
		e = C
		f = D
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT != 0 {
		e = C
		f = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 5520
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122975
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, n+122397, b+32)
	a = m.M
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if E != 0 {
		H = E
		goto N
	}
	aX = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aa {
		goto O
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa + 1
O:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	H = ab
N:
	if F != 0 {
		e = H
		f = F
		goto d
	}
	aZ = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ac {
		goto P
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = ac + 1
P:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	e = H
	f = ad
	goto d
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	E = q
	F = X
	goto r
E:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	X = p
	goto s
v:
	ai = h + 7131
	goto w
x:
	aj = 1
	goto y
z:
	ak = h + 122975
	goto A
}
func Fn3066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aM, b, L, A, B, N, C, O, D, P, aN, aO, Q, aP, n int32
	var R, E, S, aQ, T, aR, U, F, aS, o, aT, aU, aV, p, V, W int32
	var q, X, Y, r, Z, G, H, I, aa, aW, s, ab, J, aX, ac, aY int32
	var ad, e, f, ae, t, K, af, aZ, ag, ah, g, a0, h, a1, ai, aj int32
	var ak, a2, a3, a4, u, al, am, v, an, ao, ap, a5, aq, ar, as, at int32
	var c, au, av, aw, a6, i, a7, a8, a9, ba, bb, w, ax, ay, j, az int32
	var aA, aB, aC, aD, aE, d, x, aF, aG, y, aH, aI, z, aJ, aK, k int32
	var bc, bd, aL int64
	_, _, _, _ = aV, a0, a1, a4
	l = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == l {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 60566
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	ai = h + 6181
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto x
	}
	aj = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto z
	}
	ak = h + 30144
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+122397, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ap = m.G1
	Fn2373(m, ap+60541, 964, ap+2228)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		k = d
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		k = d
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = d
	goto c
o:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = aE
	goto a
j:
	az = m.G1
	Fn2373(m, az+60541, 964, az+2228)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		d = 0
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	aC = 0
	if aB != 0 {
		d = aC
		goto a
	}
	aD = j
	aE = aC
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
D:
	a6 = m.G2
	i = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	w = Fn2885(m, a7, a6+1434, a8, c, a9, ba, bb)
	a = m.M
	if w == 0 {
		j = c
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = w
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		aD = c
		aE = w
		goto o
	}
	d = w
	goto a
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	aq = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if aq != 0 {
		c = aq
		goto p
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto j
d:
	ae = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[110])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[111])))
	if af < 1 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 20 {
		goto q
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[111]))) = ah
	g = *(*int32)(unsafe.Add(a, uint32(ag+905908+ah<<2)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(g))) = aL
	a0 = m.Env.PyObject_Init(m, g, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto p
k:
	switch l2 + -1 {
	case 0:
		G = 0
		H = l
		goto r
	case 1:
		Y = l
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
l:
	aN = m.G1
	aO = Fn2868(m, l3, l1+l2<<2, b+64, b+80, l2, A, aN+60566)
	a = m.M
	if aO < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		E = Q
		goto F
	}
	aP = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[80])))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	E = n
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		F = S
		goto H
	}
	aQ = m.G31
	T = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < T {
		goto I
	}
	aR = m.G31
	*(*int32)(unsafe.Add(a, uint32(aR))) = T + 1
I:
	U = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	F = U
H:
	if l2 != 0 {
		e = E
		f = F
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS != 0 {
		e = E
		f = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 60566
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122975
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, o+122397, b+32)
	a = m.M
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto m
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto n
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if G != 0 {
		J = G
		goto N
	}
	aW = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[80])))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	J = s
N:
	if H != 0 {
		e = J
		f = H
		goto d
	}
	aX = m.G31
	ac = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ac {
		goto P
	}
	aY = m.G31
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac + 1
P:
	ad = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	e = J
	f = ad
	goto d
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	G = r
	H = Y
	goto r
E:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	Y = q
	goto s
v:
	ai = h + 7131
	goto w
x:
	aj = 1
	goto y
z:
	ak = h + 122975
	goto A
}
func Fn3207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, C, aC, v, w, D, aD, aE, E, aF, F, aG, G, x, aH int32
	var l, aI, aJ, aK, n, H, I, y, J, aL, K, aM, L, o, N, c int32
	var aN, z, aO, i, O, p, aP, aQ, aR, q, P, Q, R, S, aS, aT int32
	var aU, T, d, aV, aW, A, B, U, V, W, X, g, j, Y, Z, aa int32
	var f, ab, ac, ad, ae, r, aX, af, aY, ag, aZ, a0, ah, s, ai, a1 int32
	var aj, a2, ak, a3, a4, a5, a6, al, a7, am, a8, an, a9, ba, bb, bc int32
	var ao, bd, ap, be, aq, bf, bg, ar, as, at, au, av, e, aw, h, t int32
	var ax, ay, u, az, aA, k int32
	var bh int64
	_, _ = aK, aR
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	bh = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122975
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, p+122397, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = m.G1
	Fn3107(m, R+101734, 56, R+1859)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		k = h
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		k = h
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		k = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = h
	goto c
a:
	aw = m.G1
	Fn3107(m, aw+101734, e, aw+1859)
	a = m.M
	h = 0
	goto f
h:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = m.G43
	if aV == aW {
		goto s
	}
	g = 0
	j = d
	Y = b + 60
	Z = -2147483648
t:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	f = Fn3100(m, j, Y, Z)
	a = m.M
	if g == aa {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	r = 57
	if f == 0 {
		e = r
		goto a
	}
	aX = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[120])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+76))
	if ag == 0 {
		goto u
	}
	aZ = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, f)
	a = m.M
	ah = aZ
v:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah < 0 {
		goto w
	}
	if 1073741823 < s {
		goto n
	}
	ai = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a1 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[121])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if ak == 0 {
		goto x
	}
	a3 = m.G5
	a4 = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, a3)
	a = m.M
	al = a4
y:
	if 0 <= al {
		goto z
	}
	e = 58
	goto a
A:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto o
	}
	aS = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, S, aT)
	a = m.M
	if aU != 0 {
		goto B
	}
	e = 57
	goto a
j:
	N = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[118])))
	z = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[119])))
	aO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aN, z, aO)
	a = m.M
	if i == 0 {
		goto A
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		d = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
	d = i
	goto h
k:
	if l2 != 1 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aL = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < K {
		goto D
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = K + 1
D:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	o = L
	goto j
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
l:
	aD = m.G1
	aE = Fn3208(m, l3, l1+l2<<2, b+56, b+72, l2, v, aD+102489)
	a = m.M
	if aE < 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		x = E
		goto E
	}
	aF = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < F {
		goto F
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = F + 1
F:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	x = G
E:
	if l2 != 0 {
		o = x
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH != 0 {
		o = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122975
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, l+122397, b+32)
	a = m.M
	goto d
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto l
o:
	T = Fn3110(m, z)
	a = m.M
	if T != 0 {
		d = T
		goto h
	}
	e = 57
	goto a
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
s:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
H:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	g = B
	j = A
	Y = b + 56
	Z = 1
	goto t
u:
	a0 = m.Env.PyObject_SetAttr(m, c, af, f)
	a = m.M
	ah = a0
	goto v
w:
	if 1073741823 < s {
		e = r
		goto a
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = r
	goto a
x:
	a5 = m.G5
	a6 = m.Env.PyObject_SetAttr(m, c, aj, a5)
	a = m.M
	al = a6
	goto y
z:
	a7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[122])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(a8)+76))
	if an == 0 {
		goto J
	}
	a9 = m.G30
	ba = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, a9)
	a = m.M
	ao = ba
K:
	if 0 <= ao {
		goto L
	}
	e = 59
	goto a
J:
	bb = m.G30
	bc = m.Env.PyObject_SetAttr(m, c, am, bb)
	a = m.M
	ao = bc
	goto K
L:
	bd = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[123])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if aq == 0 {
		goto M
	}
	bf = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, o)
	a = m.M
	ar = bf
N:
	if 0 <= ar {
		goto O
	}
	e = 60
	goto a
M:
	bg = m.Env.PyObject_SetAttr(m, c, ap, o)
	a = m.M
	ar = bg
	goto N
O:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		h = as
		goto f
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	h = au
	goto f
}
func Fn3220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, ap, c, aq, ar, as, y, at, au, av, aw, z, p, ax, A, ay int32
	var az, g, q, B, C, aA, aB, b, D, r, E, F, G, aC, s, aD int32
	var aE, aF, aG, aH, aI, H, I, aJ, J, K, L, N, aK, aL, aM, aN int32
	var O, aO, aP, j, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, f, a3, t, a4, a5, a6, a7, a8, u, P, Q, a9, ba, bb, bc int32
	var bd, be, v, R, S, d, bf, T, bg, bh, bi, bj, bk, bl, U, V int32
	var bm, W, X, i, Y, Z, bn, aa, bo, ab, ac, bp, bq, k, ad, ae int32
	var l, n, e, af, ag, w, ah, ai, aj, ak, br, o, al, am, h, bs int32
	var an, bt, ao int32
	_, _ = a2, a8
	x = 0
	ap = m.G0
	c = ap - 32
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ar {
	case 0:
		goto r
	case 1:
		goto s
	default:
		ao = x
	}
t:
	m.G0 = c + 32
	return ao
j:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = bt
	goto t
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3120(m, l0)
	a = m.M
	goto j
b:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bs == 0 {
		goto c
	}
	an = m.G1
	Fn3223(m)
	a = m.M
	Fn3107(m, an+14236, h, an+1859)
	a = m.M
	goto c
u:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto j
d:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		goto c
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ak + 1
	goto c
a:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
k:
	if e == 1 {
		goto u
	}
	if e != 0 {
		h = q
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ai
	if ai != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = l
	goto a
h:
	bf = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[125])))
	if T != bg {
		goto v
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bh == 0 {
		goto w
	}
	bi = m.G1
	bj = m.G6
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	m.Env.PyErr_SetString(m, bk, bi+3531)
	a = m.M
	i = -1
l:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		e = i
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		l = i
		n = d
		goto e
	}
	e = i
	goto a
f:
	if f != 0 {
		goto x
	}
	Fn3222(m, b)
	a = m.M
	e = -1
	goto a
s:
	if l2 != 0 {
		goto d
	}
	h = 84
	goto b
r:
	as = m.G5
	if l2 == as {
		goto y
	}
	y = 78
	if l2 == 0 {
		h = y
		goto b
	}
	at = m.G1
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	m.Env.PyErr_SetString(m, av, at+77816)
	a = m.M
	h = y
	goto b
y:
	aw = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[120])))
	p = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if A == 0 {
		goto z
	}
	ay = m.T0[A].(func(*base.Module, int32, int32) int32)(m, p, z)
	a = m.M
	g = ay
A:
	q = 84
	if g == 0 {
		h = q
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
B:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	b = m.Env.PyObject_VectorcallMethod(m, aB, c+20, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto i
	}
	r = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		F = r
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto i
	}
	F = E
C:
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if b == 0 {
		h = q
		goto b
	}
	aC = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[125])))
	if s != aD {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aE == 0 {
		goto E
	}
	aF = m.G1
	aG = m.G6
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.Env.PyErr_SetString(m, aH, aF+3531)
	a = m.M
	e = -1
	goto a
z:
	az = m.Env.PyObject_GetAttr(m, p, z)
	a = m.M
	g = az
	goto A
D:
	L = *(*int32)(unsafe.Add(a, uint32(s)+40))
	if L == 0 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto m
	}
	aK = m.T0[N].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	f = aK
	goto f
E:
	aI = m.G5
	H = Fn3125(m, b, aI, c+28)
	a = m.M
	if H != 1 {
		e = H
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	if J == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if K == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	e = 1
	goto a
m:
	aL = m.G64
	if s != aL {
		goto o
	}
	aM = m.Env.PyGen_GetCode(m, b)
	a = m.M
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+25)))
	if aN&1 == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= O {
		d = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 1
	d = b
	goto h
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[126])))
	j = m.Env.PyObject_VectorcallMethod(m, aP, c+20, int32(-2147483647), int32(0))
	a = m.M
	if j != 0 {
		f = j
		goto f
	}
	aQ = m.G4
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_ExceptionMatches(m, aR)
	a = m.M
	if aS == 0 {
		f = j
		goto f
	}
	aT = m.G1
	aU = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[126])))
	aW = m.Env.PyObject_HasAttr(m, b, aV)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, aU)
	a = m.M
	if aW != 0 {
		f = j
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aY
	aZ = m.G1
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, aZ+50473, c+16)
	a = m.M
	e = -1
	goto a
x:
	a3 = m.Env.PyIter_Check(m, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a3 != 0 {
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	a5 = m.G1
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+122707, c)
	a = m.M
	u = -1
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		e = u
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q == 0 {
		l = u
		n = f
		goto e
	}
	e = u
	goto a
G:
	a9 = m.G65
	ba = m.G1
	if t == a9 {
		goto H
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[125])))
	if t != bb {
		d = f
		goto h
	}
H:
	bc = m.G1
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+77943)
	a = m.M
	v = -1
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		e = v
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S == 0 {
		l = v
		n = f
		goto e
	}
	e = v
	goto a
v:
	bn = *(*int32)(unsafe.Add(a, uint32(T)+112))
	aa = m.T0[bn].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aa
	if aa == 0 {
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bo)+40))
	if ab == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if ac == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ac
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
w:
	bl = m.G5
	U = Fn3125(m, d, bl, c+28)
	a = m.M
	if U != 1 {
		i = U
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
J:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bm)+40))
	if W == 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if X == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = X
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	i = 1
	goto l
I:
	bp = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = Fn3140(m, bp, c+28)
	a = m.M
	if bq != 0 {
		goto K
	}
	k = 0
L:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		e = k
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		e = k
		goto a
	}
	l = k
	n = d
	goto e
K:
	k = -1
	goto L
}
func Fn3225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, aC, b, aD, w, x, C, aE, aF, i, s, aG, aH, aI, t, D int32
	var c, aJ, E, aK, F, aL, u, aM, aN, aO, G, H, aP, e, k, I int32
	var aQ, y, aR, l, J, K, aS, aT, aU, L, f, aV, N, aW, O, aX int32
	var aY, g, P, Q, aZ, R, a0, S, a1, a2, j, T, U, V, W, X int32
	var Y, a3, Z, a4, aa, a5, a6, a7, a8, ab, a9, ac, ba, ad, bb, bc int32
	var d, ae, af, ag, bd, be, v, ah, z, ai, aj, ak, al, am, an, ao int32
	var ap, aq, n, o, ar, as, at, au, av, aw, h, ax, A, ay, p, q int32
	var az, aA, aB, r int32
	var bf int64
	_, _ = aI, aO
	B = 0
	aC = m.G0
	b = aC - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	aD = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == B {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 55850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+122397, b)
	a = m.M
b:
	aB = m.G1
	Fn3107(m, aB+55783, 86, aB+1859)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
j:
	k = 91
	if e == 0 {
		h = k
		goto a
	}
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[118])))
	y = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[129])))
	aR = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, y, aR)
	a = m.M
	if l == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		f = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	f = l
k:
	aV = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[130])))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if O == 0 {
		goto w
	}
	aX = m.T0[O].(func(*base.Module, int32, int32) int32)(m, f, N)
	a = m.M
	g = aX
x:
	if g == 0 {
		aq = f
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aZ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[131])))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if S == 0 {
		goto y
	}
	a1 = m.T0[S].(func(*base.Module, int32, int32) int32)(m, g, R)
	a = m.M
	j = a1
z:
	if j != 0 {
		goto A
	}
	n = g
	o = 0
B:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if o == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	if n == 0 {
		h = k
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		h = k
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	h = k
a:
	ax = m.G1
	Fn3107(m, ax+55783, h, ax+1859)
	a = m.M
	A = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ay == A {
		r = A
		goto c
	}
	p = A
	q = ay
o:
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		r = p
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		r = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = p
	goto c
C:
	aP = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	e = aP
	goto j
D:
	if i == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	aJ = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[128])))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if F == 0 {
		goto C
	}
	aL = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	e = aL
	goto j
h:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	c = t
	goto f
i:
	aE = m.G1
	aF = Fn3208(m, l3, l1+l2<<2, b+56, b+52, l2, w, aE+55850)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aF < 0 {
		goto D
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 55850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, s+122397, b+32)
	a = m.M
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto i
l:
	n = 0
	o = aq
	goto B
p:
	aq = 0
	goto l
v:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto G
	}
	aS = m.G11
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	L = Fn3110(m, y)
	a = m.M
	if L == 0 {
		goto p
	}
	f = L
	goto k
w:
	aY = m.Env.PyObject_GetAttr(m, f, N)
	a = m.M
	g = aY
	goto x
y:
	a2 = m.Env.PyObject_GetAttr(m, g, R)
	a = m.M
	j = a2
	goto z
A:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto q
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto s
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if e != j {
		goto d
	}
	a3 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[122])))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	if aa == 0 {
		goto H
	}
	a5 = m.G31
	a6 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, a5)
	a = m.M
	ab = a6
I:
	if 0 <= ab {
		goto J
	}
	h = 92
	goto a
d:
	an = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		p = an
		q = c
		goto o
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	p = ap
	q = c
	goto o
H:
	a7 = m.G31
	a8 = m.Env.PyObject_SetAttr(m, c, Z, a7)
	a = m.M
	ab = a8
	goto I
J:
	a9 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[120])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ad == 0 {
		goto K
	}
	bb = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	d = bb
L:
	ae = 93
	if d == 0 {
		h = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = af + 1
M:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	v = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483647), ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	z = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		aj = z
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai
N:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	if v == 0 {
		h = ae
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
K:
	bc = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	d = bc
	goto L
}
func Fn3541(m *base.Module, l0 int32) {
	a := m.M
	var aJ, aK, aL, aM, aN, aO, aP, b, E, F, c, G, H, d, I, J int32
	var e, K, L, f, N, O, g, P, Q, h, R, S, i, T, U, j int32
	var V, W, k, X, Y, l, Z, aa, n, ab, ac, o, ad, ae, p, af int32
	var ag, q, ah, ai, r, aj, ak, s, al, am, t, an, ao, u, ap, aq int32
	var v, ar, as, w, at, au, x, av, aw, y, ax, ay, z, az, aA, A int32
	var aB, aC, B, aD, aE, C, aF, aG, aQ, aH, D, aR, aI, aS int32
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+196))
	if aK == 0 {
		goto a
	}
	aL = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aL != 0 {
		goto a
	}
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+24))
	if aO != aM+2072 {
		goto a
	}
	aP = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aP != 0 {
		goto C
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto i
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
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
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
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
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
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
	av = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	if aw != 0 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	aQ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[133])))
	if 7 < D {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if aR != 124 {
		goto D
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[133]))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(aI+914116+D<<2+2168))) = l0
	return
C:
	return
D:
	aS = *(*int32)(unsafe.Add(a, uint32(aH)+160))
	m.T0[aS].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto C
}
func Fn3677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a2, e, a3, i, j, K, a4, a5, a6, L, a7, a8, N, O, s, a9 int32
	var P, b, x, Q, f, ba, bb, R, bc, y, S, z, T, U, A, B int32
	var V, W, bd, be, bf, X, Y, Z, aa, ab, k, ac, c, ad, ae, bg int32
	var bh, C, af, ag, ah, D, ai, aj, bi, bj, bk, t, ak, al, am, an int32
	var ao, bl, bm, bn, ap, aq, u, ar, as, v, at, au, av, bo, E, bp int32
	var l, aw, ax, bq, br, bs, ay, d, bt, az, bu, aA, bv, bw, g, aB int32
	var aC, aD, bx, aE, aF, aG, aH, by, aI, bz, aJ, bA, aK, bB, bC, aL int32
	var aM, n, aN, aO, aP, F, G, H, I, o, p, w, q, r, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, J, bD, a0, h, a1 int32
	_, _ = a6, bn
	a2 = m.G0
	e = a2 - 32
	m.G0 = e
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a3 != 0 {
		a1 = 0
		goto y
	}
	if l2 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j != 0 {
		goto z
	}
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 115550
	a4 = m.G27
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, K+10998, e)
	a = m.M
a:
	J = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bD == J {
		h = J
		goto b
	}
	a0 = m.G1
	Fn3644(m)
	a = m.M
	Fn3437(m, a0+33230, 397, a0+976)
	a = m.M
	h = J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3450(m, l0)
	a = m.M
	a1 = h
y:
	m.G0 = e + 32
	return a1
z:
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = m.G20
	if L == a7 {
		goto A
	}
	a8 = m.G21
	if L != a8 {
		goto B
	}
A:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		O = 0
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	O = 0
C:
	b = j
	x = O
	Q = 0
D:
	f = Q
E:
	if x != 0 {
		goto F
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bb = m.G20
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ba != bb {
		goto G
	}
	if R <= f {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(bc+f<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S < 1073741824 {
		U = S
		A = y
		goto k
	}
	B = y
l:
	k = B
	ac = f + 1
H:
	c = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if c == 0 {
		aL = k
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto n
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+112))
	C = m.T0[bh].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if C == 0 {
		goto I
	}
	af = m.Env.PySequence_List(m, c)
	a = m.M
	if af != 0 {
		goto J
	}
	F = c
	G = 0
	H = b
	I = C
o:
	o = F
	p = G
	w = H
	q = 0
	r = I
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if p == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	if o == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if q == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
q:
	aP = 0
	F = aP
	G = aP
	H = aN
	I = aO
	goto o
c:
	aN = n
	aO = 0
	goto q
B:
	s = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if s == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	P = *(*int32)(unsafe.Add(a, uint32(a9)+112))
	if P == 0 {
		n = s
		goto c
	}
	b = s
	x = P
	Q = -1
	goto D
m:
	aM = 0
	F = aM
	G = aL
	H = b
	I = aM
	goto o
r:
	by = m.G31
	aI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aI {
		goto L
	}
	bz = m.G31
	*(*int32)(unsafe.Add(a, uint32(bz))) = aI + 1
L:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	bA = m.G31
	if 1073741823 < aJ {
		h = bA
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	bB = m.G31
	if aK != 0 {
		h = bB
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	bC = m.G31
	h = bC
	goto b
e:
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
	Z = m.G30
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto b
	}
	ab = m.G30
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto b
F:
	V = m.T0[x].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if V != 0 {
		k = V
		ac = f
		goto H
	}
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto e
	}
	bd = m.G22
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn3473(m, W, be)
	a = m.M
	if bf == 0 {
		n = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
	B = A
	goto l
G:
	if R <= f {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		B = z
		goto l
	}
	U = T
	A = z
	goto k
J:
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
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	if u == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	if v == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	av = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[134])))
	E = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[135])))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bo, E, bp)
	a = m.M
	if l == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		d = l
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
	d = l
u:
	bt = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[136])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if aA == 0 {
		goto N
	}
	bv = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	g = bv
O:
	if g == 0 {
		aL = d
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aD = 0
	bx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aE = Fn3656(m, bx, g)
	a = m.M
	if aD <= aE {
		goto P
	}
	aF = 0
	o = aF
	p = aF
	w = b
	q = g
	r = aD
	goto K
I:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto w
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(D)+88))
	if ai == 0 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto d
	}
	bi = m.G22
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = Fn3473(m, aj, bj)
	a = m.M
	if bk == 0 {
		n = b
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(D)+88))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(D)+88)) = ak
	if t == ak {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = an
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ao + 30144
	bl = m.G25
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, ao+59132, e+16)
	a = m.M
	aN = b
	aO = an
	goto q
M:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto Q
	}
	bq = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ax, br)
	a = m.M
	if bs == 0 {
		n = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ay = Fn3440(m, E)
	a = m.M
	if ay == 0 {
		n = b
		goto c
	}
	d = ay
	goto u
N:
	bw = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	g = bw
	goto O
P:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if aE == 0 {
		f = ac
		goto E
	}
	goto r
	goto r
}
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aF, b, N, l, O, y, P, z, Q, A, R, aG, aH, B, S int32
	var C, T, D, U, n, aI, aJ, aK, aL, aM, V, W, E, F, aN, G int32
	var H, f, g, aO, aP, aQ, aR, X, Y, o, I, J, K, Z, aS, aa int32
	var ab, c, aT, aU, ac, ad, ae, af, d, ag, ah, ai, aV, p, aW, aX int32
	var aj, aY, q, ak, al, i, am, an, ao, ap, aq, ar, e, r, as, at int32
	var s, au, av, t, aw, ax, j, u, aZ, a0, a1, v, ay, az, w, aA int32
	var aB, x, aC, aD, aE, k int32
	var a2, a3, h int64
	_, _, _ = aK, aT, a1
	L = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 17561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, n+122397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aE = m.G1
	Fn3437(m, aE+17540, 877, aE+976)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 17561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+122397, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[139])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[140])))
	if Z < 1 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aS != 48 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[140]))) = ab
	c = *(*int32)(unsafe.Add(a, uint32(aa+914116+ab<<2)+2456))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aT = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aV = m.G2
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[142])))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[143])))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	q = Fn3643(m, aW, aV+2111, aX, d, aj, aj, aY)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		e = q
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		aq = d
		ar = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		k = e
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		j = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aL = m.G1
	aM = Fn3632(m, l3, O, b+64, b+80, l2, l, aL+17561)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aG = m.G1
	aH = Fn3632(m, l3, O, b+64, b+80, l2, l, aG+17561)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	e = ar
	goto f
i:
	am = m.G1
	Fn3437(m, am+17540, 877, am+976)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		e = 0
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	ap = 0
	if ao != 0 {
		e = ap
		goto f
	}
	aq = i
	ar = ap
	goto p
o:
	aU = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		d = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn7334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, v, aF, j, I, w, J, x, K, y, L, z, N, aG, aH int32
	var A, O, B, P, C, Q, D, R, k, aI, aJ, aK, aL, aM, S, T int32
	var E, U, F, aN, V, W, G, e, f, aO, aP, aQ, aR, X, Y, aS int32
	var Z, d, aT, aa, aU, aV, c, ab, aW, aX, l, ac, H, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, g, am, an, n, ao, ap, o, aq, ar, p int32
	var as, at, h, q, aY, aZ, a0, r, au, av, s, aw, ax, t, ay, az int32
	var u, aA, aB, aC, i int32
	var aD, a1, a2 int64
	_, _ = aK, a0
	aE = m.G0
	b = aE - 112
	m.G0 = b
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	v = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	a1 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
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
		goto u
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30144
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, k+122397, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	aC = m.G1
	Fn7208(m, aC+97800, 124, aC+2326)
	a = m.M
	i = 0
d:
	m.G0 = b + 112
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 98082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30144
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, q+122397, b+32)
	a = m.M
	goto b
x:
	h = f + 2
	goto a
y:
	h = f + 3
	goto a
e:
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[148])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if aa == 0 {
		goto z
	}
	aU = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	c = aU
A:
	if c == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto i
	}
	H = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ae = H
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto p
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
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		g = ai
		goto r
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	g = ak
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		i = g
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		i = g
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = g
	goto d
t:
	S = 0
	T = (S - l2) & 3
	if T == S {
		G = l2
		goto D
	}
	E = b + 96 + l2<<2
	U = T
	F = l2
E:
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if aN == 0 {
		h = F
		goto a
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		E = E + 4
		U = W
		F = V
		goto E
	}
	G = V
D:
	if uint32(l2+-1) < 3 {
		goto e
	}
	e = b + 96 + G<<2
	f = G
F:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if aO == 0 {
		h = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aP != 0 {
		goto G
	}
	h = f + 1
	goto a
u:
	aL = m.G1
	aM = Fn7328(m, l3, I, b+64, b+96, l2, j, aL+98082)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto t
l:
	if l2 != 4 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	aG = m.G1
	aH = Fn7328(m, l3, I, b+64, b+96, l2, j, aG+98082)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto t
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto m
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto n
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto o
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aQ == 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aR == 0 {
		goto y
	}
	X = 4
	Y = f + X
	if Y != X {
		e = e + 16
		f = Y
		goto F
	}
	goto e
z:
	aV = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	c = aV
	goto A
p:
	al = m.G1
	Fn7208(m, al+97800, 130, al+2326)
	a = m.M
	g = 0
	goto r
}
func Fn7519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, n, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, o, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, g, h, aN, aO, aP, aQ, X, Y, p, I, J, K, Z, aR, aa int32
	var ab, c, aS, aT, ac, ad, ae, af, d, ag, ah, ai, aU, i, aV, aW int32
	var aX, aY, aZ, q, aj, ak, j, al, am, an, ao, ap, aq, e, r, ar int32
	var as, s, at, au, t, av, aw, k, u, a0, a1, a2, v, ax, ay, w int32
	var az, aA, x, aB, aC, aD, l int32
	var a3, a4, f int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 55468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+122397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aD = m.G1
	Fn7375(m, aD+55419, 125, aD+2571)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 55468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+122397, b+32)
	a = m.M
	goto b
u:
	k = h + 2
	goto a
v:
	k = h + 3
	goto a
w:
	k = l2 + F
	goto a
e:
	Y = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[152])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[153])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aR != 56 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[153]))) = ab
	c = *(*int32)(unsafe.Add(a, uint32(aa+941220+ab<<2)+912))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aS = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	q = Fn7497(m, aV, aU+4652, aW, d, aX, aY, aZ)
	a = m.M
	if q == 0 {
		j = d
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		e = q
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak == 0 {
		ap = d
		aq = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		l = e
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		l = e
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = e
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + H<<2
	h = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if aN == 0 {
		k = h
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aO != 0 {
		goto E
	}
	k = h + 1
	goto a
r:
	aK = m.G1
	aL = Fn7495(m, l3, O, b+64, b+80, l2, n, aK+55468)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn7495(m, l3, O, b+64, b+80, l2, n, aF+55468)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aQ == 0 {
		goto v
	}
	X = h + 4
	if X != 3 {
		g = g + 16
		h = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto f
i:
	al = m.G1
	Fn7375(m, al+55419, 125, al+2571)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		e = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto f
	}
	ap = j
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ac != 0 {
		d = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = af
	goto i
}
func Fn7688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aI, b, aJ, x, y, F, aK, aL, h, s, aM, aN, aO, t, G int32
	var g, aP, H, aQ, I, aR, u, aS, aT, aU, J, K, aV, c, L, aW int32
	var aX, aY, aZ, N, O, P, Q, R, a0, a1, k, z, S, T, U, V int32
	var a2, A, a3, l, W, X, a4, a5, a6, Y, Z, aa, ab, e, a7, ac int32
	var a8, ad, a9, ba, f, bb, bc, v, i, ae, af, ag, ah, bd, ai, B int32
	var be, aj, j, n, o, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, p, ay, az, aA, aB, aC, aD, C, D, d, aE, q, w int32
	var aF, aG, aH, r int32
	var bf int64
	_, _ = aO, aU
	E = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aJ = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == E {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 77050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+122397, b)
	a = m.M
b:
	aH = m.G1
	Fn7555(m, aH+76953, 145, aH+695)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
k:
	L = 155
	if c == 0 {
		d = L
		goto a
	}
	aW = m.G31
	if c == aW {
		goto l
	}
	aX = m.G30
	if c == aX {
		goto l
	}
	aY = m.G5
	if c != aY {
		goto w
	}
l:
	aZ = m.G31
	O = base.B2i32(c == aZ)
x:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if O == 0 {
		goto y
	}
	R = 156
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[164])))
	k = Fn7547(m, a1)
	a = m.M
	if k == 0 {
		d = R
		goto a
	}
	z = 0
	Fn7589(m, k, z, z, z)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		d = R
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	U = 156
	if T == 0 {
		C = k
		D = U
		goto d
	}
	d = U
a:
	aE = m.G1
	Fn7555(m, aE+76953, d, aE+695)
	a = m.M
	q = 0
z:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		r = q
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		r = q
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto c
A:
	aV = m.Env.PyObject_GetAttr(m, g, H)
	a = m.M
	c = aV
	goto k
B:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	aP = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[160])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if I == 0 {
		goto A
	}
	aR = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	c = aR
	goto k
i:
	if l2 != 1 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	g = t
	goto e
j:
	aK = m.G1
	aL = Fn7665(m, l3, l1+l2<<2, b+56, b+52, l2, x, aK+77050)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < 0 {
		goto B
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, s+122397, b+32)
	a = m.M
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto j
d:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = D
	goto a
f:
	a7 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[163])))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ad == 0 {
		goto E
	}
	a9 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	f = a9
F:
	if f == 0 {
		p = e
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G43
	if bb != bc {
		goto G
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
H:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = af + 1
I:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[165])))
	if ai == 0 {
		goto J
	}
	j = ai
	n = v
	o = i
	ak = b + 56
	al = 1
K:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
L:
	an = m.Env.PyObject_Vectorcall(m, n, ak, al, j)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if an != 0 {
		q = an
		goto z
	}
	d = 158
	goto a
M:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		d = L
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	ab = 155
	if aa == 0 {
		C = c
		D = ab
		goto d
	}
	d = ab
	goto a
w:
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < 0 {
		goto M
	}
	O = N
	goto x
y:
	V = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[161])))
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[162])))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a2, A, a3)
	a = m.M
	if l == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		e = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	e = l
	goto f
N:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto r
	}
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, X, a5)
	a = m.M
	if a6 != 0 {
		goto O
	}
	d = 158
	goto a
r:
	Y = Fn7558(m, A)
	a = m.M
	if Y != 0 {
		e = Y
		goto f
	}
	d = 158
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
E:
	ba = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	f = ba
	goto F
g:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aA = 158
	if f == 0 {
		d = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		d = aA
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	aD = 158
	if aC != 0 {
		d = aD
		goto a
	}
	C = f
	D = aD
	goto d
J:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	p = v
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	be = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[165])))
	if aj == B {
		p = e
		goto g
	}
	j = aj
	n = e
	o = B
	ak = b + 60
	al = -2147483648
	goto K
}
func Fn7702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aI, b, aJ, x, y, F, aK, aL, h, s, aM, aN, aO, t, G int32
	var g, aP, H, aQ, I, aR, u, aS, aT, aU, J, K, aV, c, L, aW int32
	var aX, aY, aZ, N, O, P, Q, R, a0, a1, k, z, S, T, U, V int32
	var a2, A, a3, l, W, X, a4, a5, a6, Y, Z, aa, ab, e, a7, ac int32
	var a8, ad, a9, ba, f, bb, bc, v, i, ae, af, ag, ah, bd, ai, B int32
	var be, aj, j, n, o, ak, al, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, p, ay, az, aA, aB, aC, aD, C, D, d, aE, q, w int32
	var aF, aG, aH, r int32
	var bf int64
	_, _ = aO, aU
	E = 0
	aI = m.G0
	b = aI - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aJ = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	if l3 == E {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 77050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122975
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+122397, b)
	a = m.M
b:
	aH = m.G1
	Fn7555(m, aH+77006, 291, aH+695)
	a = m.M
	r = 0
c:
	m.G0 = b + 64
	return r
k:
	L = 301
	if c == 0 {
		d = L
		goto a
	}
	aW = m.G31
	if c == aW {
		goto l
	}
	aX = m.G30
	if c == aX {
		goto l
	}
	aY = m.G5
	if c != aY {
		goto w
	}
l:
	aZ = m.G31
	O = base.B2i32(c == aZ)
x:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if O == 0 {
		goto y
	}
	R = 302
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[164])))
	k = Fn7547(m, a1)
	a = m.M
	if k == 0 {
		d = R
		goto a
	}
	z = 0
	Fn7589(m, k, z, z, z)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		d = R
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	U = 302
	if T == 0 {
		C = k
		D = U
		goto d
	}
	d = U
a:
	aE = m.G1
	Fn7555(m, aE+77006, d, aE+695)
	a = m.M
	q = 0
z:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		r = q
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		r = q
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto c
A:
	aV = m.Env.PyObject_GetAttr(m, g, H)
	a = m.M
	c = aV
	goto k
B:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	aP = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[160])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if I == 0 {
		goto A
	}
	aR = m.T0[I].(func(*base.Module, int32, int32) int32)(m, g, H)
	a = m.M
	c = aR
	goto k
i:
	if l2 != 1 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	g = t
	goto e
j:
	aK = m.G1
	aL = Fn7665(m, l3, l1+l2<<2, b+56, b+52, l2, x, aK+77050)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aL < 0 {
		goto B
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122975
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, s+122397, b+32)
	a = m.M
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto j
d:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = D
	goto a
f:
	a7 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[163])))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ad == 0 {
		goto E
	}
	a9 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	f = a9
F:
	if f == 0 {
		p = e
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G43
	if bb != bc {
		goto G
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
H:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < af {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = af + 1
I:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	bd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[165])))
	if ai == 0 {
		goto J
	}
	j = ai
	n = v
	o = i
	ak = b + 56
	al = 1
K:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
L:
	an = m.Env.PyObject_Vectorcall(m, n, ak, al, j)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if an != 0 {
		q = an
		goto z
	}
	d = 304
	goto a
M:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		d = L
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	ab = 301
	if aa == 0 {
		C = c
		D = ab
		goto d
	}
	d = ab
	goto a
w:
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < 0 {
		goto M
	}
	O = N
	goto x
y:
	V = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[161])))
	A = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[166])))
	a3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a2, A, a3)
	a = m.M
	if l == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		e = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = W + 1
	e = l
	goto f
N:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto r
	}
	a4 = m.G11
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, X, a5)
	a = m.M
	if a6 != 0 {
		goto O
	}
	d = 304
	goto a
r:
	Y = Fn7558(m, A)
	a = m.M
	if Y != 0 {
		e = Y
		goto f
	}
	d = 304
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
E:
	ba = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	f = ba
	goto F
g:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	aA = 304
	if f == 0 {
		d = aA
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		d = aA
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	aD = 304
	if aC != 0 {
		d = aD
		goto a
	}
	C = f
	D = aD
	goto d
J:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto t
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	p = v
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	be = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[165])))
	if aj == B {
		p = e
		goto g
	}
	j = aj
	n = e
	o = B
	ak = b + 60
	al = -2147483648
	goto K
}
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, aF, b, h, aG, aH, E, aI, aJ, aK, F, aL, u, aM, n, G int32
	var H, aN, aO, aP, I, g, aQ, aR, v, w, J, K, L, N, i, o int32
	var O, P, aS, e, Q, R, S, T, j, d, U, aT, aU, aV, V, aW int32
	var aX, aY, p, aZ, a0, a1, a2, k, q, a3, a4, x, y, W, X, Y int32
	var Z, l, r, aa, ab, ac, ad, ae, af, ag, ah, ai, a5, aj, z, a6 int32
	var ak, a7, a8, f, A, al, a9, ba, bb, bc, s, am, B, an, ao, ap int32
	var aq, ar, as, C, at, au, av, aw, bd, t, ax, ay, az, aA, aB, aC int32
	var c, be, aD, bf, aE int32
	D = 0
	aF = m.G0
	b = aF - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aG {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aE = D
	}
v:
	m.G0 = b + 16
	return aE
k:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = bf
	goto v
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7970(m, l0)
	a = m.M
	goto k
a:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == 0 {
		goto b
	}
	aD = m.G1
	Fn8134(m)
	a = m.M
	Fn7957(m, aD+67411, c, aD+1407)
	a = m.M
	goto b
c:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if d == 0 {
		c = j
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		c = j
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = j
	goto a
w:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
d:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		goto b
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = aw + 1
	goto b
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = m.G43
	if aQ == aR {
		goto x
	}
	i = 0
	o = g
	O = -2147483647
	P = b + 4
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	e = Fn7949(m, o, P, O)
	a = m.M
	if i == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	j = 378
	if e == 0 {
		c = j
		goto a
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto c
	}
	U = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[169])))
	aU = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
	aV = m.Env.PyDict_SetItem(m, d, aT, aU)
	a = m.M
	if aV < 0 {
		goto c
	}
	V = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[171])))
	aX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[172])))
	aY = m.Env.PyDict_SetItem(m, d, aW, aX)
	a = m.M
	if aY < 0 {
		goto c
	}
	p = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	k = Fn7955(m, p+785024, 8, aZ, h, a0, a1, a2)
	a = m.M
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G43
	if a3 == a4 {
		goto z
	}
	l = 0
	r = e
	aa = b + 4
	ab = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	ac = Fn7949(m, r, aa, ab)
	a = m.M
	if l == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if ac == 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ac
	a5 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[176])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ak == 0 {
		goto B
	}
	a7 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, z, aj)
	a = m.M
	f = a7
C:
	A = 394
	if f == 0 {
		c = A
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
D:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	s = m.Env.PyObject_VectorcallMethod(m, bc, b, int32(-2147483645), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto j
	}
	B = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		ao = B
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto j
	}
	ao = an
E:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if s == 0 {
		c = A
		goto a
	}
	aq = Fn8133(m, l0, s, b+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	if aq == 1 {
		goto w
	}
	if aq != 0 {
		c = A
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
u:
	if l2 != 0 {
		goto d
	}
	c = 394
	goto a
t:
	aH = m.G5
	if l2 == aH {
		goto F
	}
	E = 373
	if l2 == 0 {
		c = E
		goto a
	}
	aI = m.G1
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.Env.PyErr_SetString(m, aK, aI+77816)
	a = m.M
	c = E
	goto a
F:
	F = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aL, u, aM)
	a = m.M
	if n == 0 {
		goto G
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		g = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = G + 1
	g = n
	goto f
G:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto q
	}
	aN = m.G11
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, H, aO)
	a = m.M
	if aP != 0 {
		goto H
	}
	c = 378
	goto a
q:
	I = Fn7960(m, u)
	a = m.M
	if I != 0 {
		g = I
		goto f
	}
	c = 378
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
x:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
I:
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
J:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto r
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	i = w
	o = v
	O = 2
	P = b
	goto y
z:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
K:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
L:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	l = y
	r = x
	aa = b
	ab = 2
	goto A
B:
	a8 = m.Env.PyObject_GetAttr(m, z, aj)
	a = m.M
	f = a8
	goto C
}
func Fn8606(m *base.Module) int32 {
	a := m.M
	var an, b, f, ao, ap, aq, t, u, ar, v, as, w, at, x, y, z int32
	var A, au, B, g, av, aw, C, D, ax, E, F, ay, G, az, k, H int32
	var I, aA, J, h, aB, aC, aD, K, l, aE, aF, L, c, aG, aH, aI int32
	var aJ, N, i, aK, aL, aM, O, n, aN, aO, P, o, aP, aQ, Q, d int32
	var aR, aS, aT, aU, R, p, aV, aW, S, q, aX, T, r, aY, aZ, U int32
	var j, a0, a1, a2, V, W, a3, X, e, a4, a5, a6, a7, Y, s, a8 int32
	var a9, Z, aa, ab, ac, ba, ad, bb, bc, ae, bd, be, af, ag, bf, ah int32
	var ai, bg, aj, ak, bh, al, am int32
	var bi, bj, bk, bl int64
	an = m.G0
	b = an - 16
	m.G0 = b
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183]))) = v
	if v == 0 {
		goto a
	}
	as = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	w = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	bi = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bi
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[189]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	bj = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(bj, int64(32))
	C = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[195]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[197]))) = G
	if G == 0 {
		goto a
	}
	az = m.G1
	k = m.G5
	H = m.Env.PySlice_New(m, k, k, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[198]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[200]))) = J
	if J == 0 {
		goto a
	}
	h = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	K = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204]))) = K
	if K == 0 {
		goto a
	}
	l = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207]))) = L
	if L == 0 {
		goto a
	}
	c = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	N = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214]))) = O
	if O == 0 {
		goto a
	}
	n = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[217]))) = P
	if P == 0 {
		goto a
	}
	o = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220]))) = Q
	if Q == 0 {
		goto a
	}
	d = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	R = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223]))) = R
	if R == 0 {
		goto a
	}
	p = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226]))) = S
	if S == 0 {
		goto a
	}
	q = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	bk = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bk
	T = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[229]))) = T
	if T == 0 {
		goto a
	}
	r = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	U = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[232]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[237]))) = X
	if X == 0 {
		goto a
	}
	e = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	Y = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242]))) = Y
	if Y == 0 {
		goto a
	}
	s = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[244]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	bl = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bl
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[246]))) = ab
	if ab == 0 {
		goto a
	}
	ac = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	ad = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[247]))) = ad
	if ad == 0 {
		goto a
	}
	bb = m.G31
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	bc = m.G1
	ae = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[248]))) = ae
	if ae == 0 {
		goto a
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = m.G1
	af = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[249]))) = af
	if af == 0 {
		goto a
	}
	ag = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	ah = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[251]))) = ah
	if ah == 0 {
		goto a
	}
	ai = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	aj = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[252]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	al = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[254]))) = al
	if al != 0 {
		am = 0
		goto b
	}
a:
	am = -1
b:
	m.G0 = b + 16
	return am
}
func Fn8831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[255])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36214
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn8628(m, x+36210, 631, x+726)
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
	Fn8628(m, u+36210, 633, u+726)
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
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[256])))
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
	B = Fn8746(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+36214, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 36214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+122397, b+32)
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
func Fn9310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aO, b, aP, F, G, S, H, aQ, aR, i, v, aS, aT, aU, w int32
	var T, o, aV, U, aW, V, aX, x, aY, aZ, a0, W, X, a1, e, Y int32
	var Z, I, a2, a3, c, aa, J, ab, ac, ad, ae, a4, a5, af, ag, ah int32
	var p, a6, ai, a7, y, K, z, A, aj, B, d, q, h, g, a8, a9 int32
	var ak, ba, L, al, N, am, O, an, P, ao, ap, bb, bc, bd, aq, ar int32
	var as, at, au, C, f, av, aw, ax, ay, be, bf, D, az, aA, aB, aC int32
	var aD, aE, Q, aF, r, s, t, aG, aH, j, k, aI, l, n, aJ, aK int32
	var E, aL, aM, aN, u int32
	var bg int64
	_, _ = aU, a0
	R = 0
	aO = m.G0
	b = aO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aP = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == R {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 20948
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122975
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+122397, b)
	a = m.M
a:
	aN = m.G1
	Fn8947(m, aN+20921, 357, aN+918)
	a = m.M
	u = 0
c:
	m.G0 = b + 64
	return u
m:
	Y = 358
	if e != 0 {
		goto y
	}
	j = 0
	k = Y
b:
	aI = m.G1
	Fn8947(m, aI+20921, k, aI+918)
	a = m.M
	l = j
	n = 0
n:
	if l == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		u = n
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		u = n
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		u = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = n
	goto c
z:
	a1 = m.Env.PyObject_GetAttr(m, o, U)
	a = m.M
	e = a1
	goto m
A:
	if i == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[258])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if V == 0 {
		goto z
	}
	aX = m.T0[V].(func(*base.Module, int32, int32) int32)(m, o, U)
	a = m.M
	e = aX
	goto m
k:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	o = w
	goto f
l:
	H = 0
	aQ = m.G1
	aR = Fn9245(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aQ+20948, H)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR < H {
		goto A
	}
	if l2 != 0 {
		o = i
		goto f
	}
	if i != 0 {
		o = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 20948
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+122397, b+32)
	a = m.M
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto l
y:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
D:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), I)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto g
	}
	J = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		ac = J
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab
E:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if c == 0 {
		j = I
		k = Y
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G20
	if ae == a4 {
		goto F
	}
	a5 = m.G21
	if ae != a5 {
		goto G
	}
F:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af <= 1073741823 {
		goto H
	}
	B = 0
	d = c
	q = 0
h:
	h = B
	g = 0
i:
	if q != 0 {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G20
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != a9 {
		goto J
	}
	if ak <= h {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(ba+h<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al < 1073741824 {
		O = L
		an = al
		goto o
	}
	P = L
p:
	C = h + 1
	f = P
K:
	if g == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
L:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	D = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if D != 0 {
		goto M
	}
	r = f
	s = d
	t = 359
r:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		j = r
		k = t
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		j = r
		k = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	k = t
	goto b
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	Q = 0
	aF = 358
	if p == Q {
		j = Q
		k = aF
		goto b
	}
	r = Q
	s = p
	t = aF
	goto r
u:
	if 1073741823 < K {
		B = y
		d = z
		q = A
		goto h
	}
	aj = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		B = y
		d = z
		q = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = y
	d = z
	q = A
	goto h
G:
	p = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if p == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ai == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	y = -1
	K = a7
	z = p
	A = ai
	goto u
H:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = 0
	y = ah
	K = ag
	z = c
	A = ah
	goto u
d:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		l = g
		n = as
		goto n
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	l = g
	n = au
	goto n
I:
	ao = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ao != 0 {
		C = h
		f = ao
		goto K
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto d
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn8997(m, ap, bc)
	a = m.M
	if bd != 0 {
		goto N
	}
	r = g
	s = d
	t = 358
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
	P = O
	goto p
J:
	if ak <= h {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		P = N
		goto p
	}
	O = N
	an = am
	goto o
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
M:
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		h = C
		g = f
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	if aC != 0 {
		h = C
		g = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	h = C
	g = f
	goto i
}
func Fn9311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aO, b, aP, F, G, S, H, aQ, aR, i, v, aS, aT, aU, w int32
	var T, o, aV, U, aW, V, aX, x, aY, aZ, a0, W, X, a1, e, Y int32
	var Z, I, a2, a3, c, aa, J, ab, ac, ad, ae, a4, a5, af, ag, ah int32
	var p, a6, ai, a7, y, K, z, A, aj, B, d, q, h, g, a8, a9 int32
	var ak, ba, L, al, N, am, O, an, P, ao, ap, bb, bc, bd, aq, ar int32
	var as, at, au, C, f, av, aw, ax, ay, be, bf, D, az, aA, aB, aC int32
	var aD, aE, Q, aF, r, s, t, aG, aH, j, k, aI, l, n, aJ, aK int32
	var E, aL, aM, aN, u int32
	var bg int64
	_, _ = aU, a0
	R = 0
	aO = m.G0
	b = aO - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aP = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == R {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 20907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122975
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+122397, b)
	a = m.M
a:
	aN = m.G1
	Fn8947(m, aN+20880, 361, aN+918)
	a = m.M
	u = 0
c:
	m.G0 = b + 64
	return u
m:
	Y = 362
	if e != 0 {
		goto y
	}
	j = 0
	k = Y
b:
	aI = m.G1
	Fn8947(m, aI+20880, k, aI+918)
	a = m.M
	l = j
	n = 0
n:
	if l == 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		u = n
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		u = n
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		u = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = n
	goto c
z:
	a1 = m.Env.PyObject_GetAttr(m, o, U)
	a = m.M
	e = a1
	goto m
A:
	if i == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
f:
	aV = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[258])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if V == 0 {
		goto z
	}
	aX = m.T0[V].(func(*base.Module, int32, int32) int32)(m, o, U)
	a = m.M
	e = aX
	goto m
k:
	if l2 != 1 {
		goto x
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	o = w
	goto f
l:
	H = 0
	aQ = m.G1
	aR = Fn9245(m, l3, l1+l2<<2, b+56, H, b+52, l2, F, aQ+20907, H)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aR < H {
		goto A
	}
	if l2 != 0 {
		o = i
		goto f
	}
	if i != 0 {
		o = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 20907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122975
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+122397, b+32)
	a = m.M
	goto a
w:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto l
y:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Z + 1
D:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), I)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto g
	}
	J = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		ac = J
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab
E:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if c == 0 {
		j = I
		k = Y
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G20
	if ae == a4 {
		goto F
	}
	a5 = m.G21
	if ae != a5 {
		goto G
	}
F:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if af <= 1073741823 {
		goto H
	}
	B = 0
	d = c
	q = 0
h:
	h = B
	g = 0
i:
	if q != 0 {
		goto I
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = m.G20
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != a9 {
		goto J
	}
	if ak <= h {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(ba+h<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al < 1073741824 {
		O = L
		an = al
		goto o
	}
	P = L
p:
	C = h + 1
	f = P
K:
	if g == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
L:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	D = m.Env.PyObject_VectorcallMethod(m, bf, b+56, int32(-2147483647), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if D != 0 {
		goto M
	}
	r = f
	s = d
	t = 363
r:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		j = r
		k = t
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		j = r
		k = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	k = t
	goto b
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	Q = 0
	aF = 362
	if p == Q {
		j = Q
		k = aF
		goto b
	}
	r = Q
	s = p
	t = aF
	goto r
u:
	if 1073741823 < K {
		B = y
		d = z
		q = A
		goto h
	}
	aj = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		B = y
		d = z
		q = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = y
	d = z
	q = A
	goto h
G:
	p = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if p == 0 {
		goto s
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ai == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	y = -1
	K = a7
	z = p
	A = ai
	goto u
H:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = 0
	y = ah
	K = ag
	z = c
	A = ah
	goto u
d:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		l = g
		n = as
		goto n
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	l = g
	n = au
	goto n
I:
	ao = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ao != 0 {
		C = h
		f = ao
		goto K
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto d
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = Fn8997(m, ap, bc)
	a = m.M
	if bd != 0 {
		goto N
	}
	r = g
	s = d
	t = 362
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
	P = O
	goto p
J:
	if ak <= h {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		P = N
		goto p
	}
	O = N
	an = am
	goto o
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
M:
	aB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aB {
		h = C
		g = f
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aC
	if aC != 0 {
		h = C
		g = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	h = C
	g = f
	goto i
}
func Fn9338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aE, b, t, u, v, K, w, L, x, N, y, O, z, P, A int32
	var aF, aG, Q, aH, R, aI, S, d, aJ, aK, T, aL, aM, aN, B, aO int32
	var C, aP, U, D, V, W, f, X, E, Y, F, Z, G, aa, H, ab int32
	var aQ, ac, aR, ad, I, aS, ae, aT, aU, e, aV, af, ag, aW, aX, aY int32
	var c, aZ, a0, g, ah, h, ai, aj, i, ak, al, j, am, an, ao, ap int32
	var k, aq, ar, J, l, a1, a2, a3, n, as, at, o, au, av, p, aw int32
	var ax, q, ay, az, r, aA, aB, aC int32
	var aD, a4, a5, a6 int64
	_, _, _ = aV, aY, a3
	s = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	t = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == s {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 8629
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 30144
	aV = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	af = e + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 3 {
		goto z
	}
	ag = 5
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, e+122397, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aC = m.G1
	Fn8947(m, aC+8595, 524, aC+918)
	a = m.M
c:
	m.G0 = b + 128
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, l+122397, b+32)
	a = m.M
	goto d
a:
	aZ = m.G57
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = 0
	Fn8996(m, a0, g, g, g)
	a = m.M
	ah = m.G1
	Fn8947(m, ah+8595, 527, ah+918)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == g {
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
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
m:
	U = 1
	switch l2 + -3 {
	case 0:
		E = s
		Y = U
		goto t
	case 1:
		W = U
		goto u
	case 2:
		goto B
	default:
		goto w
	}
n:
	A = 0
	aF = m.G1
	aG = Fn9245(m, l3, l1+l2<<2, b+64, A, b+96, l2, u, aF+8629, A)
	a = m.M
	if aG < A {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		d = Q
		goto C
	}
	aH = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < R {
		goto D
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = R + 1
D:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	d = S
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ != 0 {
		goto E
	}
	aK = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < T {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = T + 1
F:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
E:
	if 2 < uint32(l2) {
		c = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aN != 0 {
		goto G
	}
	J = l2
	goto i
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto p
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto q
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto r
G:
	B = l2 + 1
	if B == 3 {
		c = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aO == 0 {
		J = B
		goto i
	}
	C = l2 + 2
	if C == 3 {
		c = d
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aP == 0 {
		J = C
		goto i
	}
	c = d
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if E != 0 {
		I = E
		goto P
	}
	aQ = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ac {
		goto Q
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	I = ad
P:
	if Y == 0 {
		c = I
		goto a
	}
	aS = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ae {
		goto R
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = ae + 1
R:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	c = I
	goto a
u:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	E = f
	Y = W
	goto t
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	W = 0
	goto u
x:
	af = e + 7131
	goto y
z:
	ag = 3
	goto A
}
func Fn9339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, aE, b, t, u, v, K, w, L, x, N, y, O, z, P, A int32
	var aF, aG, Q, aH, R, aI, S, d, aJ, aK, T, aL, aM, aN, B, aO int32
	var C, aP, U, D, V, W, f, X, E, Y, F, Z, G, aa, H, ab int32
	var aQ, ac, aR, ad, I, aS, ae, aT, aU, e, aV, af, ag, aW, aX, aY int32
	var c, aZ, a0, g, ah, h, ai, aj, i, ak, al, j, am, an, ao, ap int32
	var k, aq, ar, J, l, a1, a2, a3, n, as, at, o, au, av, p, aw int32
	var ax, q, ay, az, r, aA, aB, aC int32
	var aD, a4, a5, a6 int64
	_, _, _ = aV, aY, a3
	s = 0
	aE = m.G0
	b = aE - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aD
	t = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == s {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 8499
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 30144
	aV = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	af = e + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 3 {
		goto z
	}
	ag = 5
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, e+122397, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aC = m.G1
	Fn8947(m, aC+8465, 529, aC+918)
	a = m.M
c:
	m.G0 = b + 128
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 8499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, l+122397, b+32)
	a = m.M
	goto d
a:
	aZ = m.G57
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = 0
	Fn8996(m, a0, g, g, g)
	a = m.M
	ah = m.G1
	Fn8947(m, ah+8465, 532, ah+918)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h == g {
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
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if i == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if j == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto l
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if k == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
m:
	U = 1
	switch l2 + -3 {
	case 0:
		E = s
		Y = U
		goto t
	case 1:
		W = U
		goto u
	case 2:
		goto B
	default:
		goto w
	}
n:
	A = 0
	aF = m.G1
	aG = Fn9245(m, l3, l1+l2<<2, b+64, A, b+96, l2, u, aF+8499, A)
	a = m.M
	if aG < A {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q != 0 {
		d = Q
		goto C
	}
	aH = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < R {
		goto D
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = R + 1
D:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	d = S
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ != 0 {
		goto E
	}
	aK = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < T {
		goto F
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = T + 1
F:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
E:
	if 2 < uint32(l2) {
		c = d
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aN != 0 {
		goto G
	}
	J = l2
	goto i
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	goto n
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	goto o
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	goto p
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	goto q
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	goto r
G:
	B = l2 + 1
	if B == 3 {
		c = d
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b+96+B<<2)))
	if aO == 0 {
		J = B
		goto i
	}
	C = l2 + 2
	if C == 3 {
		c = d
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+96+C<<2)))
	if aP == 0 {
		J = C
		goto i
	}
	c = d
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	if E != 0 {
		I = E
		goto P
	}
	aQ = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ac {
		goto Q
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = ac + 1
Q:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	I = ad
P:
	if Y == 0 {
		c = I
		goto a
	}
	aS = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ae {
		goto R
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = ae + 1
R:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	c = I
	goto a
u:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	E = f
	Y = W
	goto t
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
	W = 0
	goto u
x:
	af = e + 7131
	goto y
z:
	ag = 3
	goto A
}
func Fn9448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, f, g, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, h int32
	var aX, aY, aZ, a0, a1, q, al, am, i, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, j, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, k int32
	var a5, a6, l int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76935
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+122397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn8947(m, aF+76901, 1714, aF+918)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 76935
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+122397, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[267])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[268])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 44 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[268]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+952004+ad<<2)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	q = Fn9271(m, aX, aW+5636, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ar = d
		as = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		k = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		j = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aQ != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn9245(m, l3, Q, b+64, F, b+80, l2, n, aM+76935, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn9245(m, l3, Q, b+64, B, b+80, l2, n, aH+76935, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aS == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn8947(m, an+76901, 1714, an+918)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = i
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto i
}
func Fn9450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, f, g, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, h int32
	var aX, aY, aZ, a0, a1, q, al, am, i, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, j, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, k int32
	var a5, a6, l int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+122397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn8947(m, aF+76788, 1730, aF+918)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 76822
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+122397, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[275])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[276])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 44 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[276]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+952004+ad<<2)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	q = Fn9271(m, aX, aW+5637, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ar = d
		as = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		k = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		j = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aQ != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn9245(m, l3, Q, b+64, F, b+80, l2, n, aM+76822, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn9245(m, l3, Q, b+64, B, b+80, l2, n, aH+76822, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aS == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn8947(m, an+76788, 1730, an+918)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = i
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto i
}
func Fn10996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, l, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, n, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, o, I, J, K, Z, aR, aa int32
	var ab, e, aS, aT, ac, ad, ae, af, c, ag, ah, ai, aU, h, aV, aW int32
	var aX, aY, aZ, p, aj, ak, i, al, am, an, ao, ap, aq, d, q, ar int32
	var as, r, at, au, s, av, aw, j, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, x int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 4864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn10781(m, aD+4818, 371, aD+884)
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 4864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+122397, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[283])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[284])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 32 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[284]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+966420+ab<<2)+2864))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aS = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[286])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	p = Fn10980(m, aV, aU+6695, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		k = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		j = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn10947(m, l3, O, b+64, b+80, l2, l, aK+4864)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn10947(m, l3, O, b+64, b+80, l2, l, aF+4864)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn10781(m, al+4818, 371, al+884)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = i
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn11000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, l, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, n, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, o, I, J, K, Z, aR, aa int32
	var ab, e, aS, aT, ac, ad, ae, af, c, ag, ah, ai, aU, h, aV, aW int32
	var aX, aY, aZ, p, aj, ak, i, al, am, an, ao, ap, aq, d, q, ar int32
	var as, r, at, au, s, av, aw, j, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, x int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45582
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn10781(m, aD+45536, 413, aD+884)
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+122397, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[292])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[293])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 32 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[293]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+966420+ab<<2)+2900))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aS = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	p = Fn10980(m, aV, aU+6696, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		k = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		j = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn10947(m, l3, O, b+64, b+80, l2, l, aK+45582)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn10947(m, l3, O, b+64, b+80, l2, l, aF+45582)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn10781(m, al+45536, 413, al+884)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = i
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn11003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, l, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, n, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, o, I, J, K, Z, aR, aa int32
	var ab, e, aS, aT, ac, ad, ae, af, c, ag, ah, ai, aU, h, aV, aW int32
	var aX, aY, aZ, p, aj, ak, i, al, am, an, ao, ap, aq, d, q, ar int32
	var as, r, at, au, s, av, aw, j, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, x int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 52030
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn10781(m, aD+51984, 451, aD+884)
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 52030
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+122397, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[299])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[300])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 32 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[300]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+966420+ab<<2)+2936))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aS = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	p = Fn10980(m, aV, aU+6697, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		k = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		j = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn10947(m, l3, O, b+64, b+80, l2, l, aK+52030)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn10947(m, l3, O, b+64, b+80, l2, l, aF+52030)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn10781(m, al+51984, 451, al+884)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = i
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn11009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, l, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, n, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, o, I, J, K, Z, aR, aa int32
	var ab, d, aS, aT, ac, ad, ae, af, c, ag, ah, ai, aU, h, aV, aW int32
	var aX, aY, aZ, p, aj, ak, i, al, am, an, ao, ap, aq, e, q, ar int32
	var as, r, at, au, s, av, aw, j, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, x int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 54623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn10781(m, aD+54577, 533, aD+884)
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 54623
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+122397, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[306])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[307])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 36 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[307]))) = ab
	d = *(*int32)(unsafe.Add(a, uint32(aa+966420+ab<<2)+3008))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(d))) = x
	aS = m.Env.PyObject_Init(m, d, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	p = Fn10980(m, aV, aU+6699, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		e = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	e = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = e
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		k = e
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		j = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn10947(m, l3, O, b+64, b+80, l2, l, aK+54623)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn10947(m, l3, O, b+64, b+80, l2, l, aF+54623)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto f
i:
	al = m.G1
	Fn10781(m, al+54577, 533, al+884)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		e = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto f
	}
	ap = i
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn11021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, l, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, n, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, o, I, J, K, Z, aR, aa int32
	var ab, e, aS, aT, ac, ad, ae, af, c, ag, ah, ai, aU, h, aV, aW int32
	var aX, aY, aZ, p, aj, ak, i, al, am, an, ao, ap, aq, d, q, ar int32
	var as, r, at, au, s, av, aw, j, t, a0, a1, a2, u, ax, ay, v int32
	var az, aA, w, aB, aC, aD, k int32
	var a3, a4, x int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 18458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 30144
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aD = m.G1
	Fn10781(m, aD+18412, 626, aD+884)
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
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 18458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+122397, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + F
	goto a
e:
	Y = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[313])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[314])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 32 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[314]))) = ab
	e = *(*int32)(unsafe.Add(a, uint32(aa+966420+ab<<2)+3080))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aS = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[315])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[316])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[317])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	p = Fn10980(m, aV, aU+6701, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		d = p
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak == 0 {
		ap = c
		aq = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		k = d
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		k = d
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		j = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn10947(m, l3, O, b+64, b+80, l2, l, aK+18458)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn10947(m, l3, O, b+64, b+80, l2, l, aF+18458)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	d = aq
	goto f
i:
	al = m.G1
	Fn10781(m, al+18412, 626, al+884)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	ao = 0
	if an != 0 {
		d = ao
		goto f
	}
	ap = i
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		i = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	i = af
	goto i
}
func Fn11278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ax, b, ay, x, y, D, az, aA, j, p, aB, aC, aD, q, E int32
	var c, aE, F, aF, G, aG, r, aH, aI, aJ, H, I, aK, d, s, aL int32
	var aM, aN, aO, t, J, K, L, N, aP, O, aQ, P, aR, aS, e, Q int32
	var R, z, aT, aU, g, S, A, T, U, V, aV, aW, W, aX, X, aY int32
	var aZ, f, Y, Z, a0, a1, u, aa, B, ab, ac, ad, ae, af, k, ag int32
	var ah, a2, a3, v, ai, aj, ak, al, am, an, ao, ap, aq, h, i, ar int32
	var l, n, as, at, w, au, av, aw, o int32
	var a4 int64
	_, _ = aD, aJ
	C = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	ay = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == C {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 62737
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122975
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+122397, b)
	a = m.M
b:
	aw = m.G1
	Fn11106(m, aw+62708, 726, aw+2201)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
k:
	s = 727
	if d != 0 {
		goto s
	}
	h = 0
	i = s
a:
	ar = m.G1
	Fn11106(m, ar+62708, i, ar+2201)
	a = m.M
	l = h
	n = 0
l:
	if l == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		o = n
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		o = n
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = n
	goto d
t:
	aK = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = aK
	goto k
u:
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
f:
	aE = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[319])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if G == 0 {
		goto t
	}
	aG = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aG
	goto k
i:
	if l2 != 1 {
		goto r
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto f
j:
	az = m.G1
	aA = Fn11177(m, l3, l1+l2<<2, b+56, b+52, l2, x, az+62737)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < 0 {
		goto u
	}
	if l2 != 0 {
		c = j
		goto f
	}
	if j != 0 {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 62737
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122975
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+122397, b+32)
	a = m.M
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	goto j
s:
	aL = m.G31
	if d == aL {
		goto m
	}
	aM = m.G30
	if d == aM {
		goto m
	}
	aN = m.G5
	if d != aN {
		goto x
	}
m:
	aO = m.G31
	K = base.B2i32(d == aO)
y:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto n
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if K != 0 {
		k = 0
		goto c
	}
	aP = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[321])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if P == 0 {
		goto z
	}
	aR = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	e = aR
A:
	Q = 728
	if e != 0 {
		goto B
	}
	h = 0
	i = Q
	goto a
C:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		h = t
		i = s
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		h = t
		i = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = t
	i = s
	goto a
x:
	t = 0
	J = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if J < t {
		goto C
	}
	K = J
	goto y
c:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
D:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	v = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483647), ah)
	a = m.M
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
	if v != 0 {
		goto E
	}
	h = k
	i = 731
	goto a
z:
	aS = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	e = aS
	goto A
B:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
F:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	g = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483647), z)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto g
	}
	A = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		U = A
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto g
	}
	U = T
G:
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if g == 0 {
		h = z
		i = Q
		goto a
	}
	aV = m.Env.PyObject_Size(m, g)
	a = m.M
	switch aV + 1 {
	case 0:
		h = g
		i = 729
		goto a
	case 1:
		k = g
		goto c
	default:
	}
	aW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[323])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if X == 0 {
		goto H
	}
	aY = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	f = aY
I:
	Y = 730
	if f != 0 {
		goto J
	}
	h = g
	i = Y
	goto a
H:
	aZ = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	f = aZ
	goto I
J:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	u = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483646), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto h
	}
	B = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		ac = B
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab
L:
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if u == 0 {
		h = g
		i = Y
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		k = g
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = g
	goto c
E:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if !(an <= 1073741823) {
		l = k
		n = am
		goto l
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	l = k
	n = ao
	goto l
}
func Fn11296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aF, b, aG, C, D, K, aH, aI, i, t, aJ, aK, aL, u, L int32
	var k, N, v, O, aM, P, Q, o, aN, w, aO, aP, aQ, R, S, E int32
	var aR, T, U, V, W, X, Y, c, Z, aS, x, aT, aa, aU, ab, aV int32
	var aW, d, y, aX, aY, aZ, a0, z, ac, ad, ae, af, a1, ag, F, a2 int32
	var ah, a3, a4, a5, a6, ai, G, p, a7, a8, a9, ba, j, bb, aj, H int32
	var bc, ak, bd, be, e, al, am, bf, bg, A, an, I, ao, ap, aq, ar int32
	var as, q, at, au, av, aw, ax, f, g, h, ay, l, n, r, az, aA int32
	var aB, aC, B, aD, aE, s int32
	var bh int64
	_, _, _ = aL, aN, aQ
	J = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aG = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == J {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 64057
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 122975
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+122397, b)
	a = m.M
b:
	Y = m.G1
	Fn11106(m, Y+64028, 874, Y+2201)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
d:
	if n == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		s = l
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aD {
		s = l
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	if aE != 0 {
		s = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = l
	goto c
a:
	ay = m.G1
	Fn11106(m, ay+64028, h, ay+2201)
	a = m.M
	l = 0
	n = f
	r = g
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		x = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Z + 1
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = aS
r:
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[327])))
	aU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto s
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, x, aa)
	a = m.M
	d = aV
t:
	y = 875
	if d != 0 {
		goto u
	}
	f = 0
	g = c
	h = y
	goto a
m:
	E = 0
	aR = *(*int32)(unsafe.Add(a, uint32(v)+152))
	T = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, v, E)
	a = m.M
	if T != 0 {
		c = T
		goto l
	}
	U = 874
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = E
		g = V
		h = U
		goto a
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = E
	g = X
	h = U
	goto a
v:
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
f:
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[325])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[326])))
	if O < 1 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aM != 12 {
		goto m
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[326]))) = Q
	o = *(*int32)(unsafe.Add(a, uint32(P+969668+Q<<2)+2116))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	aN = m.Env.PyObject_Init(m, o, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
	goto l
i:
	if l2 != 1 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	k = u
	goto f
j:
	aH = m.G1
	aI = Fn11177(m, l3, l1+l2<<2, b+56, b+52, l2, C, aH+64057)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI < 0 {
		goto v
	}
	if l2 != 0 {
		k = i
		goto f
	}
	if i != 0 {
		k = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 64057
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122975
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, t+122397, b+32)
	a = m.M
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto j
s:
	aW = m.Env.PyObject_GetAttr(m, x, aa)
	a = m.M
	d = aW
	goto t
u:
	aX = m.G31
	if d == aX {
		goto n
	}
	aY = m.G30
	if d == aY {
		goto n
	}
	aZ = m.G5
	if d != aZ {
		goto y
	}
n:
	a0 = m.G31
	ad = base.B2i32(d == a0)
z:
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
	if ad != 0 {
		goto A
	}
	q = 0
g:
	at = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au <= 1073741823 {
		goto B
	}
	l = at
	n = q
	r = c
	goto d
C:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		f = z
		g = c
		h = y
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		f = z
		g = c
		h = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = z
	g = c
	h = y
	goto a
y:
	z = 0
	ac = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ac < z {
		goto C
	}
	ad = ac
	goto z
A:
	a1 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[327])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if ah == 0 {
		goto D
	}
	a3 = m.G30
	a4 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, F, ag, a3)
	a = m.M
	ai = a4
E:
	G = 0
	if G <= ai {
		goto F
	}
	f = G
	g = c
	h = 876
	goto a
D:
	a5 = m.G30
	a6 = m.Env.PyObject_SetAttr(m, F, ag, a5)
	a = m.M
	ai = a6
	goto E
F:
	p = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[328])))
	a8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[329])))
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[330])))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[331])))
	j = Fn11115(m, p+837292, a7, c, a8, a9, ba)
	a = m.M
	if j == 0 {
		f = G
		g = c
		h = 878
		goto a
	}
	bb = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[332])))
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ak == 0 {
		goto G
	}
	bd = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, H, aj)
	a = m.M
	e = bd
H:
	al = 885
	if e != 0 {
		goto I
	}
	f = j
	g = c
	h = al
	goto a
G:
	be = m.Env.PyObject_GetAttr(m, H, aj)
	a = m.M
	e = be
	goto H
I:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	A = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto h
	}
	I = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		ap = I
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao
K:
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if A == 0 {
		f = j
		g = c
		h = al
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		q = j
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		q = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = j
	goto g
B:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	l = av
	n = q
	r = c
	goto d
}
func Fn11649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aG, b, P, n, Q, y, R, z, S, A, T, B, aH, aI, C int32
	var U, D, V, E, W, o, aJ, aK, aL, F, aM, aN, X, Y, G, H int32
	var aO, I, J, f, g, aP, aQ, aR, aS, Z, aa, p, K, L, N, ab int32
	var aT, ac, ad, c, aU, aV, ae, af, ag, ah, d, ai, aj, ak, aW, h int32
	var aX, aY, aZ, a0, a1, q, al, am, i, an, ao, ap, aq, ar, as, e int32
	var r, at, au, s, av, aw, t, ax, ay, j, u, a2, a3, a4, v, az int32
	var aA, w, aB, aC, x, aD, aE, aF, k int32
	var a5, a6, l int64
	_, _, _ = aL, aU, a4
	O = 0
	aG = m.G0
	b = aG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == O {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, o+122397, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aF = m.G1
	Fn11527(m, aF+11705, 86, aF+1191)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 11734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 30144
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+122397, b+32)
	a = m.M
	goto b
u:
	j = g + 2
	goto a
v:
	j = g + 3
	goto a
w:
	j = l2 + H
	goto a
e:
	aa = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[336])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[337])))
	if ab < 1 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aT != 44 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[337]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+973220+ad<<2)+772))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aU = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aW = m.G2
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[338])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[339])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[340])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[341])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[342])))
	q = Fn11638(m, aX, aW+7135, aY, d, aZ, a0, a1)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		e = q
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am == 0 {
		ar = d
		as = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		k = e
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if aO == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
D:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if aP == 0 {
		j = g
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aQ != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	F = 0
	aM = m.G1
	aN = Fn11628(m, l3, Q, b+64, F, b+80, l2, n, aM+11734, F)
	a = m.M
	if aN < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aH = m.G1
	aI = Fn11628(m, l3, Q, b+64, B, b+80, l2, n, aH+11734, B)
	a = m.M
	if aI < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aR == 0 {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aS == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	e = as
	goto f
i:
	an = m.G1
	Fn11527(m, an+11705, 86, an+1191)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		e = 0
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	aq = 0
	if ap != 0 {
		e = aq
		goto f
	}
	ar = i
	as = aq
	goto p
o:
	aV = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ae = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto i
}
func Fn13364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aH, b, N, k, O, x, P, y, Q, z, R, aI, S, aJ, A int32
	var T, B, U, C, V, l, aK, aL, aM, aN, W, aO, X, Y, D, E int32
	var aP, F, G, f, g, aQ, aR, aS, aT, Z, aa, n, H, I, J, ab int32
	var aU, ac, ad, e, aV, aW, ae, af, ag, ah, c, ai, aj, ak, aX, o int32
	var aY, aZ, al, a0, p, am, an, h, ao, ap, aq, ar, as, at, d, q int32
	var au, av, r, aw, ax, s, ay, az, i, t, a1, a2, a3, u, aA, aB int32
	var v, aC, aD, w, aE, aF, aG, j int32
	var a4, a5, K int64
	_, _, _ = aM, aV, a3
	L = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == L {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 27556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 30144
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, l+122397, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aG = m.G1
	Fn13203(m, aG+27531, 171, aG+2479)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 27556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 30144
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+122397, b+32)
	a = m.M
	goto b
u:
	i = g + 2
	goto a
v:
	i = g + 3
	goto a
w:
	i = l2 + E
	goto a
e:
	aa = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[345])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[346])))
	if ab < 1 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aU != 28 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[346]))) = ad
	e = *(*int32)(unsafe.Add(a, uint32(ac+985620+ad<<2)+1660))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = K
	aV = m.Env.PyObject_Init(m, e, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = H
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
A:
	aX = m.G2
	o = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[347])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[348])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[349])))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[350])))
	p = Fn13352(m, aY, aX+8086, aZ, c, al, al, a0)
	a = m.M
	if p == 0 {
		h = c
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		d = p
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an == 0 {
		as = c
		at = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		j = d
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		j = d
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		goto w
	}
	F = E + 1
	if Y^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + G<<2
	g = G
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ == 0 {
		i = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 0 {
		goto E
	}
	i = g + 1
	goto a
r:
	aN = m.G1
	W = 0
	aO = Fn13324(m, l3, O, b+64, b+80, l2, k, aN+27556, W)
	a = m.M
	if aO < W {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aI = m.G1
	S = 0
	aJ = Fn13324(m, l3, O, b+64, b+80, l2, k, aI+27556, S)
	a = m.M
	if aJ < S {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aS == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aT == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	d = at
	goto f
i:
	ao = m.G1
	Fn13203(m, ao+27531, 171, ao+2479)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		d = 0
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	ar = 0
	if aq != 0 {
		d = ar
		goto f
	}
	as = h
	at = ar
	goto p
o:
	aW = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ae = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ae != 0 {
		c = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		h = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	h = ah
	goto i
}
func Fn13405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aD, b, aE, z, A, K, aF, L, aG, e, p, aH, aI, aJ, q int32
	var N, c, B, O, aK, P, aL, Q, aM, r, aN, aO, aP, R, S, aQ int32
	var f, T, U, aR, aS, s, aT, V, aU, aV, g, W, X, Y, i, Z int32
	var d, C, aW, aa, ab, D, ac, j, ad, E, aX, ae, aY, aZ, F, af int32
	var k, l, ag, a0, ah, a1, ai, aj, ak, t, al, am, an, ao, ap, aq int32
	var h, u, v, a2, a3, w, ar, as, at, au, av, aw, G, a4, H, I int32
	var ax, n, x, ay, az, y, aA, aB, aC, o int32
	var a5 int64
	_, _, _ = aJ, aP, a3
	J = 0
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	aE = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	if l3 == J {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 11345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122975
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, r+122397, b)
	a = m.M
a:
	aC = m.G1
	Fn13203(m, aC+11313, 393, aC+2479)
	a = m.M
	o = 0
b:
	m.G0 = b + 80
	return o
n:
	if f != 0 {
		goto w
	}
	H = 394
	I = c
o:
	ax = m.G1
	Fn13203(m, ax+11313, H, ax+2479)
	a = m.M
	n = 0
	x = I
x:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		o = n
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		o = n
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = n
	goto b
y:
	aQ = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = aQ
	goto n
z:
	if e == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
A:
	aK = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[352])))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if Q == 0 {
		goto y
	}
	aM = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = aM
	goto n
l:
	if l2 != 1 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	c = q
	goto c
m:
	aF = m.G1
	L = 0
	aG = Fn13324(m, l3, l1+l2<<2, b+56, b+68, l2, z, aF+11345, L)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aG < L {
		goto z
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 11345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122975
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, p+122397, b+32)
	a = m.M
	goto a
u:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto m
w:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto q
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if f == aR {
		goto D
	}
	aT = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[352])))
	if s == 0 {
		goto E
	}
	aU = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	g = aU
F:
	if g == 0 {
		goto d
	}
	W = 0
	Fn13237(m, g, W, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(i)+92))
	d = *(*int32)(unsafe.Add(a, uint32(Z)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = C
	if d == C {
		goto G
	}
	aW = m.G5
	if d != aW {
		goto H
	}
G:
	if d == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	af = 0
	k = af
	l = af
	ag = C
I:
	Fn13334(m, i, b+56, b+76, b+72)
	a = m.M
	a0 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ah {
		goto J
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = ah + 1
J:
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
	ak = *(*int32)(unsafe.Add(a, uint32(i)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ag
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
	if l == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if a2 == h {
		goto s
	}
	a3 = m.Env.PyException_SetTraceback(m, v, h)
	a = m.M
s:
	w = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = v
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
	if u == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a4 = m.G5
	H = 396
	I = a4
	goto o
D:
	aX = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[353])))
	if s == 0 {
		goto K
	}
	aY = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	F = aY
L:
	if F != 0 {
		n = F
		x = c
		goto x
	}
	H = 401
	I = c
	goto o
E:
	aV = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	g = aV
	goto F
H:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ac + 1
M:
	j = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if j != 0 {
		goto N
	}
	E = 0
t:
	k = E
	l = D
	ag = d
	goto I
N:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		E = j
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	E = j
	goto t
K:
	aZ = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	F = aZ
	goto L
}
func Fn14151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, aC, b, I, v, w, J, x, K, y, L, z, aD, aE, N, aF int32
	var O, aG, P, i, aH, A, aI, j, Q, B, C, R, D, S, aJ, T int32
	var aK, U, g, aL, V, W, aM, aN, aO, e, aP, X, E, F, aQ, Y int32
	var aR, aS, c, G, Z, d, aa, ab, aT, aU, ac, k, ad, aV, aW, aX int32
	var aY, l, H, ae, af, ag, ah, ai, aj, ak, al, am, an, f, n, ao int32
	var ap, o, aq, ar, p, as, at, au, q, aZ, a0, a1, r, av, aw, s int32
	var ax, ay, t, az, aA, aB, h int32
	var a2, a3 int64
	_, _, _ = aL, aO, a1
	u = 0
	aC = m.G0
	b = aC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	if l3 == u {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59483
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 30144
	aL = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	V = g + 6181
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto z
	}
	W = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+122397, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aB = m.G1
	Fn13806(m, aB+59457, 611, aB+2690)
	a = m.M
	h = 0
d:
	m.G0 = b + 96
	return h
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 59483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 30144
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, q+122397, b+32)
	a = m.M
	goto e
a:
	aP = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[356])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Y == 0 {
		goto B
	}
	aR = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, F, X)
	a = m.M
	c = aR
C:
	G = 0
	if c == G {
		H = G
		goto h
	}
	Z = 0
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == Z {
		H = Z
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = e
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G20
	if aT != aU {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ac <= k {
		goto p
	}
	if k <= ac>>1 {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k + 1
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aV+k<<2))) = d
b:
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
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = al
		goto s
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	f = an
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		h = f
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		h = f
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = f
	goto d
k:
	switch l2 + -2 {
	case 0:
		B = u
		goto t
	case 1:
		goto H
	default:
		goto w
	}
l:
	z = 0
	aD = m.G1
	aE = Fn14062(m, l3, l1+l2<<2, b+64, z, b+80, l2, v, aD+59483, z)
	a = m.M
	if aE < z {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		i = N
		goto I
	}
	aF = m.G31
	O = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < O {
		goto J
	}
	aG = m.G31
	*(*int32)(unsafe.Add(a, uint32(aG))) = O + 1
J:
	P = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	i = P
I:
	if 1 < uint32(l2) {
		e = i
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aH == 0 {
		au = l2
		goto o
	}
	A = l2 + 1
	if A == 2 {
		e = i
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+80+A<<2)))
	if aI == 0 {
		au = A
		goto o
	}
	e = i
	goto a
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	goto m
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto n
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	if B != 0 {
		e = B
		goto a
	}
	aJ = m.G31
	T = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < T {
		goto P
	}
	aK = m.G31
	*(*int32)(unsafe.Add(a, uint32(aK))) = T + 1
P:
	U = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	e = U
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	B = j
	goto t
x:
	V = g + 7131
	goto y
z:
	W = 2
	goto A
B:
	aS = m.Env.PyObject_GetAttr(m, F, X)
	a = m.M
	c = aS
	goto C
R:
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
h:
	Fn13761(m, c)
	a = m.M
	Fn13761(m, H)
	a = m.M
	ae = m.G1
	Fn13806(m, ae+59457, 612, ae+2690)
	a = m.M
	f = G
	goto s
u:
	H = d
	goto h
F:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483646), int32(0))
	a = m.M
	if l != 0 {
		goto R
	}
	goto u
p:
	aW = m.Env.PyList_Append(m, c, d)
	a = m.M
	if aW < 0 {
		goto u
	}
	goto b
	goto b
}
