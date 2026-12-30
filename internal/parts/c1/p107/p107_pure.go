//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p106"
	"math"
	"unsafe"
)

func Fn666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn683(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn670(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, ay, az, F, aA, aB, aC, aD, G, c, H, aE, d, aF, aG int32
	var aH, aI, I, aJ, J, r, K, s, t, L, N, u, O, aK, h, P int32
	var v, w, Q, aL, R, x, f, aM, aN, aO, n, y, S, z, T, aP int32
	var U, A, V, aQ, W, i, B, aR, C, aS, X, Y, Z, o, aa, ab int32
	var ac, D, aT, aU, ad, aV, aW, aX, ae, aY, aZ, a0, j, af, ag, a1 int32
	var ah, ai, p, aj, ak, g, al, am, a2, E, q, an, ao, a3, a4, k int32
	var ap, aq, ar, as, at, au, l, av, aw, e int32
	_, _ = a0, a4
	ax = m.G0
	b = ax - 32
	m.G0 = b
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(az)
	if ay == 0 {
		goto q
	}
	F = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G24
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 49784
s:
	m.Env.PyErr_SetString(m, aD, F+G)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
t:
	aE = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto k
	}
	J = 1
	if l1 == d {
		h = J
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= K {
		goto w
	}
	P = 0
x:
	C = P
l:
	if C == 0 {
		goto y
	}
u:
	aS = Fn683(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aS {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	av = Fn670(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	G = 49812
	goto s
f:
	Fn685(m, l1, l2, l3, 0)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[1])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	if D != aU {
		goto C
	}
B:
	ad = Fn676(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	g = ad
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto D
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a2)
	e = g
	goto a
g:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aR
	goto l
k:
	if I&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto E
	}
	B = 0
o:
	C = B
	goto l
b:
	P = h
	goto x
v:
	u = l1
F:
	if u == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto F
	}
	h = J
	goto b
w:
	s = r + 16
	t = K + -1
H:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(L == d)
	if L == d {
		h = N
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto H
	}
	h = N
	goto b
G:
	aK = m.G18
	h = base.B2i32(d == aK)
	goto b
E:
	w = d + 16
	Q = v
I:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aL {
		goto J
	}
	R = Q + -1
	if R != 0 {
		w = w + 4
		Q = R
		goto I
	}
	x = 0
K:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aO&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if S < 1 {
		goto c
	}
	z = y + 16
	T = S
M:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP == f {
		i = n
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	z = z + 4
	T = U
	goto M
J:
	B = 1
	goto o
d:
	B = i
	goto o
N:
	i = 0
	goto d
c:
	W = x + 1
	if W != v {
		x = W
		goto K
	}
	goto N
L:
	A = l1
O:
	if A == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if V != f {
		A = V
		goto O
	}
	i = n
	goto d
P:
	aQ = m.G18
	if f == aQ {
		i = n
		goto d
	}
	goto c
Q:
	Fn671(m, l0)
	a = m.M
	goto f
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[2])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn676(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[3])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	e = ah
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto S
	}
	ai = 1
T:
	p = Fn679(m, j, b|4, ai+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		g = p
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
S:
	ai = 2
	goto T
D:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = Fn684(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn670(m, l0, k, b+28, ap)
	a = m.M
	if k == ap {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq == 1 {
		e = au
		goto a
	}
	Fn674(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn674(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn683(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, b, v, h, w, x, y, z, A, B, C, j, D, e, f, k int32
	var l, E, F, G, d, i, H, n, o, p, c, g, q, r, s, t int32
	_ = G
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	v = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn679(m, d, b+8|4, -2147483648)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					o = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < o {
					} else {
						p = o + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = p
						if p != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
					if n != 0 {
						c = 0
					} else {
						c = -1
					}
				} else {
					i = 0
					H = m.Env.PyErr_Occurred(m)
					a = m.M
					if H == i {
						c = i
					} else {
						m.Env.PyErr_WriteUnraisable(m, l0)
						a = m.M
						c = i
					}
				}
			} else {
				j = 0
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
				D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				e = Fn666(m, D, b+8)
				a = m.M
				f = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if f == j {
					c = e
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < k {
						c = e
					} else {
						l = k + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = l
						if l != 0 {
							c = e
						} else {
							m.Env.X_Py_Dealloc(m, f)
							a = m.M
							c = e
						}
					}
				}
			}
		} else {
			A = Fn666(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn666(m, l0, b+4)
		a = m.M
		c = x
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	s = -1
	if c == s {
		t = s
	} else {
		t = 0
	}
	return t
}
func Fn1131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, g, l, L, n, o, h, p, q, r, i, s, t, N int32
	var j, e, c, u, O, v, w, x, y, z, A, B, C, k, D, E int32
	var d, F, G, H, I, f int32
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[5])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, L)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
e:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = I
	goto a
b:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
d:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		f = d
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		f = d
		goto a
	}
	H = e
	I = d
	goto e
f:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		H = b
		I = i
		goto e
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, O, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
c:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, K, e, c, int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		d = k
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn1217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn1232(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn1221(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[6])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn1232(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[6])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn1217(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn1217(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[8])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn1196(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn1507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn1522(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn1511(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[9])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, E, az, aA, aB, aC, F, c, G, aD, d, aE, aF int32
	var aG, aH, H, aI, I, r, J, s, t, K, L, u, N, aJ, h, O int32
	var v, w, P, aK, Q, x, f, aL, aM, aN, n, y, R, z, S, aO int32
	var T, A, U, aP, V, i, B, aQ, C, aR, W, X, Y, o, Z, aa int32
	var aS, ab, aT, ac, aU, aV, aW, ad, aX, aY, aZ, j, ae, af, a0, ag int32
	var ah, p, ai, aj, g, ak, al, a1, D, q, am, an, a2, a3, k, ao int32
	var ap, aq, ar, as, at, l, au, av, e int32
	_, _ = aZ, a3
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	if ax == 0 {
		goto q
	}
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G24
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 49784
s:
	m.Env.PyErr_SetString(m, aC, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aD = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aR = Fn1522(m, c)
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aR {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	au = Fn1511(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 49812
	goto s
f:
	Fn1524(m, l1, l2, l3)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[9])))
	if ab != aT {
		goto B
	}
	ac = Fn1516(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	e = g
	goto a
g:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aQ
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aJ = m.G18
	h = base.B2i32(d == aJ)
	goto b
D:
	w = d + 16
	P = v
H:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aK {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aP = m.G18
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn1512(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[10])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn1516(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[11])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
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
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	p = Fn1491(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		g = p
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = Fn1523(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn1511(m, l0, k, b+28, ao)
	a = m.M
	if k == ao {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 1 {
		e = at
		goto a
	}
	Fn1514(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn1514(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn1522(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn1507(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn1507(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[12])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn1491(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, W, b, X, s, t, y, Y, Z, e, l, aa, ab, ac, n, z int32
	var h, A, c, B, ad, u, ae, i, C, D, af, ag, ah, E, d, F int32
	var o, G, ai, H, aj, I, ak, al, j, J, K, L, N, v, O, g int32
	var P, am, p, w, Q, f, q, R, S, T, U, r, an, ao, ap, V int32
	var k int32
	var aq int64
	_, _ = ac, ap
	x = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	X = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == x {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 46718
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 95378
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, r+94797, b)
	a = m.M
a:
	V = m.G1
	Fn1645(m, V+46690, 29, V+2171)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
n:
	if e == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A + 1
o:
	c = h
e:
	B = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	u = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ad, u, ae)
	a = m.M
	if i == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		d = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	d = i
i:
	F = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == -1 {
		goto q
	}
	if 1073741823 < o {
		goto j
	}
	G = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if F == 0 {
		goto r
	}
	ai = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[16])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if I == 0 {
		goto s
	}
	ak = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	j = ak
t:
	if j != 0 {
		goto u
	}
	g = 31
b:
	P = m.G1
	Fn1645(m, P+46690, g, P+2171)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 0
	w = am
v:
	if 1073741823 < w {
		f = p
		goto f
	}
	Q = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		f = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = f
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		k = f
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = S
	if S != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto c
g:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto d
h:
	Y = m.G1
	Z = Fn1731(m, l3, l1+l2<<2, b+64, b+76, l2, s, Y+46718)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto n
	}
	if l2 != 0 {
		h = e
		goto d
	}
	if e != 0 {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+94797, b+32)
	a = m.M
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto h
q:
	v = 30
	if 1073741823 < o {
		g = v
		goto b
	}
	O = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = v
	goto b
r:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L <= 1073741823 {
		goto y
	}
	f = c
	goto f
p:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto k
	}
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, D, ag)
	a = m.M
	if ah != 0 {
		goto z
	}
	g = 30
	goto b
k:
	E = Fn1648(m, u)
	a = m.M
	if E != 0 {
		d = E
		goto i
	}
	g = 30
	goto b
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
s:
	al = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	j = al
	goto t
u:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		c = j
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		c = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = j
	goto e
y:
	N = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	p = c
	w = N
	goto v
}
func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, g, c, am, an, ao, ap, aq, h, B, ar, as, at, C, au, av int32
	var D, E, l, aw, F, G, s, ax, ay, t, b, k, d, az, aA, H int32
	var aB, u, I, v, J, K, w, x, L, N, aC, aD, aE, O, P, Q int32
	var R, S, y, T, n, U, V, aF, e, aG, W, X, aH, aI, aJ, Y int32
	var Z, aa, z, ab, aK, ac, o, ad, ae, i, j, p, q, af, ag, f int32
	var ah, ai, aL, aj, ak, r, A int32
	_, _ = at, aJ
	al = m.G0
	g = al - 32
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch am {
	case 0:
		goto o
	case 1:
		goto p
	default:
		A = 0
	}
i:
	m.G0 = g + 32
	return A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	A = r
	goto i
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL != 0 {
		goto q
	}
	r = 0
	goto c
d:
	if f == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		f = p
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		f = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
	goto d
b:
	if j == 0 {
		f = i
		goto d
	}
	p = i
	q = j
	goto j
f:
	d = t
r:
	if k != 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = m.G30
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az != aA {
		goto t
	}
	if H <= d {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aB+d<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		K = I
		w = u
		goto k
	}
	x = u
l:
	y = d + 1
	T = x
u:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	if n == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = Fn2111(m, aF, 1, 0)
	a = m.M
	if e != 0 {
		goto v
	}
	i = 0
	j = b
	goto b
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if l2 == s {
		i = s
		j = G
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = ay
	b = G
	k = ax
	goto f
o:
	an = m.G5
	if l2 == an {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	ao = m.G1
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+32934)
	a = m.M
	goto a
w:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = B + 85806
		ar = m.G37
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		at = m.Env.PyErr_Format(m, as, B+9457, g)
		a = m.M
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = m.G30
	if C == au {
		goto x
	}
	av = m.G31
	if C != av {
		goto y
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		E = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
z:
	t = 0
	b = h
	k = E
	goto f
y:
	l = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if l == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if F != 0 {
		t = -1
		b = l
		k = F
		goto f
	}
	p = 0
	q = l
	goto j
A:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		ac = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = aK
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	A = ac
	goto i
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		r = Q
		goto c
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	r = S
	goto c
s:
	L = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		y = d
		T = L
		goto u
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto e
	}
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn1841(m, N, aD)
	a = m.M
	if aE != 0 {
		goto C
	}
	i = 0
	j = b
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto l
t:
	if H <= d {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto l
	}
	K = J
	w = v
	goto k
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
v:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if W == 0 {
		X = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = X + 18571
		aH = m.G16
		aI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aJ = m.Env.PyErr_Format(m, aI, X+55760, g+16)
		a = m.M
		i = e
		j = b
		goto b
	}
	Y = m.Env.PySequence_Contains(m, W, e)
	a = m.M
	if Y < 0 {
		i = e
		j = b
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if Y != 1 {
		d = y
		goto r
	}
	goto A
q:
	aj = 0
	Fn2095(m, aj)
	a = m.M
	ak = m.G1
	Fn1806(m, ak+31976, 1029, ak+2056)
	a = m.M
	r = aj
	goto c
}
func Fn2165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, g, c, am, an, ao, ap, aq, h, B, ar, as, at, C, au, av int32
	var D, E, l, aw, F, G, s, ax, ay, t, b, k, d, az, aA, H int32
	var aB, u, I, v, J, K, w, x, L, N, aC, aD, aE, O, P, Q int32
	var R, S, y, T, n, U, V, aF, e, aG, W, X, aH, aI, aJ, Y int32
	var Z, aa, z, ab, aK, ac, o, ad, ae, i, j, p, q, af, ag, f int32
	var ah, ai, aL, aj, ak, r, A int32
	_, _ = at, aJ
	al = m.G0
	g = al - 32
	m.G0 = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch am {
	case 0:
		goto o
	case 1:
		goto p
	default:
		A = 0
	}
i:
	m.G0 = g + 32
	return A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	A = r
	goto i
a:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL != 0 {
		goto q
	}
	r = 0
	goto c
d:
	if f == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
j:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		f = p
		goto d
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		f = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
	goto d
b:
	if j == 0 {
		f = i
		goto d
	}
	p = i
	q = j
	goto j
f:
	d = t
r:
	if k != 0 {
		goto s
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = m.G30
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if az != aA {
		goto t
	}
	if H <= d {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aB+d<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		K = I
		w = u
		goto k
	}
	x = u
l:
	y = d + 1
	T = x
u:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	if n == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e = Fn2111(m, aF, 1, 0)
	a = m.M
	if e != 0 {
		goto v
	}
	i = 0
	j = b
	goto b
p:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	if l2 == s {
		i = s
		j = G
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	t = ay
	b = G
	k = ax
	goto f
o:
	an = m.G5
	if l2 == an {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	ao = m.G1
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+32934)
	a = m.M
	goto a
w:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = B + 85806
		ar = m.G37
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		at = m.Env.PyErr_Format(m, as, B+9457, g)
		a = m.M
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = m.G30
	if C == au {
		goto x
	}
	av = m.G31
	if C != av {
		goto y
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		E = 0
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
z:
	t = 0
	b = h
	k = E
	goto f
y:
	l = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if l == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if F != 0 {
		t = -1
		b = l
		k = F
		goto f
	}
	p = 0
	q = l
	goto j
A:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		ac = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = aK
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	A = ac
	goto i
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		r = Q
		goto c
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	r = S
	goto c
s:
	L = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if L != 0 {
		y = d
		T = L
		goto u
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto e
	}
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn1841(m, N, aD)
	a = m.M
	if aE != 0 {
		goto C
	}
	i = 0
	j = b
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	x = w
	goto l
t:
	if H <= d {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		x = v
		goto l
	}
	K = J
	w = v
	goto k
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
v:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if W == 0 {
		X = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = X + 18571
		aH = m.G16
		aI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aJ = m.Env.PyErr_Format(m, aI, X+55760, g+16)
		a = m.M
		i = e
		j = b
		goto b
	}
	Y = m.Env.PySequence_Contains(m, W, e)
	a = m.M
	if Y < 0 {
		i = e
		j = b
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if Y != 1 {
		d = y
		goto r
	}
	goto A
q:
	aj = 0
	Fn2095(m, aj)
	a = m.M
	ak = m.G1
	Fn1806(m, ak+31976, 1089, ak+2056)
	a = m.M
	r = aj
	goto c
}
func Fn2168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var am, k, c, an, ao, r, ap, aq, ar, d, D, as, at, au, E, F int32
	var av, aw, G, H, s, l, ax, I, J, t, ay, az, n, b, g, e int32
	var aA, aB, K, aC, u, L, v, N, O, w, x, P, Q, aD, aE, aF int32
	var R, S, T, U, V, y, W, o, X, Y, Z, aG, z, aH, j, aa int32
	var ab, aI, aJ, aK, ac, f, aL, ad, ae, af, A, ag, aM, ah, p, ai int32
	var aj, B, h, i, aN, ak, al, q, C int32
	_ = au
	am = m.G0
	k = am - 16
	m.G0 = k
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch an {
	case 0:
		goto o
	case 1:
		goto p
	default:
		C = 0
	}
i:
	m.G0 = k + 16
	return C
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	C = q
	goto i
a:
	Fn1763(m, i)
	a = m.M
	Fn1763(m, h)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aN != 0 {
		goto q
	}
	q = 0
	goto b
e:
	h = B
	i = 0
	goto a
c:
	e = n
r:
	if g != 0 {
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G30
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aA != aB {
		goto t
	}
	if K <= e {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aC+e<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		O = L
		w = u
		goto j
	}
	x = u
k:
	y = e + 1
	W = x
u:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	if o == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	Z = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[17])))
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[18])))
	aH = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aG, z, aH)
	a = m.M
	if j == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		f = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	f = j
l:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = m.Env.PyObject_IsInstance(m, aL, f)
	a = m.M
	if ad == -1 {
		h = f
		i = b
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if ad == 0 {
		e = y
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		ah = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + 1
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = aM
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = y
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = ah
	goto i
p:
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	if l2 == t {
		h = t
		i = J
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n = az
	b = J
	g = ay
	goto c
o:
	ao = m.G5
	if l2 == ao {
		goto x
	}
	r = 0
	if l2 == r {
		B = r
		goto e
	}
	ap = m.G1
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.Env.PyErr_SetString(m, ar, ap+32934)
	a = m.M
	B = r
	goto e
x:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		D = m.G1
		*(*int32)(unsafe.Add(a, uint32(k))) = D + 85806
		as = m.G37
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		au = m.Env.PyErr_Format(m, at, D+9457, k)
		a = m.M
		E = 0
		h = E
		i = E
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G30
	if F == av {
		goto y
	}
	aw = m.G31
	if F != aw {
		goto z
	}
y:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G <= 1073741823 {
		goto A
	}
	n = 0
	b = d
	g = 0
	goto c
z:
	s = 0
	l = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if l == s {
		B = s
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	if I == 0 {
		h = s
		i = l
		goto a
	}
	n = -1
	b = l
	g = I
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	H = 0
	n = H
	b = d
	g = H
	goto c
h:
	h = 0
	i = b
	goto a
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto n
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		q = T
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	q = V
	goto b
s:
	P = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if P != 0 {
		y = e
		W = P
		goto u
	}
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto d
	}
	aD = m.G25
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = Fn1841(m, Q, aE)
	a = m.M
	if aF == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	x = w
	goto k
t:
	if K <= e {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		x = v
		goto k
	}
	O = N
	w = v
	goto j
v:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto B
	}
	aI = m.G15
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, ab, aJ)
	a = m.M
	if aK == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	ac = Fn1813(m, z)
	a = m.M
	if ac != 0 {
		f = ac
		goto l
	}
	goto h
q:
	ak = 0
	Fn2095(m, ak)
	a = m.M
	al = m.G1
	Fn1806(m, al+31976, 1136, al+2056)
	a = m.M
	q = ak
	goto b
}
func Fn2332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn2348(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn2336(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn2348(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn2332(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn2332(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn2344(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn2549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[22])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn2565(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn2553(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[22])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn2565(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn2549(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn2549(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn2561(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn2962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, h, b, ao, ap, u, E, aq, ar, as, f, F, at, au, av, l int32
	var aw, ax, G, H, I, n, o, ay, J, K, L, az, g, v, e, aA int32
	var N, aB, w, O, x, P, Q, y, z, R, i, A, S, T, aC, aD int32
	var aE, j, U, V, W, X, Y, Z, p, aa, ab, q, ac, ad, aF, aG int32
	var ae, aH, aI, aJ, k, B, af, aK, ag, aL, C, ah, aM, aN, ai, aO int32
	var aj, aP, aQ, r, ak, al, c, d, s, aR, am, t, D int32
	_, _ = av, aJ
	an = m.G0
	h = an - 32
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ao {
	case 0:
		goto m
	case 1:
		goto n
	default:
		D = 0
	}
g:
	m.G0 = h + 32
	return D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2874(m, l0)
	a = m.M
	D = t
	goto g
a:
	Fn2844(m, c)
	a = m.M
	s = 0
	Fn2844(m, s)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aR == s {
		t = s
		goto b
	}
	am = m.G1
	Fn2972(m)
	a = m.M
	Fn2863(m, am+31976, d, am+2139)
	a = m.M
	t = s
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa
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
d:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if aG != 0 {
		goto o
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae + 22025
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, ae+55760, h+16)
	a = m.M
	c = p
	d = 126
	goto a
c:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		t = W
		goto b
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	t = Y
	goto b
j:
	S = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if S != 0 {
		Z = R
		p = i
		aa = S
		ab = A
		goto h
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		j = i
		goto c
	}
	aC = m.G25
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn2885(m, T, aD)
	a = m.M
	if aE != 0 {
		goto p
	}
	c = i
	d = 127
	goto a
e:
	aA = m.G30
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v != aA {
		goto q
	}
	if N <= g {
		j = e
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = *(*int32)(unsafe.Add(a, uint32(aB+g<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O < 1073741824 {
		Q = O
		y = w
		goto k
	}
	z = w
l:
	Z = g + 1
	p = e
	aa = z
	ab = 0
	goto h
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if L != 0 {
		R = K
		i = o
		A = L
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = K
	v = az
	e = o
	goto e
s:
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	if J != 0 {
		R = -1
		i = n
		A = J
		goto j
	}
	c = n
	d = I
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if l2 != 0 {
		goto r
	}
	c = o
	d = 126
	goto a
m:
	ap = m.G5
	if l2 == ap {
		goto t
	}
	u = 0
	E = 126
	if l2 == u {
		c = u
		d = E
		goto a
	}
	aq = m.G1
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.Env.PyErr_SetString(m, as, aq+32934)
	a = m.M
	c = u
	d = E
	goto a
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = F + 85806
		at = m.G37
		au = *(*int32)(unsafe.Add(a, uint32(at)))
		av = m.Env.PyErr_Format(m, au, F+9457, h)
		a = m.M
		c = 0
		d = 127
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = m.G30
	if l == aw {
		goto u
	}
	ax = m.G31
	if l != ax {
		goto v
	}
u:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		g = G
		v = l
		e = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	g = G
	v = l
	e = f
	goto e
v:
	I = 127
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto s
	}
	c = 0
	d = I
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
	z = y
	goto l
q:
	if N <= g {
		j = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		z = x
		goto l
	}
	Q = P
	y = x
	goto k
p:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto c
o:
	k = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if k == 0 {
		c = p
		d = 126
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		ag = B
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ag = aK
w:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ag
	aL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ah {
		ai = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ah + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	ai = aN
x:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ai
	aO = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aj {
		goto y
	}
	aP = m.G11
	*(*int32)(unsafe.Add(a, uint32(aP))) = aj + 1
y:
	aQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	D = k
	goto g
}
func Fn2989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, q, r, X, Y, Z, v, aa, w, ab, x, d, c, e int32
	var f, g, i, y, ac, ad, ae, af, ag, h, z, A, s, ah, ai, aj int32
	var ak, t, B, C, D, E, F, G, H, I, J, K, j, al, am, an int32
	var k, L, N, l, O, P, n, Q, R, o, S, T, U, p int32
	var V, ao, ap, aq int64
	_, _, _ = ag, ak, an
	u = 0
	W = m.G0
	b = W - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	q = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	if l3 == u {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	X = m.G1
	Y = Fn2959(m, l3, l1+l2<<2, b+64, b+96, 0, r, X+48831)
	a = m.M
	if -1 < Y {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = Z
o:
	if h == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if k == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	U = m.G1
	Fn2863(m, U+48809, 303, U+2139)
	a = m.M
	p = 0
f:
	m.G0 = b + 128
	return p
i:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 48831
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 24961
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+94797, b+16)
	a = m.M
	goto a
p:
	t = Fn2990(m, c, e, f, g, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto k
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto l
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		p = t
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		p = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = t
	goto f
h:
	if l2 != 0 {
		goto i
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 48831
	ah = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, s+84514, b)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v != 0 {
		d = v
		goto q
	}
	aa = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < w {
		goto r
	}
	ab = m.G12
	*(*int32)(unsafe.Add(a, uint32(ab))) = w + 1
r:
	x = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	d = x
q:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c != 0 {
		goto s
	}
	i = b + 64
g:
	y = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 48831
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, y+84514, b+48)
	a = m.M
	h = c
	goto o
s:
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if e == 0 {
		i = b + 64 | 4
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == 0 {
		i = b + 64 | 8
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g != 0 {
		goto p
	}
	i = b + 64 | 12
	goto g
}
func Fn3289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, U, b, u, n, o, v, p, w, V, W, x, X, y, Y, z int32
	var d, Z, q, aa, r, A, s, B, ab, C, ac, D, e, ad, ae, af int32
	var c, ag, E, ah, f, F, G, g, H, I, J, ai, K, aj, ak, L int32
	var h, al, am, an, i, N, O, j, P, Q, k, R, S, T, l int32
	var ao, ap int64
	_, _ = af, an
	t = 0
	U = m.G0
	b = U - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	u = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == t {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 17607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 24961
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, e+94797, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	T = m.G1
	Fn3246(m, T+17576, 17, T+2279)
	a = m.M
	l = 0
f:
	m.G0 = b + 96
	return l
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 17607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 24961
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, h+94797, b+32)
	a = m.M
	goto c
b:
	ag = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < E {
		goto o
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = E + 1
o:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = m.G5
	if 1073741823 < J {
		l = ai
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	aj = m.G5
	if K != 0 {
		l = aj
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = m.G5
	l = ak
	goto f
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	ab = m.G50
	C = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < C {
		goto r
	}
	ac = m.G50
	*(*int32)(unsafe.Add(a, uint32(ac))) = C + 1
r:
	D = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	c = D
	goto b
j:
	V = m.G1
	W = Fn3290(m, l3, l1+l2<<2, b+64, b+80, l2, n, V+17607)
	a = m.M
	if W < 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x != 0 {
		d = x
		goto s
	}
	X = m.G50
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < y {
		goto t
	}
	Y = m.G50
	*(*int32)(unsafe.Add(a, uint32(Y))) = y + 1
t:
	z = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	d = z
s:
	if 1 < uint32(l2) {
		c = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if Z == 0 {
		L = l2
		goto l
	}
	q = l2 + 1
	if q == 2 {
		c = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+80+q<<2)))
	if aa == 0 {
		L = q
		goto l
	}
	c = d
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto j
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto k
}
func Fn3295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, U, b, u, n, o, v, p, w, V, W, x, X, y, Y, z int32
	var d, Z, q, aa, r, A, s, B, ab, C, ac, D, e, ad, ae, af int32
	var c, ag, E, ah, f, F, G, g, H, I, J, ai, K, aj, ak, L int32
	var h, al, am, an, i, N, O, j, P, Q, k, R, S, T, l int32
	var ao, ap int64
	_, _ = af, an
	t = 0
	U = m.G0
	b = U - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	u = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == t {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 17607
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 24961
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, e+94797, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
e:
	T = m.G1
	Fn3246(m, T+17538, 24, T+2279)
	a = m.M
	l = 0
f:
	m.G0 = b + 96
	return l
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 17607
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 24961
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, h+94797, b+32)
	a = m.M
	goto c
b:
	ag = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < E {
		goto o
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = E + 1
o:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = m.G5
	if 1073741823 < J {
		l = ai
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	aj = m.G5
	if K != 0 {
		l = aj
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ak = m.G5
	l = ak
	goto f
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	ab = m.G50
	C = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < C {
		goto r
	}
	ac = m.G50
	*(*int32)(unsafe.Add(a, uint32(ac))) = C + 1
r:
	D = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	c = D
	goto b
j:
	V = m.G1
	W = Fn3290(m, l3, l1+l2<<2, b+64, b+80, l2, n, V+17607)
	a = m.M
	if W < 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x != 0 {
		d = x
		goto s
	}
	X = m.G50
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < y {
		goto t
	}
	Y = m.G50
	*(*int32)(unsafe.Add(a, uint32(Y))) = y + 1
t:
	z = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	d = z
s:
	if 1 < uint32(l2) {
		c = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if Z == 0 {
		L = l2
		goto l
	}
	q = l2 + 1
	if q == 2 {
		c = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+80+q<<2)))
	if aa == 0 {
		L = q
		goto l
	}
	c = d
	goto b
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	goto j
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	goto k
}
func Fn3343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn3358(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn3347(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[33])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn3358(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn3343(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn3343(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn3331(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn3489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[36])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn3504(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn3493(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[36])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn3504(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[37])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn3489(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn3489(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn3477(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn3644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[39])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn3659(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn3648(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[39])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn3659(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn3644(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn3644(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[41])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn3627(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn3788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[42])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn3803(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn3792(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[42])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn3803(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, y, j, z, A, B, k, C, e, f, l, n, D, E, F int32
	var d, i, G, o, p, q, r, s, g, h, t, u, c, v, w int32
	_ = F
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	y = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn3788(m, C, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == k {
		c = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		c = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = b + 16
	v = -1
	if c == v {
		goto f
	}
	w = 0
g:
	return w
b:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = h
	goto a
d:
	r = Fn3788(m, l0, b+4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		c = r
		goto a
	}
	g = s
	h = r
	goto b
e:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	F = m.Env.PyObject_GetOptionalAttr(m, l0, E, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto h
	}
	i = 0
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == i {
		c = i
		goto a
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
	c = i
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn3776(m, d, b+8|4, -2147483648)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	if o != 0 {
		g = o
		h = 0
		goto b
	}
	c = -1
	goto a
f:
	w = v
	goto g
}
func Fn4161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn4177(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn4165(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn4171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, ay, az, F, aA, aB, aC, aD, G, c, H, aE, d, aF, aG int32
	var aH, aI, I, aJ, J, r, K, s, t, L, N, u, O, aK, h, P int32
	var v, w, Q, aL, R, x, f, aM, aN, aO, n, y, S, z, T, aP int32
	var U, A, V, aQ, W, i, B, aR, C, aS, X, Y, Z, o, aa, ab int32
	var ac, D, aT, aU, ad, aV, aW, aX, ae, aY, aZ, a0, j, af, ag, a1 int32
	var ah, ai, p, aj, ak, g, al, am, a2, E, q, an, ao, a3, a4, k int32
	var ap, aq, ar, as, at, au, l, av, aw, e int32
	_, _ = a0, a4
	ax = m.G0
	b = ax - 32
	m.G0 = b
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(az)
	if ay == 0 {
		goto q
	}
	F = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G24
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 49784
s:
	m.Env.PyErr_SetString(m, aD, F+G)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
t:
	aE = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	if l1 == d {
		goto u
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if -1 < aG {
		goto g
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aH&64 == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if -1 < I {
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aJ&64 == 0 {
		goto k
	}
	J = 1
	if l1 == d {
		h = J
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= K {
		goto w
	}
	P = 0
x:
	C = P
l:
	if C == 0 {
		goto y
	}
u:
	aS = Fn4177(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aS {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	av = Fn4165(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	G = 49812
	goto s
f:
	Fn4179(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[46])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	if D != aU {
		goto C
	}
B:
	ad = Fn4171(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	g = ad
e:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto D
	}
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a2)
	e = g
	goto a
g:
	aR = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aR
	goto l
k:
	if I&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto E
	}
	B = 0
o:
	C = B
	goto l
b:
	P = h
	goto x
v:
	u = l1
F:
	if u == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto F
	}
	h = J
	goto b
w:
	s = r + 16
	t = K + -1
H:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(L == d)
	if L == d {
		h = N
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto H
	}
	h = N
	goto b
G:
	aK = m.G18
	h = base.B2i32(d == aK)
	goto b
E:
	w = d + 16
	Q = v
I:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aL {
		goto J
	}
	R = Q + -1
	if R != 0 {
		w = w + 4
		Q = R
		goto I
	}
	x = 0
K:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+84))
	if -1 < aN {
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aO&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if S < 1 {
		goto c
	}
	z = y + 16
	T = S
M:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP == f {
		i = n
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	z = z + 4
	T = U
	goto M
J:
	B = 1
	goto o
d:
	B = i
	goto o
N:
	i = 0
	goto d
c:
	W = x + 1
	if W != v {
		x = W
		goto K
	}
	goto N
L:
	A = l1
O:
	if A == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if V != f {
		A = V
		goto O
	}
	i = n
	goto d
P:
	aQ = m.G18
	if f == aQ {
		i = n
		goto d
	}
	goto c
Q:
	Fn4166(m, l0)
	a = m.M
	goto f
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[47])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn4171(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[48])))
	a0 = m.Env.PyObject_GetOptionalAttr(m, c, aZ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	e = ah
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto S
	}
	ai = 1
T:
	p = Fn4143(m, j, b|4, ai+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		g = p
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
S:
	ai = 2
	goto T
D:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a4 = Fn4178(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn4165(m, l0, k, b+28, ap)
	a = m.M
	if k == ap {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(at)
	au = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aq == 1 {
		e = au
		goto a
	}
	Fn4169(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn4169(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn4177(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, b, v, h, w, x, y, z, A, B, C, j, D, e, f, k int32
	var l, E, F, G, d, i, H, n, o, p, c, g, q, r, s, t int32
	_ = G
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	v = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[47])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn4143(m, d, b+8|4, -2147483648)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
					o = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < o {
					} else {
						p = o + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = p
						if p != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
					if n != 0 {
						c = 0
					} else {
						c = -1
					}
				} else {
					i = 0
					H = m.Env.PyErr_Occurred(m)
					a = m.M
					if H == i {
						c = i
					} else {
						m.Env.PyErr_WriteUnraisable(m, l0)
						a = m.M
						c = i
					}
				}
			} else {
				j = 0
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
				D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				e = Fn4161(m, D, b+8)
				a = m.M
				f = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if f == j {
					c = e
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < k {
						c = e
					} else {
						l = k + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = l
						if l != 0 {
							c = e
						} else {
							m.Env.X_Py_Dealloc(m, f)
							a = m.M
							c = e
						}
					}
				}
			}
		} else {
			A = Fn4161(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn4161(m, l0, b+4)
		a = m.M
		c = x
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	s = -1
	if c == s {
		t = s
	} else {
		t = 0
	}
	return t
}
func Fn4485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, af, z, ag, ah, ai, aj, A, e, B, ak, C, j, D, E, F int32
	var G, al, am, H, I, an, o, J, K, ao, f, b, ap, d, aq, ar int32
	var as, h, p, q, L, N, r, s, O, t, at, u, P, au, Q, v int32
	var R, w, x, S, T, y, U, av, c, k, aw, ax, V, l, i, W int32
	var X, Y, ay, Z, az, n, aa, ab, ac, aA, aB, aC, aD, ad, aE, g int32
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(af)
	if ae == 0 {
		goto i
	}
	z = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G24
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 49784
k:
	m.Env.PyErr_SetString(m, aj, z+A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
l:
	g = -1
b:
	return g
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
n:
	ak = Fn4501(m, e)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = C
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if ak != 0 {
		goto o
	}
m:
	al = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn4489(m, l0, H, l1, I)
	a = m.M
	switch an + I {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = az
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	ac = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10302
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 49812
	goto k
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = m.G5
	if Y != ay {
		n = Y
		goto r
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(Z)
	return Z
p:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if K == J {
		g = H
		goto b
	}
	ao = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G25
	if b == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(ap)))
	if b == d {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if -1 < ar {
		goto h
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if as&64 == 0 {
		goto h
	}
	if f == 0 {
		goto u
	}
	h = 1
	if b == f {
		c = h
		goto a
	}
	if b == d {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if p != 0 {
		goto v
	}
	q = b
w:
	if q == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if L != f {
		q = L
		goto w
	}
	c = h
a:
	k = c
e:
	V = k
y:
	if V == 0 {
		g = -1
		goto b
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(o)+88))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = i
	if l == i {
		g = i
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		g = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		g = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	return 0
h:
	aw = m.Env.PyErr_GivenExceptionMatches(m, b, f)
	a = m.M
	if aw != 0 {
		goto d
	}
	ax = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	V = ax
	goto y
u:
	Q = 1
	if b == d {
		c = Q
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if v == 0 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= R {
		goto A
	}
	k = 0
	goto e
x:
	at = m.G18
	if f == at {
		c = h
		goto a
	}
	u = b
B:
	if u == 0 {
		goto C
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if P != d {
		u = P
		goto B
	}
	c = h
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if !(1 <= N) {
		k = 0
		goto e
	}
	r = p + 16
	s = N + -1
D:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	t = base.B2i32(O == f) | base.B2i32(O == d)
	if t != 0 {
		c = t
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto D
	}
	c = t
	goto a
C:
	au = m.G18
	k = base.B2i32(d == au)
	goto e
z:
	y = b
E:
	if y == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if U != d {
		y = U
		goto E
	}
	c = Q
	goto a
A:
	w = v + 16
	x = R + -1
G:
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	T = base.B2i32(S == d)
	if S == d {
		c = T
		goto a
	}
	if x != 0 {
		w = w + 4
		x = x + -1
		goto G
	}
	c = T
	goto a
F:
	av = m.G18
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10334
	goto t
}
func Fn4495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, az, aA, F, aB, aC, aD, aE, G, c, H, aF, d, aG, aH int32
	var aI, aJ, I, aK, J, r, K, s, t, L, N, u, O, aL, h, P int32
	var v, w, Q, aM, R, x, f, aN, aO, aP, n, y, S, z, T, aQ int32
	var U, A, V, aR, W, i, B, aS, C, aT, X, Y, Z, o, aa, ab int32
	var ac, D, aU, aV, ad, aW, aX, aY, ae, aZ, a0, a1, j, af, ag, a2 int32
	var ah, ai, aj, p, ak, al, g, am, an, a3, E, q, ao, ap, a4, a5 int32
	var k, aq, ar, as, at, au, av, l, aw, ax, e int32
	_, _ = a1, a5
	ay = m.G0
	b = ay - 32
	m.G0 = b
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aA)
	if az == 0 {
		goto q
	}
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[50])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = m.G24
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aC == aB {
		goto r
	}
	G = 49784
s:
	m.Env.PyErr_SetString(m, aE, F+G)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
t:
	aF = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	if l1 == d {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if -1 < aH {
		goto g
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aI&64 == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if -1 < I {
		goto k
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aK&64 == 0 {
		goto k
	}
	J = 1
	if l1 == d {
		h = J
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= K {
		goto w
	}
	P = 0
x:
	C = P
l:
	if C == 0 {
		goto y
	}
u:
	aT = Fn4501(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Z
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Z {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aT {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	aw = Fn4489(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw != 1 {
		goto A
	}
	e = ax
	goto a
r:
	G = 49812
	goto s
f:
	Fn4503(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[51])))
	if D == aU {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	if D != aV {
		goto C
	}
B:
	ad = Fn4495(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	g = ad
e:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto D
	}
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a3)
	e = g
	goto a
g:
	aS = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aS
	goto l
k:
	if I&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto E
	}
	B = 0
o:
	C = B
	goto l
b:
	P = h
	goto x
v:
	u = l1
F:
	if u == 0 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if O != d {
		u = O
		goto F
	}
	h = J
	goto b
w:
	s = r + 16
	t = K + -1
H:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(L == d)
	if L == d {
		h = N
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto H
	}
	h = N
	goto b
G:
	aL = m.G18
	h = base.B2i32(d == aL)
	goto b
E:
	w = d + 16
	Q = v
I:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aM {
		goto J
	}
	R = Q + -1
	if R != 0 {
		w = w + 4
		Q = R
		goto I
	}
	x = 0
K:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto c
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aP&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto L
	}
	S = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if S < 1 {
		goto c
	}
	z = y + 16
	T = S
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aQ == f {
		i = n
		goto d
	}
	U = T + -1
	if U == 0 {
		goto c
	}
	z = z + 4
	T = U
	goto M
J:
	B = 1
	goto o
d:
	B = i
	goto o
N:
	i = 0
	goto d
c:
	W = x + 1
	if W != v {
		x = W
		goto K
	}
	goto N
L:
	A = l1
O:
	if A == 0 {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if V != f {
		A = V
		goto O
	}
	i = n
	goto d
P:
	aR = m.G18
	if f == aR {
		i = n
		goto d
	}
	goto c
Q:
	Fn4490(m, l0)
	a = m.M
	goto f
C:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[52])))
	if D == aX {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn4495(m, aY, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[53])))
	a1 = m.Env.PyObject_GetOptionalAttr(m, c, a0, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto R
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto Q
	}
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ah)
	e = ah
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto S
	}
	ai = 1
T:
	aj = 0
	p = Fn4463(m, j, b|4, ai+base.B2i32(l3 != aj)|-2147483648, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		g = p
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
S:
	ai = 2
	goto T
D:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == E {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a5 = Fn4502(m, a4, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	ar = Fn4489(m, l0, k, b+28, aq)
	a = m.M
	if k == aq {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar == 1 {
		e = av
		goto a
	}
	Fn4493(m, ar, av, 0)
	a = m.M
	e = au
	goto a
A:
	Fn4493(m, aw, ax, 0)
	a = m.M
	e = l
	goto a
}
func Fn4501(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, h, x, y, z, A, B, C, D, j, E, e, f, k int32
	var l, F, G, H, d, i, I, n, o, p, q, c, g, r, s, t int32
	var u int32
	_ = H
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	if h != x {
		z = m.G1
		A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
		if h != A {
			C = m.G1
			D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[52])))
			if h != D {
				F = m.G1
				G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
				H = m.Env.PyObject_GetOptionalAttr(m, l0, G, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = 0
					o = Fn4463(m, d, b+8|4, -2147483648, n)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
					p = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, d)
							a = m.M
						}
					}
					if o != 0 {
						c = n
					} else {
						c = -1
					}
				} else {
					i = 0
					I = m.Env.PyErr_Occurred(m)
					a = m.M
					if I == i {
						c = i
					} else {
						m.Env.PyErr_WriteUnraisable(m, l0)
						a = m.M
						c = i
					}
				}
			} else {
				j = 0
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
				E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				e = Fn4485(m, E, b+8)
				a = m.M
				f = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if f == j {
					c = e
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < k {
						c = e
					} else {
						l = k + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = l
						if l != 0 {
							c = e
						} else {
							m.Env.X_Py_Dealloc(m, f)
							a = m.M
							c = e
						}
					}
				}
			}
		} else {
			B = Fn4485(m, l0, b+4)
			a = m.M
			c = B
		}
	} else {
		y = Fn4485(m, l0, b+4)
		a = m.M
		c = y
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	t = -1
	if c == t {
		u = t
	} else {
		u = 0
	}
	return u
}
func Fn5349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, S, b, T, q, r, v, s, U, V, e, i, W, X, Y, j int32
	var w, c, Z, x, aa, y, ab, k, ac, ad, ae, z, A, af, f, B int32
	var C, ag, ah, g, D, ai, aj, d, E, F, l, ak, G, al, H, am int32
	var an, I, n, J, ao, K, ap, L, aq, ar, t, N, h, O, o, P int32
	var Q, R, p int32
	var as int64
	_, _ = Y, ae
	u = 0
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	T = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == u {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 68530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 95378
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+94797, b)
	a = m.M
a:
	R = m.G1
	Fn5134(m, R+68434, 284, R+2003)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
h:
	if f != 0 {
		goto m
	}
	h = 285
b:
	O = m.G1
	Fn5134(m, O+68434, h, O+2003)
	a = m.M
	o = 0
n:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		p = o
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
	goto d
o:
	af = m.Env.PyObject_GetAttr(m, c, x)
	a = m.M
	f = af
	goto h
p:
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
c:
	Z = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[56])))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if y == 0 {
		goto o
	}
	ab = m.T0[y].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	f = ab
	goto h
f:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	c = j
	goto c
g:
	s = 0
	U = m.G1
	V = Fn5294(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, U+68530, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V < s {
		goto p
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 68530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 95378
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+94797, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto g
m:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	ag = m.G5
	if f != ag {
		goto e
	}
	ah = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[57])))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, aj, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	l = 286
	if d == 0 {
		h = l
		goto b
	}
	ak = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[56])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(al)+76))
	if H == 0 {
		goto s
	}
	am = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, G, d)
	a = m.M
	I = am
t:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if I < 0 {
		goto u
	}
	if 1073741823 < n {
		goto e
	}
	J = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	ao = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[56])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if L == 0 {
		goto v
	}
	aq = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	t = aq
w:
	if t != 0 {
		o = t
		goto n
	}
	h = 287
	goto b
u:
	if 1073741823 < n {
		h = l
		goto b
	}
	N = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
	goto b
s:
	an = m.Env.PyObject_SetAttr(m, c, G, d)
	a = m.M
	I = an
	goto t
v:
	ar = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	t = ar
	goto w
}
func Fn5378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, X, b, Y, s, t, z, u, Z, aa, e, l, ab, ac, ad, n int32
	var A, h, B, c, C, ae, v, af, i, D, E, ag, ah, ai, F, d int32
	var G, o, H, aj, I, ak, J, al, am, j, K, L, N, O, w, P int32
	var g, Q, an, p, x, R, f, q, S, T, U, V, r, ao, ap, aq int32
	var W, k int32
	var ar int64
	_, _ = ad, aq
	y = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	Y = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	if l3 == y {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 46739
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 95378
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, r+94797, b)
	a = m.M
a:
	W = m.G1
	Fn5134(m, W+46729, 500, W+2003)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
n:
	if e == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
o:
	c = h
e:
	C = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[61])))
	af = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ae, v, af)
	a = m.M
	if i == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		d = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	d = i
i:
	G = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if G == -1 {
		goto q
	}
	if 1073741823 < o {
		goto j
	}
	H = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if G == 0 {
		goto r
	}
	aj = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[62])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if J == 0 {
		goto s
	}
	al = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	j = al
t:
	if j != 0 {
		goto u
	}
	g = 502
b:
	Q = m.G1
	Fn5134(m, Q+46729, g, Q+2003)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	p = 0
	x = an
v:
	if 1073741823 < x {
		f = p
		goto f
	}
	R = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		f = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = f
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		k = f
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto c
g:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	h = n
	goto d
h:
	u = 0
	Z = m.G1
	aa = Fn5294(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+46739, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < u {
		goto n
	}
	if l2 != 0 {
		h = e
		goto d
	}
	if e != 0 {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46739
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, l+94797, b+32)
	a = m.M
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto h
q:
	w = 501
	if 1073741823 < o {
		g = w
		goto b
	}
	P = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		g = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = w
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N <= 1073741823 {
		goto y
	}
	f = c
	goto f
p:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto k
	}
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, E, ah)
	a = m.M
	if ai != 0 {
		goto z
	}
	g = 501
	goto b
k:
	F = Fn5132(m, v)
	a = m.M
	if F != 0 {
		d = F
		goto i
	}
	g = 501
	goto b
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
s:
	am = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	j = am
	goto t
u:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		c = j
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		c = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = j
	goto e
y:
	O = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	p = c
	x = O
	goto v
}
func Fn5392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, W int32
	var u, X, g, k, v, l, w, Y, x, y, z, h, Z, A, n, o int32
	var p, aa, ab, q, B, ac, r, ad, ae, af, C, ag, ah, ai, aj, ak int32
	var al, am, D, an, ao, ap, E, aq, ar, F, as, at, au, av, aw, ax int32
	var G, ay, az, aA, aB, aC, aD, aE, aF, i, aG, H, I, aH, aI, c int32
	var J, b int32
	var aJ, aK, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G33
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G33
	if s != L {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G12
	if base.F64_ge(aK, aJ) == 0 {
		goto b
	}
	b = N
a:
	return b
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	return c
f:
	aI = m.G11
	c = aI
	goto d
g:
	aH = m.G12
	if -1 < I {
		c = aH
		goto d
	}
	goto f
e:
	aG = m.G12
	if i == 0 {
		c = aG
		goto d
	}
	if g&2 != 0 {
		goto k
	}
	H = i
l:
	I = H
	goto g
b:
	aF = m.G11
	return aF
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = aD - aE
	goto e
c:
	aC = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	b = aC
	goto a
i:
	V = m.G34
	if f != V {
		goto n
	}
	W = m.G12
	if l0 == l1 {
		b = W
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if u != X {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != k {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	Z = m.G12
	if h == 0 {
		c = Z
		goto d
	}
	if h == 1 {
		goto m
	}
	A = h<<2 + 8
	n = l0 + A
	o = l1 + A
	p = h
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	q = aa - ab
	if uint32(p) < 2 {
		i = q
		goto e
	}
	B = -4
	if q == 0 {
		n = n + B
		o = o + B
		p = p + -1
		goto r
	}
	i = q
	goto e
j:
	O = m.G34
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G12
	if base.F64_ge(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto b
	}
	b = Q
	goto a
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G12
	if base.F64_ge(d, float64(0)) == 0 {
		goto b
	}
	b = R
	goto a
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	S = m.G12
	if 1 < uint32(t) {
		b = S
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto b
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	return U
u:
	if t == 0 {
		goto b
	}
	T = m.G12
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = T
		goto a
	}
	goto v
n:
	aj = m.G20
	if f != aj {
		goto w
	}
	ak = m.G12
	if l0 == l1 {
		b = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G20
	if al != am {
		goto c
	}
	D = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if D != -1 {
		goto h
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto h
	}
	return 0
o:
	ac = m.G33
	if u != ac {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = m.G12
	if base.F64_le(e, base.F64_convert_i32_s(ad*(1-r&3))) != 0 {
		b = ae
		goto a
	}
	goto b
p:
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		goto f
	}
	Y = m.G12
	if uint32(l) < uint32(w) {
		c = Y
		goto d
	}
	x = 3
	y = int32(uint32(g) >> (uint(x) % 32))
	z = (y - int32(uint32(k)>>(uint(x)%32))) * (1 - l)
	if z != 0 {
		I = z
		goto g
	}
	h = y
	goto q
x:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto y
	}
	af = m.G12
	if base.F64_le(e, float64(0)) == 0 {
		goto b
	}
	b = af
	goto a
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(C) {
		goto b
	}
	ag = m.G12
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		b = ag
		goto a
	}
A:
	ai = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	return ai
z:
	ah = m.G12
	if C == 0 {
		b = ah
		goto a
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto A
w:
	aq = m.G35
	if f != aq {
		goto B
	}
	ar = m.G12
	if l0 == l1 {
		b = ar
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G35
	if F != as {
		goto C
	}
	at = Fn5394(m, l0, l1)
	a = m.M
	return at
h:
	ao = m.G11
	ap = m.G12
	if -1 < D {
		goto D
	}
	E = ao
E:
	return E
D:
	E = ap
	goto E
B:
	aw = m.G36
	if f != aw {
		goto c
	}
	ax = m.G12
	if l0 == l1 {
		b = ax
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = m.G36
	if G != ay {
		goto F
	}
	az = Fn5396(m, l0, l1)
	a = m.M
	return az
C:
	au = m.G36
	if F != au {
		goto c
	}
	av = Fn5395(m, l0, l1)
	a = m.M
	return av
F:
	aA = m.G35
	if G != aA {
		goto c
	}
	aB = Fn5397(m, l0, l1)
	a = m.M
	return aB
k:
	H = 0 - i
	goto l
}
func Fn7212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, Q, b, R, o, p, u, q, S, T, e, h, U, V, W, i int32
	var v, c, X, Y, Z, aa, j, ab, ac, ad, w, x, r, y, z, k int32
	var A, B, ae, af, d, C, D, ag, ah, ai, aj, E, F, G, H, ak int32
	var al, g, I, J, K, L, N, l, am, s, n, O, P, f int32
	var an int64
	_, _ = W, ad
	t = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	R = m.G1
	an = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	if l3 == t {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 63192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, j+94797, b)
	a = m.M
a:
	P = m.G1
	Fn7008(m, P+63163, 135, P+4278)
	a = m.M
	f = 0
b:
	m.G0 = b + 64
	return f
h:
	if 1073741823 < s {
		f = n
		goto b
	}
	O = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		f = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = n
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	s = am
	n = l
	goto h
p:
	N = m.G1
	Fn7008(m, N+63163, 137, N+4278)
	a = m.M
	if c == 0 {
		f = r
		goto b
	}
	l = r
	goto c
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 0 {
		goto q
	}
	if k <= 1073741823 {
		goto r
	}
	f = c
	goto b
s:
	r = 0
	y = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if y < r {
		goto p
	}
	z = y
	goto i
t:
	if e == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	X = m.G12
	if c == X {
		goto j
	}
	Y = m.G11
	if c == Y {
		goto j
	}
	Z = m.G5
	if c != Z {
		goto s
	}
j:
	aa = m.G12
	z = base.B2i32(c == aa)
	goto i
f:
	if l2 != 1 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	c = i
	goto d
g:
	q = 0
	S = m.G1
	T = Fn7196(m, l3, l1+l2<<2, b+56, q, b+52, l2, o, S+63192, q)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < q {
		goto t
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 63192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, h+94797, b+32)
	a = m.M
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
q:
	if 1073741823 < k {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
v:
	B = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483646), int32(0))
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto e
	}
	ag = m.G12
	if d == ag {
		goto l
	}
	ah = m.G11
	if d == ah {
		goto l
	}
	ai = m.G5
	if d != ai {
		goto w
	}
l:
	aj = m.G12
	F = base.B2i32(d == aj)
x:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto m
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	ak = m.G12
	al = m.G11
	if F != 0 {
		goto y
	}
	g = ak
z:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		l = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = I + 1
	l = g
	goto c
r:
	A = k + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	s = A
	n = c
	goto h
e:
	L = m.G1
	Fn7008(m, L+63163, 137, L+4278)
	a = m.M
	l = 0
	goto c
A:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
w:
	E = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if E < 0 {
		goto A
	}
	F = E
	goto x
y:
	g = al
	goto z
}
func Fn7252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, c, b, as, at, au, av, aw, e, F, ax, ay, az, k, aA, aB int32
	var G, H, l, aC, I, n, w, J, K, aD, f, x, d, aE, L, aF int32
	var y, N, z, O, P, A, B, Q, i, C, R, S, aG, aH, aI, j int32
	var T, U, V, W, X, Y, o, Z, aa, p, ab, ac, g, ad, aJ, ae int32
	var af, aK, aL, aM, aN, aO, ag, ah, ai, q, aj, ak, al, r, s, t int32
	var u, am, an, h, ao, ap, D, aP, aq, v, E int32
	_, _ = az, aM
	ar = m.G0
	c = ar - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto r
	case 1:
		goto s
	default:
		E = 0
	}
i:
	m.G0 = c + 32
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7019(m, l0)
	a = m.M
	E = v
	goto i
a:
	D = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aP == D {
		v = D
		goto b
	}
	aq = m.G1
	Fn7208(m)
	a = m.M
	Fn7008(m, aq+31976, 363, aq+4278)
	a = m.M
	v = D
	goto b
c:
	if h == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		h = u
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto c
e:
	if r == 0 {
		h = s
		goto c
	}
	t = r
	u = s
	goto j
k:
	r = al
	s = 0
	goto e
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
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
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if ae != 0 {
		goto u
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + 7379
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, af+55760, c+16)
	a = m.M
	r = o
	s = g
	goto e
d:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		v = V
		goto b
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	v = X
	goto b
n:
	R = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if R != 0 {
		Y = Q
		o = i
		Z = R
		aa = C
		goto l
	}
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		j = i
		goto d
	}
	aG = m.G25
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = Fn7031(m, S, aH)
	a = m.M
	if aI == 0 {
		al = i
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
g:
	aE = m.G30
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != aE {
		goto v
	}
	if L <= f {
		j = d
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aF+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N < 1073741824 {
		P = N
		A = y
		goto o
	}
	B = y
p:
	Y = f + 1
	o = d
	Z = B
	aa = 0
	goto l
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if l2 == w {
		r = n
		s = w
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K != 0 {
		Q = J
		i = n
		C = K
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = J
	x = aD
	d = n
	goto g
r:
	at = m.G5
	if l2 == at {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	au = m.G1
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+32934)
	a = m.M
	goto a
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = F + 85806
		ax = m.G37
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+9457, c)
		a = m.M
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G30
	if k == aA {
		goto x
	}
	aB = m.G31
	if k != aB {
		goto y
	}
x:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		f = G
		x = k
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	f = G
	x = k
	d = e
	goto g
y:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	if I != 0 {
		Q = -1
		i = l
		C = I
		goto n
	}
	t = l
	u = 0
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
	B = A
	goto p
v:
	if L <= f {
		j = d
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		B = z
		goto p
	}
	P = O
	A = z
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	ag = m.Env.PyObject_VectorcallMethod(m, aO, c+24, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if ag == 0 {
		al = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	E = ag
	goto i
}
func Fn7260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+94797, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn7008(m, S+6767, 410, S+4278)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 6886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24961
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+94797, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn7196(m, l3, y, b+56, t, b+72, l2, g, aa+6886, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn7196(m, l3, y, b+56, q, b+72, l2, g, V+6886, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn7261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, x, U, g, y, o, z, p, A, q, V, W, r, B, s int32
	var C, h, X, Y, Z, t, aa, ab, D, u, v, E, ac, F, G, w int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 57850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+94797, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn7008(m, S+57818, 433, S+4278)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24961
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+94797, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == 0 {
		e = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto r
	}
	w = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	t = 0
	aa = m.G1
	ab = Fn7196(m, l3, y, b+56, t, b+72, l2, g, aa+57850, t)
	a = m.M
	if ab < t {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	V = m.G1
	W = Fn7196(m, l3, y, b+56, q, b+72, l2, g, V+57850, q)
	a = m.M
	if W < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn7332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, c, b, as, at, au, av, aw, e, F, ax, ay, az, k, aA, aB int32
	var G, H, l, aC, I, n, w, J, K, aD, f, x, d, aE, L, aF int32
	var y, N, z, O, P, A, B, Q, i, C, R, S, aG, aH, aI, j int32
	var T, U, V, W, X, Y, o, Z, aa, p, ab, ac, g, ad, aJ, ae int32
	var af, aK, aL, aM, aN, aO, ag, ah, ai, q, aj, ak, al, r, s, t int32
	var u, am, an, h, ao, ap, D, aP, aq, v, E int32
	_, _ = az, aM
	ar = m.G0
	c = ar - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch as {
	case 0:
		goto r
	case 1:
		goto s
	default:
		E = 0
	}
i:
	m.G0 = c + 32
	return E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7019(m, l0)
	a = m.M
	E = v
	goto i
a:
	D = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aP == D {
		v = D
		goto b
	}
	aq = m.G1
	Fn7208(m)
	a = m.M
	Fn7008(m, aq+31976, 1004, aq+4278)
	a = m.M
	v = D
	goto b
c:
	if h == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
j:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		h = u
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto c
e:
	if r == 0 {
		h = s
		goto c
	}
	t = r
	u = s
	goto j
k:
	r = al
	s = 0
	goto e
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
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
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ad + 1
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if ae != 0 {
		goto u
	}
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af + 64058
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, af+55760, c+16)
	a = m.M
	r = o
	s = g
	goto e
d:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		v = V
		goto b
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	v = X
	goto b
n:
	R = m.T0[C].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if R != 0 {
		Y = Q
		o = i
		Z = R
		aa = C
		goto l
	}
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		j = i
		goto d
	}
	aG = m.G25
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = Fn7031(m, S, aH)
	a = m.M
	if aI == 0 {
		al = i
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
g:
	aE = m.G30
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != aE {
		goto v
	}
	if L <= f {
		j = d
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aF+f<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N < 1073741824 {
		P = N
		A = y
		goto o
	}
	B = y
p:
	Y = f + 1
	o = d
	Z = B
	aa = 0
	goto l
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	if l2 == w {
		r = n
		s = w
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K != 0 {
		Q = J
		i = n
		C = K
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = J
	x = aD
	d = n
	goto g
r:
	at = m.G5
	if l2 == at {
		goto w
	}
	if l2 == 0 {
		goto a
	}
	au = m.G1
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+32934)
	a = m.M
	goto a
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		F = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = F + 85806
		ax = m.G37
		ay = *(*int32)(unsafe.Add(a, uint32(ax)))
		az = m.Env.PyErr_Format(m, ay, F+9457, c)
		a = m.M
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G30
	if k == aA {
		goto x
	}
	aB = m.G31
	if k != aB {
		goto y
	}
x:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		f = G
		x = k
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	f = G
	x = k
	d = e
	goto g
y:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+112))
	if I != 0 {
		Q = -1
		i = l
		C = I
		goto n
	}
	t = l
	u = 0
	goto j
o:
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
	B = A
	goto p
v:
	if L <= f {
		j = d
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		B = z
		goto p
	}
	P = O
	A = z
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	ag = m.Env.PyObject_VectorcallMethod(m, aO, c+24, int32(-2147483646), int32(0))
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if ag == 0 {
		al = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	E = ag
	goto i
}
func Fn7594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, w, aa, x, p, q, y, r, z, ab, ac, A, g, B, s int32
	var ad, h, ae, af, ag, i, C, D, j, E, t, u, F, k, G, e int32
	var ah, H, v, ai, I, aj, c, ak, J, K, L, al, am, an, l, N int32
	var O, P, ao, Q, R, S, T, U, d, n, V, W, o, X, Y, f int32
	var ap int64
	_, _, _ = ag, ak, an
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ap = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 74495
	ak = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	J = c + 7248
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 1 {
		goto q
	}
	K = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	if l2 < 1 {
		goto s
	}
	L = c + 24961
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, c+94797, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	P = m.G1
	Fn7540(m, P+72206, 44, P+1033)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
j:
	if -1 < Q {
		goto u
	}
	R = m.G1
	Fn7540(m, R+72206, 45, R+1033)
	a = m.M
	d = 0
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		f = d
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		f = d
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = d
	goto b
v:
	ao = m.Env.PyObject_SetAttr(m, v, H, e)
	a = m.M
	Q = ao
	goto j
c:
	ah = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[74])))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ai)+76))
	if I == 0 {
		goto v
	}
	aj = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, v, H, e)
	a = m.M
	Q = aj
	goto j
g:
	switch l2 + -1 {
	case 0:
		t = 0
		goto l
	case 1:
		goto w
	default:
		goto n
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
h:
	ab = m.G1
	ac = Fn7595(m, l3, l1+l2<<2, b+56, b+72, l2, p, ab+74495)
	a = m.M
	if ac < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A != 0 {
		s = A
		goto x
	}
	g = *(*int32)(unsafe.Add(a, uint32(x)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	s = g
x:
	if l2 != 0 {
		e = s
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad != 0 {
		e = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+94797, b+32)
	a = m.M
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	goto h
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	if t != 0 {
		e = t
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)+8))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	e = k
	goto c
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	t = j
	goto l
o:
	J = c + 7675
	goto p
q:
	K = 1
	goto r
s:
	L = c + 95378
	goto t
u:
	S = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		d = S
		goto k
	}
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(U))) = T + 1
	d = U
	goto k
}
func Fn7929(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, e, I, J, K, L, N, O, s, f, P, Q, R int32
	var S, T, U, t, g, V, W, X, Y, Z, aa, u, h, ab, ac, ad int32
	var ae, af, ag, v, l, ah, ai, aj, ak, al, w, i, am, an, ao, ap int32
	var aq, ar, x, j, as, at, au, av, aw, ax, y, n, ay, az, aA, aB int32
	var aC, z, k, aD, aE, aF, aG, aH, aI, A, d, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, B, C, D, p, E, q, F, G, o int32
	H = m.G0
	b = H - 64
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	e = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	s = Fn7942(m, b+44, b+48, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = s
	if s == 0 {
		goto a
	}
	f = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	t = Fn7942(m, b+40, b+48, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	u = Fn7942(m, b+36, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	v = Fn7942(m, b+32, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[94])))
	w = Fn7942(m, b+28, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	x = Fn7942(m, b+24, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	y = Fn7942(m, b+20, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	z = Fn7942(m, b+16, b+48, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107]))) = z
	if z == 0 {
		goto a
	}
	k = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	A = Fn7942(m, b+12, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	B = Fn7942(m, b+8, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))) = B
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		o = 0
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	p = 0
	if D == p {
		G = p
		goto c
	}
	o = p
b:
	m.G0 = b + 64
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = G
	goto b
a:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		o = r
		goto b
	}
	q = -1
	F = E + q
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		o = q
		goto b
	}
	G = q
	goto c
}
func Fn8393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, o, p, v, V, W, c, h, X, Y, Z, i, w int32
	var d, aa, f, ab, ac, x, y, z, ad, ae, e, j, af, ag, ah, A int32
	var B, q, C, D, r, ai, aj, g, k, E, F, G, s, t, H, I int32
	var l, n, J, K, L, N, O, P, Q, R, S int32
	var ak int64
	_, _ = Z, ah
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	if l3 == u {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 16084
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+94797, b)
	a = m.M
a:
	S = m.G1
	Fn8063(m, S+16061, 776, S+1558)
	a = m.M
e:
	m.G0 = b + 80
	return 0
b:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
j:
	P = m.G1
	Fn8063(m, P+16061, 781, P+1558)
	a = m.M
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	L = m.G1
	Fn8063(m, L+16061, l, L+1558)
	a = m.M
	if e == 0 {
		goto b
	}
	goto k
p:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto l
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	if D != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	ai = m.G68
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = Fn8056(m, aj, b+68, -2147483647)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == r {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if g != 0 {
		goto q
	}
	G = m.G1
	Fn8063(m, G+16061, 782, G+1558)
	a = m.M
	goto k
r:
	if c == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
d:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = m.Env.PyObject_Str(m, aa)
	a = m.M
	if f == 0 {
		goto j
	}
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[121])))
	x = m.Env.PyObject_Format(m, f, ac)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto m
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	if x == 0 {
		goto j
	}
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[122])))
	e = Fn8250(m, b+76, ae)
	a = m.M
	if e != 0 {
		goto p
	}
	l = 781
	goto c
h:
	if l2 != 1 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	d = i
	goto d
i:
	V = m.G1
	W = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+16084)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W < 0 {
		goto r
	}
	if l2 != 0 {
		d = c
		goto d
	}
	if c != 0 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 16084
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+94797, b+32)
	a = m.M
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto i
q:
	s = 0
	Fn8097(m, g, s, s, s)
	a = m.M
	t = 782
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		l = t
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		l = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = t
	goto c
}
func Fn8491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, T, b, U, p, q, v, V, W, f, k, X, Y, Z, l, w int32
	var e, aa, x, ab, y, ac, n, ad, ae, af, z, A, ag, d, ah, ai int32
	var B, aj, C, ak, al, r, am, D, an, E, ao, ap, c, F, aq, ar int32
	var as, at, G, H, I, J, au, av, i, K, L, s, t, N, h, O int32
	var P, g, o, Q, R, S, j int32
	var aw int64
	_, _ = Z, af
	u = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	U = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == u {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 47144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 95378
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+94797, b)
	a = m.M
a:
	S = m.G1
	Fn8063(m, S+47025, 2117, S+1558)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
h:
	if d == 0 {
		goto n
	}
	ah = m.G5
	if d == ah {
		goto o
	}
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[125])))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if C == 0 {
		goto p
	}
	ak = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	r = ak
q:
	if r != 0 {
		h = r
		goto c
	}
	s = 0
	t = 2134
i:
	Fn8022(m, s)
	a = m.M
	N = m.G1
	Fn8063(m, N+47025, t, N+1558)
	a = m.M
	h = 0
c:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		g = h
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		g = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		j = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		j = g
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		j = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = g
	goto b
r:
	ag = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	d = ag
	goto h
s:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aa = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[123])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if y == 0 {
		goto r
	}
	ac = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	d = ac
	goto h
f:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	e = l
	goto e
g:
	V = m.G1
	W = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, p, V+47144)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W < 0 {
		goto s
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+94797, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto g
n:
	L = m.G1
	Fn8063(m, L+47025, 2132, L+1558)
	a = m.M
	g = 0
	goto d
o:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[124])))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	c = ao
w:
	F = 2135
	if c != 0 {
		goto x
	}
	s = 0
	t = F
	goto i
p:
	al = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	r = al
	goto q
v:
	ap = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	c = ap
	goto w
x:
	aq = m.G12
	if c == aq {
		goto j
	}
	ar = m.G11
	if c == ar {
		goto j
	}
	as = m.G5
	if c != as {
		goto y
	}
j:
	at = m.G12
	H = base.B2i32(c == at)
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	au = m.G12
	av = m.G11
	if H != 0 {
		goto A
	}
	i = au
B:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		h = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	h = i
	goto c
y:
	G = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if G < 0 {
		s = c
		t = F
		goto i
	}
	H = G
	goto z
A:
	i = av
	goto B
}
func Fn8522(m *base.Module) int32 {
	a := m.M
	var z, b, n, g, c, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, o, d, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, p, i, ai, aj, ak, al, q, e int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, r, f, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, s, h, aI, aJ, aK, aL, aM, aN int32
	var t, u, v, k, w, l, x, y, j int32
	var aO, aP, aQ int64
	z = m.G0
	b = z - 96
	m.G0 = b
	n = -1
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		j = n
		goto b
	}
	c = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	o = Fn8531(m, b+28, b+32, Q, R, S, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = o
	if o == 0 {
		goto a
	}
	d = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	p = Fn8531(m, b+24, b+32, af, ag, ah, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))) = p
	if p == 0 {
		goto a
	}
	i = m.G1
	aO = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	q = Fn8531(m, b+20, b+32, aj, ak, al, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153]))) = q
	if q == 0 {
		goto a
	}
	e = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	aP = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aP
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	r = Fn8531(m, b+16, b+32, av, au, at, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	aQ = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aQ
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	s = Fn8531(m, b+12, b+32, aG, aF, aE, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	t = Fn8531(m, b+8, b+32, aL, aM, aN, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173]))) = t
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		j = 0
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	k = 0
	if v == k {
		y = k
		goto c
	}
	j = k
b:
	m.G0 = b + 96
	return j
c:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = y
	goto b
a:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		j = n
		goto b
	}
	l = -1
	x = w + l
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		j = l
		goto b
	}
	y = l
	goto c
}
func Fn8616(m *base.Module, l0 int32) float64 {
	a := m.M
	var aO, aa, b, aP, ab, j, u, aQ, d, f, g, ac, ad, q, ae, af int32
	var h, i, ag, v, ah, e, aR, aS, aT, aU, ai, aV, aj, aW, k, ak int32
	var aX, aY, aZ, a0, al, w, am, an, ao, ap, x, r, a1, s, a2, a3 int32
	var a4, y, z, aq, ar, A, as, at, a5, au, av, t, a6, B, C, D int32
	var E, aw, F, G, H, ax, I, l, ay, J, K, az, aA, L, a7, n int32
	var N, O, P, Q, aB, R, S, T, aC, U, o, aD, V, W, aE, aF int32
	var X, a8, a9, p, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, Y, Z, ba, c float64
	aO = m.G0
	aa = 64
	b = aO - aa
	m.G0 = b
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aP&aa == 0 {
		goto g
	}
	ab = 0
	j = m.Env.PyUnicode_AsUTF8AndSize(m, l0, b+12)
	a = m.M
	u = ab - j
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = ab
h:
	f = j + d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(g+-9) < 5 {
		goto d
	}
	if g == 32 {
		goto d
	}
	ac = j + aQ
	ad = ac + -1
	if uint32(ad) <= uint32(f) {
		h = ac
		goto e
	}
	q = ad
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32(ae+-9) < 5 {
		goto j
	}
	if ae != 32 {
		goto k
	}
j:
	af = q + -1
	if uint32(f) < uint32(af) {
		q = af
		goto i
	}
	h = f + 1
e:
	i = h + u - d
	if i < 1 {
		goto a
	}
	ag = base.B2i32(g == 43) | base.B2i32(g == 45)
	v = h - ag + u
	ah = v + -3
	e = j + ag + d
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch aR + -46 {
	case 0, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11:
		goto l
	default:
	case 27, 59:
		goto m
	case 32, 64:
		goto n
	}
a:
	p = m.Env.PyFloat_FromString(m, l0)
	a = m.M
	if p != 0 {
		goto o
	}
	c = float64(-1)
b:
	m.G0 = b + 64
	return c
g:
	ba = Fn8634(m, l0)
	a = m.M
	c = ba
	goto b
d:
	d = d + 1
	goto h
k:
	h = q + 1
	goto e
l:
	al = 1
	if al < i {
		goto p
	}
	w = al
q:
	am = w & 3
	an = 0
	if i < 4 {
		aq = an
		ar = an
		goto r
	}
	ao = 0
	ap = ao
	x = ao
s:
	r = f + x
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = 95
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	y = ap + base.B2i32(a1 != s) + base.B2i32(a2 != s) + base.B2i32(a3 != s) + base.B2i32(a4 != s)
	z = x + 4
	if w&2147483644 != z {
		ap = y
		x = z
		goto s
	}
	if am == 0 {
		t = y
		goto t
	}
	aq = y
	ar = z
r:
	A = j + ar + d
	as = aq
	at = am
u:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	au = as + base.B2i32(a5 != 95)
	av = at + -1
	if av != 0 {
		A = A + 1
		as = au
		at = av
		goto u
	}
	t = au
t:
	if h-t+u != d {
		goto v
	}
	aL = m.Env.PyOS_string_to_double(m, f, b+60, int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a6 != h {
		Y = aL
		goto c
	}
	c = aL
	goto b
m:
	if uint32(v-d) < 3 {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	ai = 223
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	aj = base.B2i32(aU&ai == 78) & base.B2i32(aV&ai == 70)
	if ah != d {
		goto f
	}
	if aj == 0 {
		goto f
	}
	if g == 45 {
		goto w
	}
	aJ = math.Float64frombits(uint64(0x7ff0000000000000))
x:
	c = aJ
	goto b
n:
	if ah != d {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if aS&223 != 65 {
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	if aT&-33&255 != 78 {
		goto a
	}
	if g == 45 {
		goto y
	}
	aI = math.Float64frombits(uint64(0x7ff8000000000000))
z:
	c = aI
	goto b
y:
	aI = math.Float64frombits(uint64(0xfff8000000000000))
	goto z
f:
	if v+-8 != d {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	k = 223
	ak = 73
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+7))))
	if aj&(base.B2i32(aW&k == ak)&base.B2i32(aX&k == 78)&base.B2i32(aY&k == ak)&base.B2i32(aZ&k == 84)&base.B2i32(a0&k == 89)) != 1 {
		goto a
	}
	if g == 45 {
		goto A
	}
	aK = math.Float64frombits(uint64(0x7ff0000000000000))
B:
	c = aK
	goto b
w:
	aJ = math.Float64frombits(uint64(0xfff0000000000000))
	goto x
A:
	aK = math.Float64frombits(uint64(0xfff0000000000000))
	goto B
p:
	w = i
	goto q
c:
	if base.F64_ne(Y, float64(-1)) != 0 {
		goto a
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 != 0 {
		c = float64(-1)
		goto b
	}
	goto a
v:
	if 39 < uint32(t) {
		goto C
	}
	C = f
	E = b + 16
	F = i
	H = 0
	I = 1
	B = C
	D = E
	aw = F
	G = H
	ax = I
D:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(l)
	ay = 95
	J = base.B2i32(l == ay) | base.B2i32(l == 46) | base.B2i32(l&223 == 69)
	K = D + base.B2i32(l != ay)
	az = aw + -1
	if az != 0 {
		C = B + 1
		E = K
		F = az
		H = ax&J | G
		I = J
		B = C
		D = E
		aw = F
		G = H
		ax = I
		goto D
	}
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(aA)
	if G|J != 0 {
		goto E
	}
	L = K
F:
	if L == 0 {
		goto a
	}
	aM = m.Env.PyOS_string_to_double(m, b+16, b+60, int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a7 != L {
		Y = aM
		goto c
	}
	c = aM
	goto b
C:
	n = m.Env.PyMem_Malloc(m, t+1)
	a = m.M
	if n == 0 {
		goto a
	}
	O = f
	Q = n
	R = i
	T = 0
	U = 1
	N = O
	P = Q
	aB = R
	S = T
	aC = U
G:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(o)
	aD = 95
	V = base.B2i32(o == aD) | base.B2i32(o == 46) | base.B2i32(o&223 == 69)
	W = P + base.B2i32(o != aD)
	aE = aB + -1
	if aE != 0 {
		O = N + 1
		Q = W
		R = aE
		T = aC&V | S
		U = V
		N = O
		P = Q
		aB = R
		S = T
		aC = U
		goto G
	}
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aF)
	if S|V != 0 {
		goto H
	}
	X = W
I:
	if X != 0 {
		goto J
	}
	m.Env.PyMem_Free(m, n)
	a = m.M
	goto a
E:
	L = aA
	goto F
J:
	aN = m.Env.PyOS_string_to_double(m, n, b+60, int32(0))
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	m.Env.PyMem_Free(m, n)
	a = m.M
	if a8 == X {
		c = aN
		goto b
	}
	Y = aN
	goto c
H:
	X = aF
	goto I
o:
	Z = *(*float64)(unsafe.Add(a, uint32(p)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		c = Z
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		c = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = Z
	goto b
}
func Fn8695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, V, b, W, x, y, B, X, Y, d, p, Z, aa, ab, q, C int32
	var c, ac, D, ad, E, ae, r, af, ag, ah, F, G, ai, s, e, aj int32
	var H, ak, I, al, am, g, h, an, J, ao, K, ap, aq, i, ar, L int32
	var as, N, at, au, t, O, P, f, u, z, j, k, l, n, Q, R int32
	var v, w, S, T, U, o int32
	var av int64
	_, _ = ab, ah
	A = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	W = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == A {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 83668
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, r+94797, b)
	a = m.M
a:
	U = m.G1
	Fn8610(m, U+83411, 42, U+2627)
	a = m.M
	o = 0
b:
	m.G0 = b + 80
	return o
g:
	e = 0
	if s == e {
		j = e
		k = e
		l = e
		n = e
		goto c
	}
	aj = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[176])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if I == 0 {
		goto j
	}
	al = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	g = al
k:
	h = 0
	if g == h {
		j = h
		k = h
		l = h
		n = h
		goto c
	}
	an = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[177])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if K == 0 {
		goto l
	}
	ap = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	i = ap
m:
	if i != 0 {
		goto n
	}
	O = 0
o:
	P = 0
	j = O
	k = P
	l = P
	n = g
c:
	Fn8597(m, s)
	a = m.M
	Fn8597(m, n)
	a = m.M
	Fn8597(m, j)
	a = m.M
	Fn8597(m, l)
	a = m.M
	Fn8597(m, k)
	a = m.M
	Q = m.G1
	Fn8610(m, Q+83411, 43, Q+2627)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		o = e
		goto b
	}
	v = R
	w = e
p:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < S {
		o = w
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	if T != 0 {
		o = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = w
	goto b
q:
	ai = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	s = ai
	goto g
r:
	if d == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[175])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if E == 0 {
		goto q
	}
	ae = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	s = ae
	goto g
e:
	if l2 != 1 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto d
f:
	X = m.G1
	Y = Fn8688(m, l3, l1+l2<<2, b+64, b+76, l2, x, X+83668)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto r
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 83668
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, p+94797, b+32)
	a = m.M
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	v = c
	w = u
	goto p
j:
	am = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	g = am
	goto k
l:
	aq = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	i = aq
	goto m
v:
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f != 0 {
		goto w
	}
	j = i
	k = 0
	l = t
	n = g
	goto c
n:
	ar = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[178])))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if N == 0 {
		goto x
	}
	at = m.T0[N].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	t = at
y:
	if t != 0 {
		goto v
	}
	O = i
	goto o
x:
	au = m.Env.PyObject_GetAttr(m, c, L)
	a = m.M
	t = au
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u != 0 {
		goto u
	}
	z = 0
	j = z
	k = f
	l = z
	n = z
	goto c
}
func Fn8826(m *base.Module) int32 {
	a := m.M
	var T, b, l, U, n, o, V, p, q, e, W, X, r, f, Y, Z int32
	var s, c, aa, ab, ac, t, g, ad, ae, u, h, af, ag, v, i, ah int32
	var ai, w, j, aj, ak, x, y, al, z, A, B, C, am, D, an, E int32
	var d, ao, ap, F, G, aq, H, I, ar, as, J, at, au, K, L, N int32
	var k, av, O, P, aw, Q, ax, ay, R, S int32
	var az, aA, aB, aC int64
	T = m.G0
	b = T - 16
	m.G0 = b
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	p = m.G5
	q = m.Env.PySlice_New(m, p, V, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182]))) = q
	if q == 0 {
		goto a
	}
	e = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))) = s
	if s == 0 {
		goto a
	}
	c = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	z = m.G5
	A = m.Env.PySlice_New(m, z, al, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[204]))) = C
	if C == 0 {
		goto a
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	D = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[206]))) = E
	if E == 0 {
		goto a
	}
	d = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	F = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[211])))
	H = m.G5
	I = m.Env.PySlice_New(m, H, aq, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[212]))) = I
	if I == 0 {
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = m.G1
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[213]))) = J
	if J == 0 {
		goto a
	}
	at = m.G11
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = m.G1
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[214]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[216]))) = N
	if N == 0 {
		goto a
	}
	k = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aC = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[220]))) = Q
	if Q == 0 {
		goto a
	}
	ax = m.G12
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = m.G1
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[221]))) = R
	if R != 0 {
		S = 0
		goto b
	}
a:
	S = -1
b:
	m.G0 = b + 16
	return S
}
func Fn9045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ai, d, aj, j, g, v, ak, al, am, w, an, ao, x, y, k, ap int32
	var z, b, o, A, e, aq, ar, B, as, p, C, q, D, r, E, s int32
	var F, G, at, au, av, H, I, J, K, L, N, O, l, P, Q, h int32
	var R, S, aw, ax, c, T, U, ay, az, aA, aB, V, W, X, Y, aC int32
	var Z, aD, aa, aE, ab, aF, aG, t, i, n, ac, ad, ae, af, u, aH int32
	var ag, f, ah int32
	_ = am
	ai = m.G0
	d = ai - 16
	m.G0 = d
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aj != 0 {
		ah = 0
		goto n
	}
	if l2 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g != 0 {
		goto o
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 85806
	ak = m.G37
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+9457, d)
	a = m.M
a:
	u = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aH == u {
		f = u
		goto b
	}
	ag = m.G1
	Fn9167(m)
	a = m.M
	Fn9023(m, ag+31976, 768, ag+2340)
	a = m.M
	f = u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9051(m, l0)
	a = m.M
	ah = f
n:
	m.G0 = d + 16
	return ah
o:
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = m.G30
	if w == an {
		goto p
	}
	ao = m.G31
	if w != ao {
		goto q
	}
p:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		y = 0
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	y = 0
r:
	b = g
	o = y
	A = 0
s:
	e = A
t:
	if o != 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = m.G30
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aq != ar {
		goto v
	}
	if B <= e {
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(as+e<<2)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C < 1073741824 {
		r = p
		E = C
		goto f
	}
	s = p
g:
	N = s
	O = e + 1
w:
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = N
	if l == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = R + 1
x:
	S = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	c = m.Env.PyObject_VectorcallMethod(m, ax, d+8, int32(-2147483646), int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if c == 0 {
		t = b
		goto e
	}
	ay = m.G12
	if c == ay {
		goto i
	}
	az = m.G11
	if c == az {
		goto i
	}
	aA = m.G5
	if c != aA {
		goto y
	}
i:
	aB = m.G12
	W = base.B2i32(c == aB)
z:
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
	if W == 0 {
		e = O
		goto t
	}
	aC = m.G12
	Z = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Z {
		goto A
	}
	aD = m.G12
	*(*int32)(unsafe.Add(a, uint32(aD))) = Z + 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = m.G12
	if 1073741823 < aa {
		f = aE
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	aF = m.G12
	if ab != 0 {
		f = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aG = m.G12
	f = aG
	goto b
k:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if i == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
e:
	i = 0
	n = t
	goto k
q:
	k = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if k == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ap)+112))
	if z == 0 {
		t = k
		goto e
	}
	b = k
	o = z
	A = -1
	goto s
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	J = m.G11
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		f = J
		goto b
	}
	L = m.G11
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	f = L
	goto b
u:
	F = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if F != 0 {
		N = F
		O = e
		goto w
	}
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto c
	}
	at = m.G25
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = Fn9061(m, G, au)
	a = m.M
	if av == 0 {
		t = b
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
	s = r
	goto g
v:
	if B <= e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		s = q
		goto g
	}
	r = q
	E = D
	goto f
y:
	V = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if V < 0 {
		i = c
		n = b
		goto k
	}
	W = V
	goto z
}
func Fn9249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, y, X, k, z, r, A, s, B, Y, Z, t, C, u, D int32
	var l, aa, ab, ac, ad, ae, E, v, w, F, af, G, H, x, d, e int32
	var ag, ah, ai, aj, I, g, h, f, n, J, K, L, c, N, O, P int32
	var Q, i, o, ak, al, am, p, R, S, q, T, U, V, j int32
	var an int64
	_, _ = ac, am
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	an = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto j
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 84231
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+94797, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	V = m.G1
	Fn9196(m, V+84184, 116, V+1755)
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
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+94797, b+32)
	a = m.M
	goto b
p:
	i = d + 2
	goto a
q:
	i = d + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = m.Env.PyNumber_Negative(m, h)
	a = m.M
	if f == 0 {
		goto k
	}
	n = Fn9250(m, g, f)
	a = m.M
	if n == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = n
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		c = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = n
g:
	if g == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if h == 0 {
		j = c
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		j = c
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = c
	goto d
l:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto r
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
s:
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if af == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto s
	}
	x = G
r:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
t:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		i = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ah != 0 {
		goto u
	}
	i = d + 1
	goto a
m:
	ad = m.G1
	ae = Fn9236(m, l3, z, b+56, b+72, l2, k, ad+84231)
	a = m.M
	if ae < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	Y = m.G1
	Z = Fn9236(m, l3, z, b+56, b+72, l2, k, Y+84231)
	a = m.M
	if Z < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
u:
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ai == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aj == 0 {
		goto q
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto t
	}
	goto e
k:
	Fn9181(m, f)
	a = m.M
	L = m.G1
	Fn9196(m, L+84184, 118, L+1755)
	a = m.M
	c = 0
	goto g
}
func Fn9251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, y, X, k, z, r, A, s, B, Y, Z, t, C, u, D int32
	var l, aa, ab, ac, ad, ae, E, v, w, F, af, G, H, x, d, e int32
	var ag, ah, ai, aj, I, g, h, f, n, J, K, L, c, N, O, P int32
	var Q, i, o, ak, al, am, p, R, S, q, T, U, V, j int32
	var an int64
	_, _ = ac, am
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	an = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto j
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 84175
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+94797, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	V = m.G1
	Fn9196(m, V+84159, 120, V+1755)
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
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84175
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+94797, b+32)
	a = m.M
	goto b
p:
	i = d + 2
	goto a
q:
	i = d + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = m.Env.PyNumber_Negative(m, h)
	a = m.M
	if f == 0 {
		goto k
	}
	n = Fn9250(m, f, g)
	a = m.M
	if n == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		c = n
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		c = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = n
g:
	if h == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if g == 0 {
		j = c
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		j = c
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		j = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = c
	goto d
l:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto r
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
s:
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if af == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto s
	}
	x = G
r:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
t:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		i = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ah != 0 {
		goto u
	}
	i = d + 1
	goto a
m:
	ad = m.G1
	ae = Fn9236(m, l3, z, b+56, b+72, l2, k, ad+84175)
	a = m.M
	if ae < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	Y = m.G1
	Z = Fn9236(m, l3, z, b+56, b+72, l2, k, Y+84175)
	a = m.M
	if Z < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
u:
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ai == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aj == 0 {
		goto q
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto t
	}
	goto e
k:
	Fn9181(m, f)
	a = m.M
	L = m.G1
	Fn9196(m, L+84159, 122, L+1755)
	a = m.M
	c = 0
	goto g
}
func Fn9866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, v, w, c, x, aa, n, o, y, p, z, A, B, ab, C int32
	var ac, D, q, r, E, ad, F, G, s, d, e, ae, af, ag, ah, H int32
	var t, I, u, J, g, ai, aj, ak, al, am, K, h, L, N, i, O int32
	var P, Q, R, f, j, an, ao, ap, k, S, T, l, U, V, W, X int32
	var Y int32
	var aq int64
	_, _ = ak, ap
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = 2
	if v < l2 {
		goto k
	}
	w = v
l:
	c = m.Env.PyTuple_FromArray(m, l1+8, w+-2)
	a = m.M
	if c == 0 {
		goto a
	}
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto i
	}
	if n == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
m:
	A = 2
	if l2 < A {
		goto q
	}
	B = A
r:
	ab = m.G1
	C = 0
	ac = Fn9858(m, l3, l1+l2<<2, b+56, b+72, B, n, ab+39805, C)
	a = m.M
	if ac < C {
		goto i
	}
	if 1 < l2 {
		goto b
	}
	D = (2 - l2) & 3
	if D == 0 {
		s = l2
		goto s
	}
	q = b + 72 + l2<<2
	r = l2
	E = D
t:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if ad == 0 {
		f = r
		goto c
	}
	F = r + 1
	G = E + -1
	if G != 0 {
		q = q + 4
		r = F
		E = G
		goto t
	}
	s = F
s:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + s<<2
	e = s
u:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		f = e
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto v
	}
	f = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 39805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 24961
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+94797, b+32)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	Y = m.G1
	Fn9813(m, Y+39767, 20, Y+1071)
	a = m.M
a:
	m.G0 = b + 80
	return 0
k:
	w = l2
	goto l
w:
	f = e + 2
	goto c
x:
	f = e + 3
	goto c
b:
	al = m.G24
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn9859(m, am)
	a = m.M
	K = m.G1
	Fn9813(m, K+39767, 21, K+1071)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
h:
	if l2 < 2 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto b
q:
	B = l2
	goto r
v:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto x
	}
	H = e + 4
	if H != 2 {
		d = d + 16
		e = H
		goto u
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 39805
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, g+94797, b)
	a = m.M
	goto d
}
func Fn9869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, ae, u, v, d, f, k, w, x, l, af, ag, y, z, A int32
	var n, o, p, B, C, q, D, r, ah, E, F, ai, aj, s, G, t int32
	var H, I, ak, al, e, J, K, L, N, O, P, Q, R, g, S, c int32
	var am, an, T, h, ao, ap, aq, U, V, W, X, i, ar, as, at, j int32
	var Y, Z, aa, ab, ac int32
	var au int64
	_, _ = aq, at
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ae = m.G1
	u = 1
	if u < l2 {
		goto j
	}
	v = u
k:
	d = m.Env.PyTuple_FromArray(m, l1+4, v+-1)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto b
	}
	if f == 0 {
		goto f
	}
	if l2 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
l:
	x = 1
	if l2 < x {
		goto n
	}
	l = x
o:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if ag&4 == 0 {
		goto p
	}
	y = 2
	z = l1 + l2<<(uint(y)%32)
	A = l << (uint(y) % 32)
	n = b + 64 + A
	o = 0
q:
	p = o << 2
	B = *(*int32)(unsafe.Add(a, uint32(l3+16+p)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C == 0 {
		goto r
	}
	q = n + 4
	D = C
	r = b + 72 + A
s:
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if ah == B {
		goto t
	}
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F != 0 {
		q = q + E
		D = F
		r = r + E
		goto s
	}
r:
	ai = m.G1
	aj = Fn9860(m, B, b+64, n, b+76, ai+53651)
	a = m.M
	switch aj + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto u
	}
g:
	I = o + 1
	if I != f {
		o = I
		goto q
	}
v:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 0 < l2 {
		c = e
		goto c
	}
	J = (1 - l2) & 7
	if J == 0 {
		P = l2
		goto w
	}
	K = l2
	L = J
x:
	if e == 0 {
		goto h
	}
	N = K + 1
	O = L + -1
	if O != 0 {
		K = N
		L = O
		goto x
	}
	P = N
w:
	if uint32(l2+6) < 7 {
		c = e
		goto c
	}
	Q = P + -1
y:
	if e == 0 {
		goto h
	}
	R = Q + 8
	if R != 0 {
		Q = R
		goto y
	}
	c = e
c:
	am = m.G24
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	Fn9859(m, an)
	a = m.M
	T = m.G1
	Fn9813(m, T+53526, 30, T+1071)
	a = m.M
	if c != 0 {
		goto z
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	m.G0 = b + 80
	return 0
j:
	v = l2
	goto k
a:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ac = m.G1
	Fn9813(m, ac+53526, 29, ac+1071)
	a = m.M
	goto e
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 53651
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 95378
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, i+94797, b+32)
	a = m.M
	goto b
z:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53651
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 95378
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, h+94797, b)
	a = m.M
	goto a
f:
	if l2 < 1 {
		goto A
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	c = g
	goto c
n:
	l = l2
	goto o
p:
	ak = m.G1
	al = Fn9861(m, l3, b+64, b+72, l, f, ak+53651, 1)
	a = m.M
	if al < 0 {
		goto b
	}
	goto v
u:
	t = *(*int32)(unsafe.Add(a, uint32(z+p)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto g
t:
	s = *(*int32)(unsafe.Add(a, uint32(z+p)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	goto g
}
func Fn9871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, v, U, g, w, o, x, p, y, V, z, W, q, A, r int32
	var B, h, X, Y, Z, aa, C, ab, D, s, t, E, ac, F, G, u int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 49562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+94797, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn9813(m, S+49516, 43, S+1071)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 49562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24961
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+94797, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac == 0 {
		e = s
		goto a
	}
	F = s + 1
	G = E + -1
	if G != 0 {
		s = F
		t = t + 4
		E = G
		goto r
	}
	u = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	aa = m.G1
	C = 0
	ab = Fn9858(m, l3, w, b+56, b+72, l2, g, aa+49562, C)
	a = m.M
	if ab < C {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	V = m.G1
	z = 0
	W = Fn9858(m, l3, w, b+56, b+72, l2, g, V+49562, z)
	a = m.M
	if W < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn9873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, v, U, g, w, o, x, p, y, V, z, W, q, A, r int32
	var B, h, X, Y, Z, aa, C, ab, D, s, t, E, ac, F, G, u int32
	var c, d, ad, ae, af, ag, H, ah, I, ai, i, J, K, aj, j, L int32
	var ak, N, al, am, e, k, an, ao, ap, l, O, P, n, Q, R, S int32
	var f int32
	var aq int64
	_, _ = Z, ap
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto i
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 49719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+94797, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto f
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	S = m.G1
	Fn9813(m, S+49673, 56, S+1071)
	a = m.M
	f = 0
e:
	m.G0 = b + 80
	return f
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 49719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24961
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+94797, b+32)
	a = m.M
	goto c
n:
	e = c + 2
	goto a
o:
	e = c + 3
	goto a
b:
	ah = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = I + 1
p:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aj = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G5
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G5
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G5
	f = am
	goto e
j:
	D = (2 - l2) & 3
	if D == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	E = D
r:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac == 0 {
		e = s
		goto a
	}
	F = s + 1
	G = E + -1
	if G != 0 {
		s = F
		t = t + 4
		E = G
		goto r
	}
	u = F
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		e = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	e = c + 1
	goto a
k:
	aa = m.G1
	C = 0
	ab = Fn9858(m, l3, w, b+56, b+72, l2, g, aa+49719, C)
	a = m.M
	if ab < C {
		goto c
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	V = m.G1
	z = 0
	W = Fn9858(m, l3, w, b+56, b+72, l2, g, V+49719, z)
	a = m.M
	if W < z {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto j
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto i
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto o
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn11135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, U, b, V, o, p, t, W, X, d, j, Y, Z, aa, k, u int32
	var c, v, ab, w, ac, x, ad, l, ae, af, ag, y, z, ah, e, ai int32
	var aj, q, r, A, B, C, D, f, g, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, h, n, R, S, T, i int32
	var ak int64
	_, _ = aa, ag
	s = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	V = m.G1
	ak = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	if l3 == s {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 9961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 95378
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+94797, b)
	a = m.M
a:
	T = m.G1
	Fn11033(m, T+9835, 218, T+2830)
	a = m.M
	i = 0
b:
	m.G0 = b + 64
	return i
h:
	if e == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G21
	if ai == aj {
		goto o
	}
	f = 0
	g = c
	E = b + 60
	F = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	G = Fn11022(m, g, E, F)
	a = m.M
	if f == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if G == 0 {
		goto c
	}
	h = G
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		i = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		i = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = h
	goto b
r:
	ah = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	e = ah
	goto h
s:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
t:
	ab = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[234])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if x == 0 {
		goto r
	}
	ad = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	e = ad
	goto h
f:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = k
	goto e
g:
	W = m.G1
	X = Fn11118(m, l3, l1+l2<<2, b+56, b+52, l2, o, W+9961)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < 0 {
		goto s
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 9961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 95378
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+94797, b+32)
	a = m.M
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
c:
	Q = m.G1
	Fn11033(m, Q+9835, 220, Q+2830)
	a = m.M
	h = 0
	goto q
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
o:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
w:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
x:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	f = r
	g = q
	E = b + 56
	F = 2
	goto p
}
func Fn11136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, q, r, w, Y, Z, e, n, aa, ab, ac, o, x int32
	var i, y, ad, s, ae, j, z, p, af, ag, ah, A, B, C, ai, aj int32
	var ak, D, d, al, E, am, F, an, ao, f, G, H, c, I, J, ap int32
	var aq, ar, as, K, L, N, O, P, at, au, k, Q, R, t, u, S int32
	var av, g, h, T, U, V, l int32
	var aw int64
	_, _ = ac, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == v {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 64269
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, p+94797, b)
	a = m.M
a:
	V = m.G1
	Fn11033(m, V+64233, 222, V+2830)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
c:
	if g == 0 {
		l = h
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		l = h
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		l = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = h
	goto b
d:
	Fn11010(m, u)
	a = m.M
	Fn11010(m, t)
	a = m.M
	S = m.G1
	Fn11033(m, S+64233, 224, S+2830)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = av
	h = 0
	goto c
i:
	t = R
	u = 0
	goto d
j:
	R = 0
	goto i
e:
	al = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[238])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if F == 0 {
		goto q
	}
	an = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	f = an
r:
	if f != 0 {
		goto s
	}
	t = 0
	u = d
	goto d
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, C, aj)
	a = m.M
	if ak == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn11036(m, s)
	a = m.M
	if D == 0 {
		goto j
	}
	d = D
	goto e
v:
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ad, s, ae)
	a = m.M
	if j == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		d = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	d = j
	goto e
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	i = o
	goto f
h:
	Y = m.G1
	Z = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, q, Y+64269)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto v
	}
	if l2 != 0 {
		i = e
		goto f
	}
	if e != 0 {
		i = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 64269
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, n+94797, b+32)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
q:
	ao = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	f = ao
	goto r
s:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	c = Fn11137(m, i, f)
	a = m.M
	if c == 0 {
		R = f
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ap = m.G12
	if c == ap {
		goto m
	}
	aq = m.G11
	if c == aq {
		goto m
	}
	ar = m.G5
	if c != ar {
		goto y
	}
m:
	as = m.G12
	N = base.B2i32(c == as)
z:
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
	at = m.G11
	au = m.G12
	if N != 0 {
		goto A
	}
	k = at
B:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		g = i
		h = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	g = i
	h = k
	goto c
y:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if L < K {
		t = K
		u = c
		goto d
	}
	N = L
	goto z
A:
	k = au
	goto B
}
func Fn11138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, b, X, q, r, w, Y, Z, e, n, aa, ab, ac, o, x int32
	var i, y, ad, s, ae, j, z, p, af, ag, ah, A, B, C, ai, aj int32
	var ak, D, d, al, E, am, F, an, ao, f, G, H, c, I, J, ap int32
	var aq, ar, as, K, L, N, O, P, at, au, k, Q, R, t, u, S int32
	var av, g, h, T, U, V, l int32
	var aw int64
	_, _ = ac, ah
	v = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	X = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == v {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 63525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, p+94797, b)
	a = m.M
a:
	V = m.G1
	Fn11033(m, V+63489, 226, V+2830)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
c:
	if g == 0 {
		l = h
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		l = h
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		l = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = h
	goto b
d:
	Fn11010(m, u)
	a = m.M
	Fn11010(m, t)
	a = m.M
	S = m.G1
	Fn11033(m, S+63489, 228, S+2830)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = av
	h = 0
	goto c
i:
	t = R
	u = 0
	goto d
j:
	R = 0
	goto i
e:
	al = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[239])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if F == 0 {
		goto q
	}
	an = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, E)
	a = m.M
	f = an
r:
	if f != 0 {
		goto s
	}
	t = 0
	u = d
	goto d
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, C, aj)
	a = m.M
	if ak == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn11036(m, s)
	a = m.M
	if D == 0 {
		goto j
	}
	d = D
	goto e
v:
	if e == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[236])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	ae = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ad, s, ae)
	a = m.M
	if j == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		d = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	d = j
	goto e
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	i = o
	goto f
h:
	Y = m.G1
	Z = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, q, Y+63525)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z < 0 {
		goto v
	}
	if l2 != 0 {
		i = e
		goto f
	}
	if e != 0 {
		i = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 63525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, n+94797, b+32)
	a = m.M
	goto a
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
q:
	ao = m.Env.PyObject_GetAttr(m, d, E)
	a = m.M
	f = ao
	goto r
s:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto k
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	c = Fn11137(m, i, f)
	a = m.M
	if c == 0 {
		R = f
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	ap = m.G12
	if c == ap {
		goto m
	}
	aq = m.G11
	if c == aq {
		goto m
	}
	ar = m.G5
	if c != ar {
		goto y
	}
m:
	as = m.G12
	N = base.B2i32(c == as)
z:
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
	at = m.G11
	au = m.G12
	if N != 0 {
		goto A
	}
	k = at
B:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		g = i
		h = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	g = i
	h = k
	goto c
y:
	K = 0
	L = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if L < K {
		t = K
		u = c
		goto d
	}
	N = L
	goto z
A:
	k = au
	goto B
}
func Fn11174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, W int32
	var u, X, g, k, Y, v, l, w, x, y, z, h, Z, A, n, o int32
	var p, aa, ab, q, B, ac, r, ad, ae, af, C, ag, ah, ai, aj, ak int32
	var al, am, D, an, ao, ap, E, aq, ar, F, as, at, au, av, aw, ax int32
	var G, ay, az, aA, aB, aC, aD, aE, aF, i, aG, H, I, aH, aI, c int32
	var J, b int32
	var aJ, aK, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G33
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G33
	if s != L {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G12
	if base.F64_le(aK, aJ) == 0 {
		goto b
	}
	b = N
a:
	return b
d:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	return c
f:
	aI = m.G11
	c = aI
	goto d
g:
	aH = m.G12
	if I < 1 {
		c = aH
		goto d
	}
	goto f
e:
	aG = m.G12
	if i == 0 {
		c = aG
		goto d
	}
	if g&2 != 0 {
		goto k
	}
	H = i
l:
	I = H
	goto g
b:
	aF = m.G11
	return aF
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = aD - aE
	goto e
c:
	aC = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	b = aC
	goto a
i:
	V = m.G34
	if f != V {
		goto n
	}
	W = m.G12
	if l0 == l1 {
		b = W
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
	if u != X {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != k {
		goto p
	}
	h = int32(uint32(g) >> 3)
q:
	Z = m.G12
	if h == 0 {
		c = Z
		goto d
	}
	if h == 1 {
		goto m
	}
	A = h<<2 + 8
	n = l0 + A
	o = l1 + A
	p = h
r:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	q = aa - ab
	if uint32(p) < 2 {
		i = q
		goto e
	}
	B = -4
	if q == 0 {
		n = n + B
		o = o + B
		p = p + -1
		goto r
	}
	i = q
	goto e
j:
	O = m.G34
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G12
	if base.F64_le(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto b
	}
	b = Q
	goto a
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G12
	if base.F64_le(d, float64(0)) == 0 {
		goto b
	}
	b = R
	goto a
t:
	t = j & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto u
	}
	if 1 < uint32(t) {
		goto b
	}
	S = m.G12
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = S
		goto a
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	return U
u:
	T = m.G12
	if t == 0 {
		b = T
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto v
n:
	aj = m.G20
	if f != aj {
		goto w
	}
	ak = m.G12
	if l0 == l1 {
		b = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G20
	if al != am {
		goto c
	}
	D = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if D != -1 {
		goto h
	}
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto h
	}
	return 0
o:
	ac = m.G33
	if u != ac {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = m.G12
	if base.F64_ge(e, base.F64_convert_i32_s(ad*(1-r&3))) != 0 {
		b = ae
		goto a
	}
	goto b
p:
	Y = m.G12
	v = 3
	l = g & v
	w = k & v
	if uint32(w) < uint32(l) {
		c = Y
		goto d
	}
	if uint32(l) < uint32(w) {
		goto f
	}
	x = 3
	y = int32(uint32(g) >> (uint(x) % 32))
	z = (y - int32(uint32(k)>>(uint(x)%32))) * (1 - l)
	if z != 0 {
		I = z
		goto g
	}
	h = y
	goto q
x:
	if uint64(base.I64_reinterpret_f64(e)<<1) < 18437736874454810624 {
		goto y
	}
	af = m.G12
	if base.F64_ge(e, float64(0)) == 0 {
		goto b
	}
	b = af
	goto a
y:
	C = r & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto z
	}
	ag = m.G12
	if 1 < uint32(C) {
		b = ag
		goto a
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
A:
	ai = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	return ai
z:
	if C == 0 {
		goto b
	}
	ah = m.G12
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = ah
		goto a
	}
	goto A
w:
	aq = m.G35
	if f != aq {
		goto B
	}
	ar = m.G12
	if l0 == l1 {
		b = ar
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G35
	if F != as {
		goto C
	}
	at = Fn11179(m, l0, l1)
	a = m.M
	return at
h:
	ao = m.G11
	ap = m.G12
	if D < 1 {
		goto D
	}
	E = ao
E:
	return E
D:
	E = ap
	goto E
B:
	aw = m.G36
	if f != aw {
		goto c
	}
	ax = m.G12
	if l0 == l1 {
		b = ax
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = m.G36
	if G != ay {
		goto F
	}
	az = Fn11181(m, l0, l1)
	a = m.M
	return az
C:
	au = m.G36
	if F != au {
		goto c
	}
	av = Fn11180(m, l0, l1)
	a = m.M
	return av
F:
	aA = m.G35
	if G != aA {
		goto c
	}
	aB = Fn11182(m, l0, l1)
	a = m.M
	return aB
k:
	H = 0 - i
	goto l
}
func Fn11280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, X, b, Y, s, t, w, Z, aa, d, n, ab, ac, ad, o, x int32
	var e, ae, y, af, z, ag, p, ah, ai, aj, A, B, ak, f, q, C int32
	var al, u, am, h, D, E, F, an, ao, ap, G, H, c, aq, I, ar int32
	var J, as, at, g, r, K, L, N, O, P, Q, R, S, au, av, i int32
	var T, j, k, U, V, W, l int32
	var aw int64
	_, _ = ad, aj
	v = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	Y = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == v {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 11171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, p+94797, b)
	a = m.M
a:
	W = m.G1
	Fn11226(m, W+11137, 65, W+1398)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
h:
	q = 0
	if f == q {
		r = q
		goto c
	}
	C = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[242])))
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[243])))
	am = *(*int32)(unsafe.Add(a, uint32(u)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, al, u, am)
	a = m.M
	if h == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		c = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	c = h
i:
	aq = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[244])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if J == 0 {
		goto p
	}
	as = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	g = as
q:
	if g != 0 {
		goto r
	}
	r = c
c:
	Fn11210(m, f)
	a = m.M
	Fn11210(m, r)
	a = m.M
	K = m.G1
	Fn11226(m, K+11137, 68, K+1398)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L != 0 {
		j = L
		k = q
		goto d
	}
	l = q
	goto b
s:
	ak = m.Env.PyObject_GetAttr(m, e, y)
	a = m.M
	f = ak
	goto h
t:
	if d == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	ae = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[241])))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if z == 0 {
		goto s
	}
	ag = m.T0[z].(func(*base.Module, int32, int32) int32)(m, e, y)
	a = m.M
	f = ag
	goto h
f:
	if l2 != 1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	e = o
	goto e
g:
	Z = m.G1
	aa = Fn11272(m, l3, l1+l2<<2, b+64, b+76, l2, s, Z+11171)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < 0 {
		goto t
	}
	if l2 != 0 {
		e = d
		goto e
	}
	if d != 0 {
		e = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 11171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, n+94797, b+32)
	a = m.M
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
d:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		l = k
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = k
	goto b
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	au = m.G11
	av = m.G12
	if f == g {
		goto w
	}
	i = au
x:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		j = e
		k = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	j = e
	k = i
	goto d
o:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto y
	}
	F = 0
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, E, ao)
	a = m.M
	if ap == F {
		r = F
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
y:
	G = 0
	H = Fn11228(m, u)
	a = m.M
	if H == G {
		r = G
		goto c
	}
	c = H
	goto i
p:
	at = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	g = at
	goto q
w:
	i = av
	goto x
}
func Fn11467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, ax, ay, E, az, aA, aB, aC, F, c, G, aD, d, aE, aF int32
	var aG, aH, H, aI, I, r, J, s, t, K, L, u, N, aJ, h, O int32
	var v, w, P, aK, Q, x, f, aL, aM, aN, n, y, R, z, S, aO int32
	var T, A, U, aP, V, i, B, aQ, C, aR, W, X, Y, o, Z, aa int32
	var aS, ab, aT, ac, aU, aV, aW, ad, aX, aY, aZ, j, ae, af, a0, ag int32
	var ah, p, ai, aj, g, ak, al, a1, D, q, am, an, a2, a3, k, ao int32
	var ap, aq, ar, as, at, l, au, av, e int32
	_, _ = aZ, a3
	aw = m.G0
	b = aw - 32
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	ay = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ay)
	if ax == 0 {
		goto q
	}
	E = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[245])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G24
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 49784
s:
	m.Env.PyErr_SetString(m, aC, E+F)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
q:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
t:
	aD = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(aD)))
	if l1 == d {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto g
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aG&64 == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < H {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aI&64 == 0 {
		goto k
	}
	I = 1
	if l1 == d {
		h = I
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if r == 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= J {
		goto w
	}
	O = 0
x:
	C = O
l:
	if C == 0 {
		goto y
	}
u:
	aR = Fn11473(m, c)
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
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = Y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == Y {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if 0 <= aR {
		goto f
	}
z:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	au = Fn11462(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 49812
	goto s
f:
	Fn11475(m, l1, l2, l3, 0)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[245])))
	if ab != aT {
		goto B
	}
	ac = Fn11467(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac
	g = ac
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto C
	}
	a1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a1)
	e = g
	goto a
g:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	C = aQ
	goto l
k:
	if H&67108864 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= v {
		goto D
	}
	B = 0
o:
	C = B
	goto l
b:
	O = h
	goto x
v:
	u = l1
E:
	if u == 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if N != d {
		u = N
		goto E
	}
	h = I
	goto b
w:
	s = r + 16
	t = J + -1
G:
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	L = base.B2i32(K == d)
	if K == d {
		h = L
		goto b
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto G
	}
	h = L
	goto b
F:
	aJ = m.G18
	h = base.B2i32(d == aJ)
	goto b
D:
	w = d + 16
	P = v
H:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if l1 == aK {
		goto I
	}
	Q = P + -1
	if Q != 0 {
		w = w + 4
		P = Q
		goto H
	}
	x = 0
J:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto c
	}
	n = 1
	if l1 == f {
		i = n
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if y == 0 {
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if R < 1 {
		goto c
	}
	z = y + 16
	S = R
L:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		i = n
		goto d
	}
	T = S + -1
	if T == 0 {
		goto c
	}
	z = z + 4
	S = T
	goto L
I:
	B = 1
	goto o
d:
	B = i
	goto o
M:
	i = 0
	goto d
c:
	V = x + 1
	if V != v {
		x = V
		goto J
	}
	goto M
K:
	A = l1
N:
	if A == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if U != f {
		A = U
		goto N
	}
	i = n
	goto d
O:
	aP = m.G18
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn11463(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[246])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn11467(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[247])))
	aZ = m.Env.PyObject_GetOptionalAttr(m, c, aY, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto Q
	}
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
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto P
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ag)
	e = ag
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto R
	}
	ah = 1
S:
	p = Fn11433(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		g = p
		goto e
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		g = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = p
	goto e
R:
	ah = 2
	goto S
C:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == D {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a3 = Fn11474(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn11462(m, l0, k, b+28, ao)
	a = m.M
	if k == ao {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ap == 1 {
		e = at
		goto a
	}
	Fn11465(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn11465(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn11612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, c, w, p, ak, al, am, h, q, an, ao, ap, aq, r, i, s int32
	var t, x, ar, as, at, y, z, A, B, C, b, e, D, E, F, au int32
	var G, f, g, av, u, H, aw, l, v, I, ax, k, J, K, L, N int32
	var ay, az, aA, O, P, aB, aC, aD, n, o, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, j, af, ag, ah, ai, d int32
	_ = am
	aj = m.G0
	c = aj - 32
	m.G0 = c
	if l2 < 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 19615
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 24961
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, p+94797, c)
	a = m.M
	d = w
a:
	m.G0 = c + 32
	return d
n:
	if l3 == 0 {
		goto j
	}
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < h {
		d = h
		goto a
	}
	if q == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+87)))
	if ao&4 != 0 {
		r = q
		goto o
	}
	ap = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if ap == 0 {
		d = h
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = aq
o:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		d = h
		goto a
	}
	if r < 1 {
		b = i
		goto c
	}
	s = l1 + l2<<2
	t = l3 + 16
	x = r
p:
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = m.Env.PyDict_SetItem(m, i, ar, as)
	a = m.M
	if at <= -1 {
		goto q
	}
	y = 4
	z = x + -1
	if z == 0 {
		b = i
		goto c
	}
	s = s + y
	t = t + y
	x = z
	goto p
k:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto a
c:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto d
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	E = m.Env.PyDict_Size(m, b)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 1
r:
	au = m.Env.PyDict_Size(m, b)
	a = m.M
	if E != au {
		O = D
		P = 0
		goto s
	}
	G = 0
	f = G
	g = G
t:
	av = m.Env.PyDict_Next(m, b, c+20, c+28, c+24)
	a = m.M
	if av == 0 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		l = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = aw
v:
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		k = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = ax
w:
	if g == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if f == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ay = m.G5
	if k == ay {
		goto x
	}
	az = m.Env.PyDict_SetItem(m, e, l, k)
	a = m.M
	if az != 0 {
		n = k
		o = l
		goto y
	}
x:
	aA = m.Env.PyDict_Size(m, b)
	a = m.M
	if E == aA {
		f = k
		g = l
		goto t
	}
	O = k
	P = l
s:
	aB = m.G1
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.Env.PyErr_SetString(m, aD, aB+42663)
	a = m.M
	n = O
	o = P
y:
	if o == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	Y = m.G1
	Fn11575(m, Y+19588, 13, Y+2242)
	a = m.M
	j = 0
b:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		d = j
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		d = j
		goto a
	}
	ah = j
	ai = b
	goto k
j:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		b = C
		goto c
	}
	d = 0
	goto a
q:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		d = h
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B == 0 {
		ah = h
		ai = i
		goto k
	}
	d = h
	goto a
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	if g == 0 {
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
	if f == 0 {
		j = e
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		j = e
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	goto b
}
func Fn11948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, c, h, J, d, K, L, N, i, O, j, k, P, Q, R, S int32
	var l, n, T, o, p, U, q, V, r, W, s, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, e, ai, t, u, aj, v, w, ak, al, am int32
	var x, an, y, z, ao, ap, A, aq, ar, B, C, as, D, at, E, au int32
	var F, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, b int32
	var aI, aJ, G, f, aK, H, g, aL float64
	_, _ = ag, aE
	I = m.G0
	c = I - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = m.G33
	if h != J {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = m.G33
	if d != K {
		goto j
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	L = m.Env.PyFloat_FromDouble(m, base.F64_sub(aI, aJ))
	a = m.M
	b = L
a:
	m.G0 = c + 32
	return b
i:
	ah = m.G34
	if h != ah {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = m.G34
	if e != ai {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(u) {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = aj * (1 - u&3)
	if v != 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w <= 1073741823 {
		goto o
	}
	b = l0
	goto a
j:
	N = m.G34
	if d != N {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = O * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if R&1 == 0 {
		goto d
	}
	S = m.G33
	l = *(*int32)(unsafe.Add(a, uint32(S)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	T = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = T
	goto a
e:
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_sub(aK, f))
	a = m.M
	b = Q
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	G = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(G, float64(-1)) != 0 {
		f = G
		goto e
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	U = m.G38
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if U != q {
		b = q
		goto a
	}
	V = m.G38
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < r {
		goto b
	}
	W = m.G38
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	if s != 0 {
		goto b
	}
	X = m.G38
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	if l2 == 0 {
		goto t
	}
	Y = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(Y)
t:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aa
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, ad+95158, c)
	a = m.M
	b = 0
	goto a
f:
	aL = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aH = m.Env.PyFloat_FromDouble(m, base.F64_sub(g, aL))
	a = m.M
	b = aH
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aF = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
	a = m.M
	b = aF
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if C == 0 {
		goto c
	}
	as = m.G38
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if as != D {
		b = D
		goto a
	}
	at = m.G38
	E = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < E {
		goto c
	}
	au = m.G38
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = F
	if F != 0 {
		goto c
	}
	av = m.G38
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 45
	if l2 == 0 {
		goto v
	}
	aw = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aw)
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, aB+95158, c+16)
	a = m.M
	b = 0
	goto a
l:
	ap = m.G33
	if e != ap {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(A) {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(aq * (1 - A&3))
	goto f
h:
	an = m.G34
	y = *(*int32)(unsafe.Add(a, uint32(an)+48))
	if y == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z == 0 {
		goto g
	}
	ao = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ao
	goto a
m:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if am&1 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x <= 1073741823 {
		goto x
	}
	b = l0
	goto a
n:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	al = m.Env.PyLong_FromSsize_t(m, ak*(1-t&3)-v)
	a = m.M
	b = al
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
	b = l0
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	b = l0
	goto a
w:
	H = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(H, float64(-1)) != 0 {
		g = H
		goto f
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
u:
	aG = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aG
	goto a
}
func Fn11953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, z, Z, k, A, q, B, r, C, s, aa, ab, t, D, u int32
	var E, l, ac, ad, ae, v, af, ag, F, w, x, G, ah, H, I, y int32
	var c, d, ai, aj, ak, al, J, K, f, g, L, am, an, h, N, O int32
	var e, P, Q, R, S, i, n, ao, ap, aq, o, T, U, p, V, W int32
	var X, j int32
	var ar int64
	_, _ = ae, aq
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	ar = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 18176
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 24961
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+94797, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	X = m.G1
	Fn11778(m, X+18167, 161, X+2537)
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
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 18176
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24961
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+94797, b+32)
	a = m.M
	goto b
o:
	i = c + 2
	goto a
p:
	i = c + 3
	goto a
e:
	K = 0
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = m.Env.PySequence_Contains(m, f, g)
	a = m.M
	if L < K {
		goto q
	}
	am = m.G11
	an = m.G12
	if L == 1 {
		goto r
	}
	h = am
s:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		e = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	e = h
j:
	if f == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if g == 0 {
		j = e
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		j = e
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = e
	goto d
k:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto t
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
u:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if ah == 0 {
		i = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto u
	}
	y = H
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = y
	d = b + 72 + y<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		i = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	i = c + 1
	goto a
l:
	v = 0
	af = m.G1
	ag = Fn11892(m, l3, A, b+56, v, b+72, l2, k, af+18176, v)
	a = m.M
	if ag < v {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	aa = m.G1
	ab = Fn11892(m, l3, A, b+56, s, b+72, l2, k, aa+18176, s)
	a = m.M
	if ab < s {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	J = c + 4
	if J != 2 {
		c = J
		d = d + 16
		goto v
	}
	goto e
q:
	O = m.G1
	Fn11778(m, O+18167, 163, O+2537)
	a = m.M
	e = K
	goto j
r:
	h = an
	goto s
}
func Fn11961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, y, Y, j, z, p, A, q, B, r, Z, aa, s, C, t int32
	var D, k, ab, ac, ad, u, ae, af, E, v, w, F, ag, G, H, x int32
	var c, d, ah, ai, aj, ak, I, f, g, al, J, K, L, N, e, O int32
	var P, Q, R, h, l, am, an, ao, n, S, T, o, U, V, W, i int32
	var ap int64
	_, _ = ad, ao
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	ap = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	z = l1 + l2<<2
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 44875
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+94797, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	W = m.G1
	Fn11778(m, W+44866, 173, W+2537)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 44875
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+94797, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	al = m.Env.PyObject_DelItem(m, f, g)
	a = m.M
	if -1 < al {
		goto q
	}
	J = m.G1
	Fn11778(m, J+44866, 175, J+2537)
	a = m.M
	e = 0
j:
	if f == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if g == 0 {
		i = e
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		i = e
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = e
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto r
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
s:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	if ag == 0 {
		h = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto s
	}
	x = G
r:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
t:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		h = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto u
	}
	h = c + 1
	goto a
l:
	u = 0
	ae = m.G1
	af = Fn11892(m, l3, z, b+56, u, b+72, l2, j, ae+44875, u)
	a = m.M
	if af < u {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	Z = m.G1
	aa = Fn11892(m, l3, z, b+56, r, b+72, l2, j, Z+44875, r)
	a = m.M
	if aa < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
u:
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ak == 0 {
		goto p
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto t
	}
	goto e
q:
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		e = K
		goto j
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	e = N
	goto j
}
func Fn11976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, b, af, ag, ah, ai, aj, f, x, ak, al, am, an, ao, ap int32
	var aq, y, z, p, q, ar, i, d, as, r, A, l, B, C, s, D int32
	var at, e, au, av, E, aw, ax, ay, az, aA, t, u, F, G, H, I int32
	var J, j, K, g, aB, aC, L, N, O, P, Q, R, n, S, T, U int32
	var V, W, X, Y, k, h, Z, aa, ab, ac, v, aD, ad, o, w int32
	_, _ = am, ay
	ae = m.G0
	c = ae - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch af {
	case 0:
		goto m
	case 1:
		goto n
	default:
		w = 0
	}
h:
	m.G0 = c + 32
	return w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11792(m, l0)
	a = m.M
	w = o
	goto h
a:
	v = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aD == v {
		o = v
		goto b
	}
	ad = m.G1
	Fn11978(m)
	a = m.M
	Fn11778(m, ad+31976, 265, ad+2537)
	a = m.M
	o = v
	goto b
c:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if h == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as <= i {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+i<<2+16)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if l == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		e = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = at
q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if av != 0 {
		goto r
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E + 48265
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, E+55760, c+16)
	a = m.M
	k = d
	h = e
	goto c
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if l2 == q {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = ar
	d = p
	goto d
m:
	ag = m.G5
	if l2 == ag {
		goto t
	}
	if l2 == 0 {
		goto a
	}
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+32934)
	a = m.M
	goto a
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = x + 85806
		ak = m.G37
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = m.Env.PyErr_Format(m, al, x+9457, c)
		a = m.M
		goto a
	}
	an = m.G5
	if f == an {
		ao = m.G1
		ap = m.G10
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		m.Env.PyErr_SetString(m, aq, ao+58198)
		a = m.M
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		i = y
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	i = y
	d = f
	goto d
s:
	if p == 0 {
		goto a
	}
	k = p
	h = q
	goto c
o:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		o = W
		goto b
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	o = Y
	goto b
r:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G21
	if az == aA {
		goto u
	}
	J = c + 28
	j = e
	K = -2147483647
	g = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aC
	L = 0
	N = Fn11805(m, j, J, K, L)
	a = m.M
	if g == L {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if N != 0 {
		goto w
	}
	k = d
	h = 0
	goto c
u:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
x:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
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
	J = c + 24
	j = t
	K = 2
	g = u
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	w = N
	goto h
}
