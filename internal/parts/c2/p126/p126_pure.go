//go:build !arm64 && !amd64

package p126

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p125"
	"unsafe"
)

func Fn3397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aB, b, aC, B, C, K, D, aD, aE, g, s, aF, aG, aH, t int32
	var L, n, N, u, O, aI, P, Q, o, aJ, v, aK, aL, aM, R, S int32
	var E, aN, T, U, V, W, X, Y, c, F, Z, aa, aO, w, ab, aP int32
	var aQ, aR, ac, x, ad, aS, ae, af, h, aT, aU, ag, ah, ai, aj, e int32
	var ak, al, aV, p, aW, aX, aY, aZ, a0, d, am, an, a1, a2, ao, q int32
	var y, ap, G, aq, ar, as, at, a3, z, H, au, i, j, k, av, f int32
	var l, aw, ax, A, ay, az, r int32
	var a4, aA, I int64
	_, _, _, _, _ = aH, aJ, aM, aR, aT
	J = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	aC = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
	if l3 == J {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 73546
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 125320
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+124861, b+16)
	a = m.M
b:
	Y = m.G1
	Fn3199(m, Y+73483, 264, Y+2677)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		r = f
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		r = f
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	if az != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = f
	goto d
a:
	Fn3174(m, i)
	a = m.M
	av = m.G1
	Fn3199(m, av+73483, k, av+2677)
	a = m.M
	f = 0
	l = j
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
r:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if w != 0 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 18316
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, ab+62705, b)
	a = m.M
	i = 0
	j = c
	k = 265
	goto a
k:
	E = 0
	aN = *(*int32)(unsafe.Add(a, uint32(u)+152))
	T = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, u, E)
	a = m.M
	if T != 0 {
		c = T
		goto j
	}
	U = 264
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = E
		j = V
		k = U
		goto a
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = E
	j = X
	k = U
	goto a
t:
	if g == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if O < 1 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aI != 16 {
		goto k
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[2]))) = Q
	o = *(*int32)(unsafe.Add(a, uint32(P+975540+Q<<2)+1496))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(o))) = aA
	aJ = m.Env.PyObject_Init(m, o, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
	goto j
g:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	n = t
	goto e
h:
	D = 0
	aD = m.G1
	aE = Fn3314(m, l3, l1+l2<<2, b+80, D, b+92, l2, B, aD+73546, D)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE < D {
		goto t
	}
	if l2 != 0 {
		n = g
		goto e
	}
	if g != 0 {
		n = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 73546
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 125320
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+124861, b+48)
	a = m.M
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	goto h
s:
	ac = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	if ad < 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aS != 28 {
		goto l
	}
	ae = m.G1
	af = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[4]))) = af
	h = *(*int32)(unsafe.Add(a, uint32(ae+975540+af<<2)+1532))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(h))) = I
	aT = m.Env.PyObject_Init(m, h, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = al + 1
y:
	aV = m.G2
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	d = Fn3399(m, aW, aV+1656, aX, e, aY, aZ, a0)
	a = m.M
	if d == 0 {
		q = e
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G13
	if a1 != a2 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao <= 1073741823 {
		goto A
	}
	f = d
	l = c
	goto c
n:
	if 1073741823 < H {
		f = z
		l = c
		goto c
	}
	au = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = z
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = z
	l = c
	goto c
z:
	at = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if at == 0 {
		i = d
		j = c
		k = 265
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	z = at
	H = a3
	goto n
A:
	as = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	z = d
	H = as
	goto n
f:
	y = 265
	ap = m.G1
	Fn3199(m, ap+34774, y, ap+2677)
	a = m.M
	G = 0
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		i = G
		j = c
		k = y
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		i = G
		j = c
		k = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = G
	j = c
	k = y
	goto a
l:
	aU = *(*int32)(unsafe.Add(a, uint32(x)+152))
	ag = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if ag != 0 {
		e = ag
		goto w
	}
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		q = ah
		goto f
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	q = aj
	goto f
}
func Fn3409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aB, b, aC, C, D, K, E, aD, aE, g, s, aF, aG, aH, t int32
	var L, n, N, u, O, aI, P, Q, o, aJ, v, aK, aL, aM, R, S int32
	var F, aN, T, U, V, W, X, Y, c, G, Z, aa, aO, w, ab, aP int32
	var aQ, aR, ac, x, ad, aS, ae, af, h, aT, aU, ag, ah, ai, aj, e int32
	var ak, al, aV, p, aW, aX, aY, aZ, a0, d, am, an, a1, a2, ao, q int32
	var y, ap, H, aq, ar, as, at, a3, z, I, au, i, j, k, av, f int32
	var l, aw, ax, A, ay, az, r int32
	var a4, aA, B int64
	_, _, _, _, _ = aH, aJ, aM, aR, aT
	J = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J
	aC = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a4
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 73546
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 125320
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+124861, b+16)
	a = m.M
b:
	Y = m.G1
	Fn3199(m, Y+73517, 295, Y+2677)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
c:
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A == 0 {
		r = f
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ay {
		r = f
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = az
	if az != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = f
	goto d
a:
	Fn3174(m, i)
	a = m.M
	av = m.G1
	Fn3199(m, av+73517, k, av+2677)
	a = m.M
	f = 0
	l = j
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
r:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if w != 0 {
		goto s
	}
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 20102
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, ab+62705, b)
	a = m.M
	i = 0
	j = c
	k = 296
	goto a
k:
	F = 0
	aN = *(*int32)(unsafe.Add(a, uint32(u)+152))
	T = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, u, F)
	a = m.M
	if T != 0 {
		c = T
		goto j
	}
	U = 295
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = F
		j = V
		k = U
		goto a
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = F
	j = X
	k = U
	goto a
t:
	if g == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[11])))
	if O < 1 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aI != 16 {
		goto k
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[11]))) = Q
	o = *(*int32)(unsafe.Add(a, uint32(P+975540+Q<<2)+1604))
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aA
	*(*int64)(unsafe.Add(a, uint32(o))) = aA
	aJ = m.Env.PyObject_Init(m, o, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
	goto j
g:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	n = t
	goto e
h:
	E = 0
	aD = m.G1
	aE = Fn3314(m, l3, l1+l2<<2, b+80, E, b+92, l2, C, aD+73546, E)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aE < E {
		goto t
	}
	if l2 != 0 {
		n = g
		goto e
	}
	if g != 0 {
		n = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 73546
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 125320
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+124861, b+48)
	a = m.M
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = K + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto h
s:
	ac = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[12])))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[13])))
	if ad < 1 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aS != 32 {
		goto l
	}
	ae = m.G1
	af = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[13]))) = af
	h = *(*int32)(unsafe.Add(a, uint32(ae+975540+af<<2)+1640))
	B = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(h))) = B
	aT = m.Env.PyObject_Init(m, h, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	e = h
w:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
x:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = al + 1
y:
	aV = m.G2
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	d = Fn3399(m, aW, aV+1657, aX, e, aY, aZ, a0)
	a = m.M
	if d == 0 {
		q = e
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G13
	if a1 != a2 {
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if ao <= 1073741823 {
		goto A
	}
	f = d
	l = c
	goto c
n:
	if 1073741823 < I {
		f = z
		l = c
		goto c
	}
	au = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		f = z
		l = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = z
	l = c
	goto c
z:
	at = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if at == 0 {
		i = d
		j = c
		k = 296
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	z = at
	I = a3
	goto n
A:
	as = ao + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	z = d
	I = as
	goto n
f:
	y = 296
	ap = m.G1
	Fn3199(m, ap+34816, y, ap+2677)
	a = m.M
	H = 0
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		i = H
		j = c
		k = y
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		i = H
		j = c
		k = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = H
	j = c
	k = y
	goto a
l:
	aU = *(*int32)(unsafe.Add(a, uint32(x)+152))
	ag = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if ag != 0 {
		e = ag
		goto w
	}
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		q = ah
		goto f
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	q = aj
	goto f
}
func Fn4333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ar, b, as, w, x, A, at, au, j, n, av, aw, ax, o, B int32
	var c, ay, C, az, D, aA, p, aB, aC, aD, E, F, aE, e, aF, G int32
	var aG, H, aH, aI, d, aJ, aK, I, aL, J, aM, aN, aO, aP, f, K int32
	var L, aQ, N, aR, O, aS, aT, P, Q, R, aU, S, aV, T, aW, aX int32
	var g, aY, U, aZ, V, a0, a1, h, W, X, a2, Y, a3, Z, a4, a5 int32
	var aa, ab, ac, ad, ae, af, q, r, ag, ah, s, t, ai, aj, ak, al int32
	var k, am, a6, y, u, an, i, v, ao, ap, aq, l int32
	var a7 int64
	_, _ = ax, aD
	z = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	as = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == z {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52501
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+124861, b)
	a = m.M
a:
	aq = m.G1
	Fn4121(m, aq+52483, 1351, aq+3506)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	if e == 0 {
		goto s
	}
	aF = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[18])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if H == 0 {
		goto t
	}
	aH = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	d = aH
u:
	if d != 0 {
		goto v
	}
	k = 1353
b:
	am = m.G1
	Fn4121(m, am+52483, k, am+3506)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	y = a6
	u = 0
w:
	if 1073741823 < y {
		i = u
		goto d
	}
	an = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		i = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		l = i
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		l = i
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = i
	goto c
x:
	aE = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	e = aE
	goto h
y:
	if j == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	ay = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if D == 0 {
		goto x
	}
	aA = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	e = aA
	goto h
f:
	if l2 != 1 {
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto e
g:
	at = m.G1
	au = Fn4214(m, l3, l1+l2<<2, b+64, b+76, l2, w, at+52501)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au < 0 {
		goto y
	}
	if l2 != 0 {
		c = j
		goto e
	}
	if j != 0 {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 52501
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+124861, b+32)
	a = m.M
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
i:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	k = ak
	goto b
j:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		k = s
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
		k = s
		goto b
	}
	ak = s
	al = t
	goto i
k:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		k = q
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		k = q
		goto b
	}
	ak = q
	al = r
	goto i
s:
	af = m.G1
	Fn4121(m, af+52483, 1352, af+3506)
	a = m.M
	i = 0
	goto d
t:
	aI = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	d = aI
	goto u
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = m.G14
	if aJ != aK {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if I <= aL>>1 {
		goto C
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+J<<2)))
	f = aN
l:
	if f != 0 {
		goto D
	}
	s = 1353
	t = d
	goto j
B:
	aP = Fn4335(m, d)
	a = m.M
	f = aP
	goto l
C:
	aO = Fn4334(m, d)
	a = m.M
	f = aO
	goto l
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aQ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if O == 0 {
		goto E
	}
	aS = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, f)
	a = m.M
	P = aS
F:
	if 0 <= P {
		goto G
	}
	q = 1353
	r = f
	goto k
E:
	aT = m.Env.PyObject_SetAttr(m, c, N, f)
	a = m.M
	P = aT
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto n
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aU = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[17])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if T == 0 {
		goto H
	}
	aW = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	g = aW
I:
	if g != 0 {
		goto J
	}
	k = 1354
	goto b
H:
	aX = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	g = aX
	goto I
J:
	aY = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[19])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if V == 0 {
		goto K
	}
	a0 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, g, U)
	a = m.M
	h = a0
L:
	if h != 0 {
		goto M
	}
	q = 1354
	r = g
	goto k
K:
	a1 = m.Env.PyObject_GetAttr(m, g, U)
	a = m.M
	h = a1
	goto L
M:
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
	a2 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[19])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if Z == 0 {
		goto N
	}
	a4 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, c, Y, h)
	a = m.M
	aa = a4
O:
	if 0 <= aa {
		goto P
	}
	s = 1354
	t = h
	goto j
N:
	a5 = m.Env.PyObject_SetAttr(m, c, Y, h)
	a = m.M
	aa = a5
	goto O
P:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(ad <= 1073741823) {
		i = e
		goto d
	}
	ae = ad + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	y = ae
	u = e
	goto w
}
func Fn4417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aw, b, ax, A, B, G, ay, az, e, q, aA, aB, aC, r, H int32
	var c, I, J, aD, aE, j, K, L, N, s, aF, aG, aH, O, P, C int32
	var f, Q, R, S, aI, aJ, T, U, aK, aL, t, aM, aN, n, D, V int32
	var W, aO, X, aP, Y, aQ, aR, g, h, Z, aa, aS, ab, aT, ac, aU int32
	var aV, i, ad, aW, ae, af, ag, ah, ai, aj, ak, k, al, o, u, v int32
	var am, an, w, x, ao, ap, y, aq, E, l, ar, as, d, z, at, au int32
	var av, p int32
	var aX int64
	_, _ = aC, aH
	F = 0
	aw = m.G0
	b = aw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	ax = m.G1
	aX = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == F {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 6686
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 125320
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+124861, b)
	a = m.M
a:
	av = m.G1
	Fn4121(m, av+6668, 1784, av+3506)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		p = d
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < at {
		p = d
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = au
	if au != 0 {
		p = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = d
	goto d
s:
	C = 0
	f = Fn4131(m, j, C, C)
	a = m.M
	if f != 0 {
		goto t
	}
	o = j
	u = C
	v = 1785
j:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if u == 0 {
		y = v
		goto e
	}
	w = u
	x = v
u:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		y = x
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		y = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	y = x
e:
	aq = m.G1
	Fn4121(m, aq+6668, y, aq+3506)
	a = m.M
	E = 0
	if f == E {
		d = E
		goto b
	}
	l = E
f:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		d = l
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		d = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = l
	goto b
v:
	if e == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
w:
	J = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aE, b+56, int32(-2147483646), int32(0))
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if j != 0 {
		goto s
	}
	N = m.G1
	Fn4121(m, N+6668, 1785, N+3506)
	a = m.M
	d = 0
	goto b
h:
	if l2 != 1 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto g
i:
	ay = m.G1
	az = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, A, ay+6686)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if az < 0 {
		goto v
	}
	if l2 != 0 {
		c = e
		goto g
	}
	if e != 0 {
		c = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 6686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125320
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+124861, b+32)
	a = m.M
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto i
t:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	S = 0
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[22])))
	T = Fn4239(m, f, aJ)
	a = m.M
	if S <= T {
		goto z
	}
	k = 1786
c:
	al = m.G1
	Fn4121(m, al+6668, k, al+3506)
	a = m.M
	l = S
	goto f
z:
	if T == 0 {
		goto A
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	t = 1787
	aM = m.G9
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = Fn4130(m, aN, b+60, -2147483647)
	a = m.M
	if n == U {
		k = t
		goto c
	}
	D = 0
	Fn4169(m, n, D, D, D)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		k = t
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	k = t
	goto c
A:
	aO = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[17])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if Y == 0 {
		goto B
	}
	aQ = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	g = aQ
C:
	if g != 0 {
		goto D
	}
	k = 1788
	goto c
B:
	aR = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	g = aR
	goto C
D:
	h = Fn4131(m, g, -1, 1)
	a = m.M
	if h == 0 {
		w = g
		x = 1788
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[23])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ac == 0 {
		goto E
	}
	aU = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	i = aU
F:
	ad = 1788
	if i != 0 {
		goto G
	}
	o = h
	u = 0
	v = ad
	goto j
E:
	aV = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	i = aV
	goto F
G:
	aW = m.Env.PyObject_SetItem(m, i, f, h)
	a = m.M
	if aW < 0 {
		o = h
		u = i
		v = ad
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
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
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		l = ai
		goto f
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	l = ak
	goto f
}
func Fn4506(m *base.Module) int32 {
	a := m.M
	var O, b, u, c, j, P, Q, R, S, T, U, v, k, V, W, X int32
	var Y, Z, aa, w, g, ab, ac, ad, ae, af, ag, ah, x, d, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, y, l, at, au, av, aw, ax int32
	var ay, z, f, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, A, h int32
	var aK, aL, B, aM, aN, aO, aP, C, n, aQ, aR, aS, aT, aU, aV, D int32
	var p, aW, aX, aY, aZ, a0, E, o, a1, a2, a3, a4, a5, a6, F, i int32
	var a7, a8, a9, ba, bb, bc, bd, G, e, be, bf, bg, bh, bi, r, bj int32
	var bk, bl, bm, bn, H, I, J, s, K, t, L, N, q int32
	var bo, bp, bq int64
	O = m.G0
	b = O - 96
	m.G0 = b
	u = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = u
		goto b
	}
	j = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	v = Fn4519(m, b+44, b+48, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
	w = Fn4519(m, b+40, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	x = Fn4519(m, b+36, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	bo = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bp
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	y = Fn4519(m, b+32, b+48, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	z = Fn4519(m, b+28, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	A = Fn4519(m, b+24, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))) = A
	if A == 0 {
		goto a
	}
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	C = Fn4519(m, b+20, b+48, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71]))) = C
	if C == 0 {
		goto a
	}
	n = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	D = Fn4519(m, b+16, b+48, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[28])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	E = Fn4519(m, b+12, b+48, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[28])))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	F = Fn4519(m, b+8, b+48, a4, a5, a6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	G = Fn4519(m, b+4, b+48, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bq = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bq
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	H = Fn4519(m, b, b+48, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))) = H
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
	s = 0
	if J == s {
		N = s
		goto c
	}
	q = s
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
		q = u
		goto b
	}
	t = -1
	L = K + t
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		q = t
		goto b
	}
	N = t
	goto c
}
func Fn5552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aN, d, c, aO, aP, L, aQ, aR, aS, l, N, aT, aU, aV, O, aW int32
	var aX, P, Q, t, aY, R, S, T, C, aZ, a0, D, b, o, h, a1 int32
	var a2, U, a3, E, V, F, W, X, G, H, Y, Z, a4, a5, a6, aa int32
	var ab, ac, ad, ae, I, af, u, ag, ah, a7, e, ai, a8, a9, ba, aj int32
	var ak, al, bb, bc, bd, am, be, bf, an, n, ao, ap, bg, bh, bi, bj int32
	var aq, bk, bl, ar, f, as, at, au, av, v, aw, ax, ay, az, bm, aA int32
	var bn, bo, bp, bq, aB, aC, aD, p, q, r, s, w, x, y, z, aE int32
	var aF, i, j, k, aG, aH, aI, aJ, A, aK, aL, g, J, br, aM, B int32
	var K int32
	_, _ = aV, ba
	aN = m.G0
	d = aN - 32
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aO {
	case 0:
		goto t
	case 1:
		goto u
	default:
		K = 0
	}
k:
	m.G0 = d + 32
	return K
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5421(m, l0)
	a = m.M
	K = B
	goto k
a:
	J = 0
	br = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if br == J {
		B = J
		goto b
	}
	aM = m.G1
	Fn5553(m)
	a = m.M
	Fn5410(m, aM+35888, g, aM+2478)
	a = m.M
	B = J
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = aB
	goto k
c:
	if i == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if k == 0 {
		g = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		g = j
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		g = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = j
	goto a
l:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		i = w
		j = x
		k = z
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		i = w
		j = x
		k = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	i = w
	j = x
	k = z
	goto c
d:
	if r == 0 {
		i = p
		j = q
		k = s
		goto c
	}
	w = p
	x = q
	y = r
	z = s
	goto l
m:
	p = 0
	q = 269
	r = aC
	s = aD
	goto d
h:
	h = D
w:
	if o != 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = m.G14
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a1 != a2 {
		goto y
	}
	if U <= h {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(a3+h<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if V < 1073741824 {
		X = V
		G = E
		goto n
	}
	H = E
o:
	I = h + 1
	af = H
z:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	if u == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if e != 0 {
		goto A
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai + 86107
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, ai+62705, d+16)
	a = m.M
	aj = 271
B:
	ak = 0
	p = ak
	q = aj
	r = b
	s = ak
	goto d
u:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	if l2 == C {
		aC = T
		aD = C
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	D = a0
	b = T
	o = aZ
	goto h
t:
	aP = m.G5
	if l2 == aP {
		goto C
	}
	L = 269
	if l2 == 0 {
		g = L
		goto a
	}
	aQ = m.G1
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+36591)
	a = m.M
	g = L
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = N + 117444
		aT = m.G41
		aU = *(*int32)(unsafe.Add(a, uint32(aT)))
		aV = m.Env.PyErr_Format(m, aU, N+9038, d)
		a = m.M
		g = 270
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aW = m.G14
	if O == aW {
		goto D
	}
	aX = m.G13
	if O != aX {
		goto E
	}
D:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		Q = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	Q = 0
F:
	D = 0
	b = l
	o = Q
	goto h
E:
	t = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if t == 0 {
		g = 270
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if R != 0 {
		D = -1
		b = t
		o = R
		goto h
	}
	S = 0
	w = S
	x = 270
	y = t
	z = S
	goto l
G:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bo
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[98])))
	aB = Fn5407(m, bq, d+28, -2147483647)
	a = m.M
	if aB != 0 {
		goto v
	}
	aC = b
	aD = aA
	goto m
A:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
H:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = m.Env.PyObject_GetOptionalAttr(m, e, bb, d+24)
	a = m.M
	if bc != 0 {
		goto I
	}
	bd = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < am {
		goto J
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = am + 1
J:
	bf = m.G5
	n = bf
K:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[99])))
	bi = m.Env.PyObject_GetOptionalAttr(m, n, bh, d+24)
	a = m.M
	if bi != 0 {
		goto L
	}
	bj = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aq {
		goto M
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aq + 1
M:
	bl = m.G5
	f = bl
N:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
O:
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = f
	if v == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bm = m.G5
	if f == bm {
		h = I
		goto w
	}
	goto G
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto s
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		B = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	B = ae
	goto b
x:
	Y = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if Y != 0 {
		I = h
		af = Y
		goto z
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto e
	}
	a4 = m.G25
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = Fn5432(m, Z, a5)
	a = m.M
	if a6 != 0 {
		goto P
	}
	aj = 270
	goto B
n:
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
	H = G
	goto o
y:
	if U <= h {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		H = F
		goto o
	}
	X = W
	G = F
	goto n
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
I:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if an != 0 {
		n = an
		goto K
	}
	p = e
	q = 271
	r = b
	s = 0
	goto d
L:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if ar != 0 {
		f = ar
		goto N
	}
	p = 0
	q = 271
	r = b
	s = n
	goto d
}
func Fn5928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, o, H, w, I, x, J, az, aA, y, K, z, L int32
	var p, aB, aC, aD, aE, aF, N, A, B, O, aG, P, Q, C, f, g int32
	var aH, aI, aJ, aK, R, c, S, T, aL, D, aM, j, U, V, aN, aO int32
	var aP, W, d, X, aQ, E, aR, k, Y, Z, aS, aT, aU, aa, h, aV int32
	var aW, ab, ac, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, F, an int32
	var q, r, ao, ap, e, s, aq, ar, l, t, aX, aY, aZ, u, as, at int32
	var v, au, av, aw, n int32
	var a0 int64
	_, _ = aD, aZ
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 116441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+124861, b)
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
	Fn5700(m, aw+116390, 446, aw+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 116441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+124861, b+32)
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
	T = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[102])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[103])))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aL, D, aM)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[102])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[103])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, E, aR)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483645), int32(0))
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
	Fn5700(m, am+116390, 446, am+3818)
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
	aF = Fn5903(m, l3, H, b+64, b+56, l2, o, aE+116441)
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
	aA = Fn5903(m, l3, H, b+64, b+56, l2, o, az+116441)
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
	aN = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn5703(m, D)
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
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, Z, aT)
	a = m.M
	if aU == 0 {
		i = d
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aa = Fn5703(m, E)
	a = m.M
	if aa == 0 {
		i = d
		goto i
	}
	h = aa
	goto m
}
func Fn5942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, o, H, w, I, x, J, az, aA, y, K, z, L int32
	var p, aB, aC, aD, aE, aF, N, A, B, O, aG, P, Q, C, f, g int32
	var aH, aI, aJ, aK, R, c, S, T, aL, D, aM, j, U, V, aN, aO int32
	var aP, W, d, X, aQ, E, aR, k, Y, Z, aS, aT, aU, aa, h, aV int32
	var aW, ab, ac, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, F, an int32
	var q, r, ao, ap, e, s, aq, ar, l, t, aX, aY, aZ, u, as, at int32
	var v, au, av, aw, n int32
	var a0 int64
	_, _ = aD, aZ
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 113354
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+124861, b)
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
	Fn5700(m, aw+113303, 460, aw+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 113354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+124861, b+32)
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
	T = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[102])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[103])))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aL, D, aM)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[102])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[103])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, E, aR)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483645), int32(0))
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
	Fn5700(m, am+113303, 460, am+3818)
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
	aF = Fn5903(m, l3, H, b+64, b+56, l2, o, aE+113354)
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
	aA = Fn5903(m, l3, H, b+64, b+56, l2, o, az+113354)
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
	aN = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn5703(m, D)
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
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, Z, aT)
	a = m.M
	if aU == 0 {
		i = d
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aa = Fn5703(m, E)
	a = m.M
	if aa == 0 {
		i = d
		goto i
	}
	h = aa
	goto m
}
func Fn5987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, o, H, w, I, x, J, az, aA, y, K, z, L int32
	var p, aB, aC, aD, aE, aF, N, A, B, O, aG, P, Q, C, f, g int32
	var aH, aI, aJ, aK, R, c, S, T, aL, D, aM, j, U, V, aN, aO int32
	var aP, W, d, X, aQ, E, aR, k, Y, Z, aS, aT, aU, aa, h, aV int32
	var aW, ab, ac, ad, ae, af, ag, ah, i, ai, aj, ak, al, am, F, an int32
	var q, r, ao, ap, e, s, aq, ar, l, t, aX, aY, aZ, u, as, at int32
	var v, au, av, aw, n int32
	var a0 int64
	_, _ = aD, aZ
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 117011
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+124861, b)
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
	Fn5700(m, aw+116960, 523, aw+3818)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 117011
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+124861, b+32)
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
	T = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[102])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[103])))
	aM = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aL, D, aM)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[102])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[103])))
	aR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, E, aR)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483645), int32(0))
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
	Fn5700(m, am+116960, 523, am+3818)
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
	aF = Fn5903(m, l3, H, b+64, b+56, l2, o, aE+117011)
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
	aA = Fn5903(m, l3, H, b+64, b+56, l2, o, az+117011)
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
	aN = m.G22
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	W = Fn5703(m, D)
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
	aS = m.G22
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, Z, aT)
	a = m.M
	if aU == 0 {
		i = d
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aa = Fn5703(m, E)
	a = m.M
	if aa == 0 {
		i = d
		goto i
	}
	h = aa
	goto m
}
func Fn6488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, b, q, ao, r, s, w, t, x, ap, aq, y, ar, z, as, A int32
	var d, at, u, au, v, av, aw, ax, ay, h, az, aA, aB, B, i, aC int32
	var aD, aE, e, C, aF, aG, aH, aI, aJ, j, D, E, k, F, G, l int32
	var H, I, n, J, K, L, aK, N, f, c, aL, O, aM, aN, P, Q int32
	var aO, R, aP, S, aQ, aR, T, aS, U, aT, V, aU, aV, W, aW, X int32
	var aX, Y, aY, aZ, a0, a1, Z, aa, ab, ac, o, ad, g, ae, af, ag int32
	var ah, ai, aj, ak, al, p int32
	var am, a2, a3 int64
	_, _, _, _ = ay, aB, aE, aJ
	an = m.G0
	b = an - 144
	m.G0 = b
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = am
	q = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	a2 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 27635
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, h+124861, b+16)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if k == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if n == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = K
	if K != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	L = m.G1
	Fn6399(m, L+93936, 33, L+2793)
	a = m.M
	p = 0
f:
	m.G0 = b + 144
	return p
s:
	aK = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[111])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aL)+76))
	if O == 0 {
		goto t
	}
	aM = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, f)
	a = m.M
	P = aM
u:
	Q = 0
	if Q <= P {
		goto v
	}
	o = 40
g:
	ad = m.G1
	Fn6399(m, ad+93936, o, ad+2793)
	a = m.M
	g = Q
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		p = g
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		p = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = g
	goto f
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if e != 0 {
		goto s
	}
	C = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = m.G15
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, C+109862, b+48)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, i+124861, b+64)
	a = m.M
	goto a
j:
	if l2 != 2 {
		goto r
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 94045
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, v+109862, b)
	a = m.M
	goto a
k:
	ap = m.G1
	aq = Fn6483(m, l3, l1+l2<<2, b+96, b+128, l2, r, ap+94045)
	a = m.M
	if aq < 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y != 0 {
		d = y
		goto w
	}
	ar = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < z {
		goto x
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = z + 1
x:
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	d = A
w:
	if 2 <= uint32(l2) {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if at == 0 {
		B = l2
		goto p
	}
	u = l2 + 1
	if u == 2 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b+128+u<<2)))
	if au != 0 {
		goto i
	}
	B = u
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	goto k
q:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	goto l
t:
	aN = m.Env.PyObject_SetAttr(m, c, N, f)
	a = m.M
	P = aN
	goto u
v:
	aO = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[112])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aP)+76))
	if S == 0 {
		goto A
	}
	aQ = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, c, R, e)
	a = m.M
	T = aQ
B:
	if 0 <= T {
		goto C
	}
	o = 41
	goto g
A:
	aR = m.Env.PyObject_SetAttr(m, c, R, e)
	a = m.M
	T = aR
	goto B
C:
	aS = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[113])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if V == 0 {
		goto D
	}
	aU = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, d)
	a = m.M
	W = aU
E:
	if 0 <= W {
		goto F
	}
	o = 42
	goto g
D:
	aV = m.Env.PyObject_SetAttr(m, c, U, d)
	a = m.M
	W = aV
	goto E
F:
	aW = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[114])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if Y == 0 {
		goto G
	}
	aY = m.G5
	aZ = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, aY)
	a = m.M
	Z = aZ
H:
	if 0 <= Z {
		goto I
	}
	o = 43
	goto g
G:
	a0 = m.G5
	a1 = m.Env.PyObject_SetAttr(m, c, X, a0)
	a = m.M
	Z = a1
	goto H
I:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto m
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto m
}
func Fn7453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[116])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 59769
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27635
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+124861, b)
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
	Fn7353(m, S+59743, 307, S+2057)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 59769
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27635
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+124861, b+32)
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
	ab = Fn7404(m, l3, y, b+56, t, b+72, l2, g, aa+59769, t)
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
	W = Fn7404(m, l3, y, b+56, q, b+72, l2, g, V+59769, q)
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
func Fn7789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, D, E, e, F, aB, u, v, G, w, H, I, J, aC int32
	var aD, K, x, y, L, aE, N, O, z, i, j, aF, aG, aH, aI, P int32
	var A, Q, B, R, p, aJ, aK, aL, g, h, c, S, aM, d, f, T int32
	var U, V, W, aN, X, aO, Y, aP, aQ, Z, q, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, k, an, ao, l, ap, aq, ar, as int32
	var n, r, aR, aS, aT, s, at, au, t, av, aw, ax, ay, az, o int32
	var aU int64
	_, _ = aL, aT
	C = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = 2
	if D < l2 {
		goto t
	}
	E = D
u:
	e = m.Env.PyTuple_FromArray(m, l1+8, E+-2)
	a = m.M
	if e == 0 {
		o = C
		goto b
	}
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aU = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto k
	}
	if u == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
v:
	I = 2
	if l2 < I {
		goto z
	}
	J = I
A:
	aC = m.G1
	aD = Fn7790(m, l3, l1+l2<<2, b+56, b+72, J, u, aC+94045)
	a = m.M
	if aD < 0 {
		goto k
	}
	if 1 < l2 {
		goto c
	}
	K = (2 - l2) & 3
	if K == 0 {
		z = l2
		goto B
	}
	x = b + 72 + l2<<2
	y = l2
	L = K
C:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if aE == 0 {
		n = y
		goto d
	}
	N = y + 1
	O = L + -1
	if O != 0 {
		x = x + 4
		y = N
		L = O
		goto C
	}
	z = N
B:
	if uint32(l2+1) < 3 {
		goto c
	}
	i = b + 72 + z<<2
	j = z
D:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		n = j
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto E
	}
	n = j + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+124861, b+32)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ax {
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
	az = m.G1
	Fn7750(m, az+92826, 27, az+2309)
	a = m.M
	o = C
b:
	m.G0 = b + 80
	return o
t:
	E = l2
	goto u
F:
	n = j + 2
	goto d
G:
	n = j + 3
	goto d
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
H:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	d = m.Env.PySequence_List(m, e)
	a = m.M
	if d == 0 {
		goto m
	}
	f = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	if f == 0 {
		goto m
	}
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
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[119])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if Y == 0 {
		goto I
	}
	aP = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, h, X, f)
	a = m.M
	Z = aP
J:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z < 0 {
		goto K
	}
	if 1073741823 < q {
		goto p
	}
	aa = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		k = ab
		goto g
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	k = ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		l = k
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		l = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = k
h:
	if g == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ar {
		o = l
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		o = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = l
	goto b
j:
	if l2 < 2 {
		goto L
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto c
z:
	J = l2
	goto A
E:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto G
	}
	P = j + 4
	if P != 2 {
		i = i + 16
		j = P
		goto D
	}
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+124861, b)
	a = m.M
	goto e
q:
	am = m.G1
	Fn7750(m, am+92826, 28, am+2309)
	a = m.M
	k = 0
	goto g
a:
	ak = m.G1
	Fn7750(m, ak+92826, 28, ak+2309)
	a = m.M
	al = 0
	if h != 0 {
		k = al
		goto g
	}
	l = al
	goto h
r:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto a
K:
	if 1073741823 < q {
		goto q
	}
	ai = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	aj = f
	goto r
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		aj = d
		goto r
	}
	goto a
I:
	aQ = m.Env.PyObject_SetAttr(m, h, X, f)
	a = m.M
	Z = aQ
	goto J
}
func Fn7809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, D, E, e, F, aB, u, v, G, w, H, I, J, aC int32
	var aD, K, x, y, L, aE, N, O, z, i, j, aF, aG, aH, aI, P int32
	var A, Q, B, R, p, aJ, aK, aL, g, h, c, S, aM, d, f, T int32
	var U, V, W, aN, X, aO, Y, aP, aQ, Z, q, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, k, an, ao, l, ap, aq, ar, as int32
	var n, r, aR, aS, aT, s, at, au, t, av, aw, ax, ay, az, o int32
	var aU int64
	_, _ = aL, aT
	C = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = 2
	if D < l2 {
		goto t
	}
	E = D
u:
	e = m.Env.PyTuple_FromArray(m, l1+8, E+-2)
	a = m.M
	if e == 0 {
		o = C
		goto b
	}
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aU = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto k
	}
	if u == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
v:
	I = 2
	if l2 < I {
		goto z
	}
	J = I
A:
	aC = m.G1
	aD = Fn7790(m, l3, l1+l2<<2, b+56, b+72, J, u, aC+94045)
	a = m.M
	if aD < 0 {
		goto k
	}
	if 1 < l2 {
		goto c
	}
	K = (2 - l2) & 3
	if K == 0 {
		z = l2
		goto B
	}
	x = b + 72 + l2<<2
	y = l2
	L = K
C:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if aE == 0 {
		n = y
		goto d
	}
	N = y + 1
	O = L + -1
	if O != 0 {
		x = x + 4
		y = N
		L = O
		goto C
	}
	z = N
B:
	if uint32(l2+1) < 3 {
		goto c
	}
	i = b + 72 + z<<2
	j = z
D:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if aF == 0 {
		n = j
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aG != 0 {
		goto E
	}
	n = j + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27635
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+124861, b+32)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ax {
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
	az = m.G1
	Fn7750(m, az+88725, 69, az+2309)
	a = m.M
	o = C
b:
	m.G0 = b + 80
	return o
t:
	E = l2
	goto u
F:
	n = j + 2
	goto d
G:
	n = j + 3
	goto d
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	c = m.Env.PyList_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
H:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	d = m.Env.PySequence_List(m, e)
	a = m.M
	if d == 0 {
		goto m
	}
	f = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	if f == 0 {
		goto m
	}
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
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aN = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[122])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if Y == 0 {
		goto I
	}
	aP = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, h, X, f)
	a = m.M
	Z = aP
J:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z < 0 {
		goto K
	}
	if 1073741823 < q {
		goto p
	}
	aa = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		k = ab
		goto g
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	k = ad
g:
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		l = k
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		l = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = k
h:
	if g == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= ar {
		o = l
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		o = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = l
	goto b
j:
	if l2 < 2 {
		goto L
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto c
z:
	J = l2
	goto A
E:
	aH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aH == 0 {
		goto F
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aI == 0 {
		goto G
	}
	P = j + 4
	if P != 2 {
		i = i + 16
		j = P
		goto D
	}
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27635
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+124861, b)
	a = m.M
	goto e
q:
	am = m.G1
	Fn7750(m, am+88725, 70, am+2309)
	a = m.M
	k = 0
	goto g
a:
	ak = m.G1
	Fn7750(m, ak+88725, 70, ak+2309)
	a = m.M
	al = 0
	if h != 0 {
		k = al
		goto g
	}
	l = al
	goto h
r:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto a
K:
	if 1073741823 < q {
		goto q
	}
	ai = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	aj = f
	goto r
m:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if d == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah == 0 {
		aj = d
		goto r
	}
	goto a
I:
	aQ = m.Env.PyObject_SetAttr(m, h, X, f)
	a = m.M
	Z = aQ
	goto J
}
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aC, b, L, j, z, A, N, B, O, C, P, aD, aE, Q, k int32
	var R, D, S, l, T, E, aF, n, aG, aH, aI, o, U, V, p, W int32
	var X, q, Y, F, G, H, Z, r, aa, I, s, ab, t, c, aJ, ac int32
	var aK, aL, d, aM, ad, ae, af, aN, aO, aP, u, ag, ah, v, ai, aj int32
	var ak, J, K, al, am, an, ao, ap, e, f, aq, g, ar, as, at, au int32
	var av, w, aw, ax, x, ay, az, y, aA, aB, h int32
	var aQ, aR int64
	_, _, _ = aI, aM, aP
	i = 0
	aC = m.G0
	b = aC - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == i {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 72843
	aM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto u
	}
	ad = d + 6745
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 1 {
		goto w
	}
	ae = 3
x:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	if l2 < 1 {
		goto y
	}
	af = d + 27635
z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, d+124861, b)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	ak = m.G1
	Fn8765(m, ak+72788, 579, ak+3787)
	a = m.M
	h = 0
b:
	m.G0 = b + 96
	return h
n:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = Fn8758(m, f, ap, aq)
	a = m.M
	if e == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g != 0 {
		goto A
	}
	av = m.G1
	Fn8765(m, av+72788, 584, av+3787)
	a = m.M
A:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto i
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		h = g
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aA {
		h = g
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aB
	if aB != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	h = g
	goto b
B:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < al {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = al + 1
C:
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
D:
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
	ap = b + 64
	e = K
	f = J
	aq = 3
	goto n
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
E:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = m.G12
	if aK == aL {
		goto B
	}
	ap = b + 68
	e = 0
	f = c
	aq = -2147483646
	goto n
j:
	switch l2 + -1 {
	case 0:
		F = 0
		G = i
		goto q
	case 1:
		X = i
		goto r
	case 2:
		goto F
	default:
		goto t
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
k:
	aD = m.G1
	aE = Fn8903(m, l3, l1+l2<<2, b+64, b+80, l2, z, aD+72843)
	a = m.M
	if aE < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		D = Q
		goto G
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	D = k
G:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		E = S
		goto I
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)+12))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	E = l
I:
	if l2 != 0 {
		t = D
		c = E
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aF != 0 {
		t = D
		c = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 72843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	aG = m.G15
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, n+124861, b+32)
	a = m.M
	goto d
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto k
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto l
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto m
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if F != 0 {
		I = F
		goto O
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	I = r
O:
	if G != 0 {
		t = I
		c = G
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	t = I
	c = s
	goto c
r:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	F = q
	G = X
	goto q
F:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	X = p
	goto r
u:
	ad = d + 7219
	goto v
w:
	ae = 1
	goto x
y:
	af = d + 125320
	goto z
}
func Fn9796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, G, ay, n, H, w, I, x, J, az, aA, y, K, z, L int32
	var o, aB, aC, aD, aE, aF, N, A, B, O, aG, P, Q, C, f, g int32
	var aH, aI, aJ, aK, R, c, S, T, aL, aM, d, U, V, aN, aO, aP int32
	var aQ, W, X, Y, Z, aa, ab, aR, aS, h, aT, aU, i, ac, ad, ae int32
	var af, ag, ah, p, q, ai, aj, j, ak, al, am, an, ao, D, aV, r int32
	var E, F, ap, e, s, aq, ar, k, t, aW, aX, aY, u, as, at, v int32
	var au, av, aw, l int32
	var aZ int64
	_, _ = aD, aY
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	aZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aZ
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
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 414
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+124861, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	aw = m.G1
	Fn9657(m, aw+390, 1331, aw+2429)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 414
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+124861, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
x:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d != 0 {
		goto y
	}
	j = 1333
f:
	ak = m.G1
	Fn9657(m, ak+390, j, ak+2429)
	a = m.M
	D = c
z:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	r = 0
	E = D
	F = aV
A:
	if 1073741823 < F {
		e = r
		goto g
	}
	ap = F + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	if ap != 0 {
		e = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = r
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		l = e
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		l = e
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = e
	goto d
m:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto B
	}
	A = l2
	B = b + 72 + l2<<2
	O = N
C:
	aG = *(*int32)(unsafe.Add(a, uint32(B)))
	if aG == 0 {
		k = A
		goto a
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto C
	}
	C = P
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
D:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		k = f
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aI != 0 {
		goto E
	}
	k = f + 1
	goto a
s:
	aE = m.G1
	aF = Fn9762(m, l3, H, b+56, b+72, l2, n, aE+414)
	a = m.M
	if aF < 0 {
		goto b
	}
	goto m
j:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	az = m.G1
	aA = Fn9762(m, l3, H, b+56, b+72, l2, n, az+414)
	a = m.M
	if aA < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aJ == 0 {
		goto v
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aK == 0 {
		goto w
	}
	R = f + 4
	if R != 2 {
		f = R
		g = g + 16
		goto D
	}
	goto e
n:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	an = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9657(m, an+390, am, an+2429)
	a = m.M
	if ao != 0 {
		D = ao
		goto z
	}
	e = 0
	goto g
y:
	aN = m.G18
	if d == aN {
		goto o
	}
	aO = m.G17
	if d == aO {
		goto o
	}
	aP = m.G5
	if d != aP {
		goto J
	}
o:
	aQ = m.G18
	X = base.B2i32(d == aQ)
K:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if X == 0 {
		goto L
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa <= 1073741823 {
		goto M
	}
	e = c
	goto g
q:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		j = q
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj == 0 {
		al = p
		am = q
		goto n
	}
	j = q
	goto f
J:
	W = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= W {
		X = W
		goto K
	}
	p = d
	q = 1333
	goto q
L:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[128])))
	h = Fn9642(m, aS)
	a = m.M
	if h == 0 {
		goto i
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[129])))
	i = Fn9655(m, h, aU, 0)
	a = m.M
	if i != 0 {
		goto N
	}
	p = h
	q = 1336
	goto q
M:
	ab = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	r = c
	E = c
	F = ab
	goto A
O:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 1336
	if ag != 0 {
		j = ah
		goto f
	}
	al = i
	am = ah
	goto n
i:
	j = 1336
	goto f
N:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ae = 0
	Fn9698(m, i, ae, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af <= 1073741823 {
		goto O
	}
	goto i
	goto i
}
func Fn9814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, ar, b, as, y, z, F, at, au, h, r, av, aw, ax, s, G int32
	var f, ay, H, az, I, aA, t, aB, aC, aD, J, K, aE, e, o, aF int32
	var L, aG, N, aH, aI, c, O, P, Q, A, aJ, R, S, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, u, T, aV, v, B, U, d, aW int32
	var V, aX, W, aY, aZ, i, j, X, Y, a0, w, a1, a2, a3, Z, g int32
	var aa, ab, ac, a4, a5, ad, a6, a7, C, ae, af, ag, ah, ai, aj, ak int32
	var al, am, D, k, l, n, an, p, x, ao, ap, aq, q int32
	var a8 int64
	_, _ = ax, aD
	E = 0
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	as = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == E {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, t+124861, b)
	a = m.M
a:
	aq = m.G1
	Fn9657(m, aq+98997, 1570, aq+2429)
	a = m.M
	q = 0
c:
	m.G0 = b + 80
	return q
h:
	o = 0
	if e == o {
		k = o
		l = o
		n = o
		goto b
	}
	aF = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[132])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if N == 0 {
		goto s
	}
	aH = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	c = aH
t:
	if c != 0 {
		goto u
	}
	O = 0
	k = e
	l = O
	n = O
b:
	Fn9629(m, k)
	a = m.M
	Fn9629(m, l)
	a = m.M
	Fn9629(m, n)
	a = m.M
	an = m.G1
	Fn9657(m, an+98997, 1571, an+2429)
	a = m.M
	p = o
v:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		q = p
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		q = p
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = p
	goto c
w:
	aE = m.Env.PyObject_GetAttr(m, f, H)
	a = m.M
	e = aE
	goto h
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
d:
	ay = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[131])))
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if I == 0 {
		goto w
	}
	aA = m.T0[I].(func(*base.Module, int32, int32) int32)(m, f, H)
	a = m.M
	e = aA
	goto h
f:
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
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	f = s
	goto d
g:
	at = m.G1
	au = Fn9762(m, l3, l1+l2<<2, b+64, b+60, l2, y, at+99445)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au < 0 {
		goto x
	}
	if l2 != 0 {
		f = h
		goto d
	}
	if h != 0 {
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 125320
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, r+124861, b+32)
	a = m.M
	goto a
q:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto g
s:
	aI = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	c = aI
	goto t
u:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G27
	if A != aJ {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R <= 1073741823 {
		goto B
	}
	d = c
e:
	aW = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[134])))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if W == 0 {
		goto C
	}
	aY = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	i = aY
D:
	if i != 0 {
		goto E
	}
	D = 0
j:
	k = d
	l = 0
	n = D
	goto b
k:
	if 1073741823 < B {
		d = v
		goto e
	}
	U = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		d = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = v
	goto e
A:
	aK = m.G26
	if A != aK {
		goto F
	}
	aL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+44))
	aN = m.T0[aM].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = aN
l:
	if u != 0 {
		goto G
	}
	T = 0
	k = T
	l = c
	n = T
	goto b
B:
	S = R + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	v = c
	B = S
	goto k
F:
	aO = m.G10
	if A == aO {
		aP = m.G10
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		u = aR
		goto l
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[133])))
	aU = m.Env.PyObject_Format(m, c, aT)
	a = m.M
	u = aU
	goto l
G:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u
	B = aV
	goto k
C:
	aZ = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	i = aZ
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	j = Fn9643(m, i, b+64|4, -2147483648)
	a = m.M
	if j == 0 {
		k = d
		l = i
		n = 0
		goto b
	}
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
	a0 = m.G1
	w = m.Env.PyObject_Repr(m, j)
	a = m.M
	if w == 0 {
		D = j
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[133])))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = m.G27
	if a2 == a3 {
		g = w
		goto H
	}
	Z = Fn9815(m, w, a1)
	a = m.M
	if Z == 0 {
		D = j
		goto j
	}
	g = Z
H:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ac = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = 2
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = 25
	ag = 31
	ah = 7
	ai = Fn9783(m, b+64, 4, a6+a7+C, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(C)%32))&ah|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(C)%32))&ah))
	a = m.M
	if ai == 0 {
		k = d
		l = g
		n = 0
		goto b
	}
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
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	p = ai
	goto v
}
func Fn9817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, K, at, n, L, v, N, w, O, au, av, x, P, y, Q int32
	var o, aw, ax, ay, az, aA, R, z, A, S, aB, T, U, B, g, h int32
	var aC, aD, aE, aF, V, aG, W, d, C, aH, X, aI, aJ, c, D, aK int32
	var i, aL, aM, E, aN, aO, aP, e, aQ, aR, aS, aT, aU, F, Y, Z int32
	var aV, j, aa, ab, aW, aX, ac, ad, ae, p, q, af, ag, ah, G, ai int32
	var aY, H, I, aj, J, ak, f, r, al, am, k, s, aZ, a0, a1, t int32
	var an, ao, u, ap, aq, ar, l int32
	var a2 int64
	_, _ = ay, a1
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	a2 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a2
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto k
	}
	L = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11475
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+124861, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	ar = m.G1
	Fn9657(m, ar+11460, 1577, ar+2429)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11475
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27635
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, s+124861, b+32)
	a = m.M
	goto b
v:
	k = g + 2
	goto a
w:
	k = g + 3
	goto a
e:
	aG = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[139])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if X == 0 {
		goto x
	}
	aI = m.T0[X].(func(*base.Module, int32, int32) int32)(m, C, W)
	a = m.M
	c = aI
y:
	D = 1578
	if c != 0 {
		goto z
	}
	p = 0
	q = D
i:
	Fn9629(m, p)
	a = m.M
	af = m.G1
	Fn9657(m, af+11460, q, af+2429)
	a = m.M
	ag = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == ag {
		f = 0
		goto j
	}
	G = ah
	ai = ag
A:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	I = G
	aj = ai
	J = aY
B:
	if 1073741823 < J {
		goto m
	}
	ak = J + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	f = aj
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		l = f
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		l = f
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = f
	goto d
n:
	R = (2 - l2) & 3
	if R == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 72 + l2<<2
	S = R
D:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		k = z
		goto a
	}
	T = z + 1
	U = S + -1
	if U != 0 {
		z = T
		A = A + 4
		S = U
		goto D
	}
	B = T
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 72 + B<<2
E:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC == 0 {
		k = g
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aD != 0 {
		goto F
	}
	k = g + 1
	goto a
s:
	az = m.G1
	aA = Fn9762(m, l3, L, b+56, b+72, l2, n, az+11475)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn9762(m, l3, L, b+56, b+72, l2, n, au+11475)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto l
F:
	aE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aF == 0 {
		goto w
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto E
	}
	goto e
x:
	aJ = m.Env.PyObject_GetAttr(m, C, W)
	a = m.M
	c = aJ
	goto y
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	I = d
	aj = d
	J = H
	goto B
z:
	aK = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[140])))
	aL = m.G5
	if i != aL {
		goto K
	}
	aM = m.G5
	if c != aM {
		goto f
	}
	j = 1
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if j == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G27
	if aW != aX {
		goto M
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac <= 1073741823 {
		goto N
	}
	f = d
	goto j
O:
	aV = m.Env.PyUnicode_Equal(m, c, i)
	a = m.M
	j = base.B2i32(aV != 0)
	goto g
f:
	e = m.Env.PyObject_RichCompare(m, c, i, int32(2))
	a = m.M
	if e == 0 {
		p = c
		q = D
		goto i
	}
	aQ = m.G18
	if e == aQ {
		goto q
	}
	aR = m.G17
	if e == aR {
		goto q
	}
	aS = m.G5
	if e != aS {
		goto P
	}
q:
	aT = m.G18
	F = base.B2i32(e == aT)
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if 0 <= F {
		j = F
		goto g
	}
	p = c
	q = D
	goto i
K:
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = m.G10
	if E == aN {
		goto f
	}
	aO = m.G26
	if E != aO {
		goto R
	}
	if c != i {
		goto f
	}
	j = 1
	goto g
R:
	aP = m.G27
	if E != aP {
		goto f
	}
	if c != i {
		goto O
	}
	j = 1
	goto g
P:
	aU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	F = aU
	goto Q
M:
	ae = m.Env.PyObject_Str(m, d)
	a = m.M
	if ae != 0 {
		G = d
		ai = ae
		goto A
	}
	p = 0
	q = 1579
	goto i
L:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad <= 1073741823 {
		goto S
	}
	f = d
	goto j
N:
	H = ac + 1
	goto o
S:
	H = ad + 1
	goto o
}
func Fn10017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, w, x, G, y, at, au, h, q, av, aw, ax, r int32
	var H, s, I, ay, z, az, k, J, t, aA, aB, aC, K, L, N, aD int32
	var aE, aF, O, g, aG, aH, A, B, P, Q, R, S, l, T, j, U int32
	var V, c, W, X, Y, Z, aI, aJ, aK, aL, aa, ab, i, ac, aM, ad int32
	var C, aN, ae, af, ag, d, aO, n, aP, aQ, aR, D, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, ah, ai, u, aj, ak, al, e, am, an, o, E, f int32
	var v, ao, ap, aq, p int32
	var a0 int64
	_, _ = ax, aC
	F = 0
	ar = m.G0
	b = ar - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	as = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == F {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 12186
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, t+124861, b)
	a = m.M
c:
	aq = m.G1
	Fn9941(m, aq+12158, 13, aq+2356)
	a = m.M
	p = 0
e:
	m.G0 = b + 64
	return p
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		p = f
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		p = f
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ap
	if ap != 0 {
		p = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto e
l:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = E
	goto a
d:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	if o == 1073741823 {
		f = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		f = e
		goto a
	}
	E = e
	goto l
b:
	al = m.G1
	Fn9941(m, al+12158, 14, al+2356)
	a = m.M
	f = 0
	goto a
g:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = m.G12
	if aG == aH {
		goto v
	}
	l = g
	T = b + 60
	j = 0
	U = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	V = 0
	c = Fn9965(m, l, T, U, V)
	a = m.M
	if j == V {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if c == 0 {
		goto b
	}
	aI = m.G18
	if c == aI {
		goto o
	}
	aJ = m.G17
	if c == aJ {
		goto o
	}
	aK = m.G5
	if c != aK {
		goto x
	}
o:
	aL = m.G18
	ab = base.B2i32(c == aL)
y:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab == 0 {
		goto z
	}
	if 1073741823 < i {
		goto p
	}
	ac = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aM = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[144])))
	C = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if ae == 0 {
		goto A
	}
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, C, ad)
	a = m.M
	if af != 0 {
		d = af
		goto q
	}
	goto b
B:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto C
	}
	aD = m.G22
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, N, aE)
	a = m.M
	if aF == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	O = Fn9943(m, z)
	a = m.M
	if O == 0 {
		goto b
	}
	g = O
	goto g
D:
	if h == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
i:
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[142])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[143])))
	az = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ay, z, az)
	a = m.M
	if k == 0 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < J {
		g = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = J + 1
	g = k
	goto g
j:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	s = r
	goto i
k:
	y = 0
	at = m.G1
	au = Fn10018(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, at+12186, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au < y {
		goto D
	}
	if l2 != 0 {
		s = h
		goto i
	}
	if h != 0 {
		s = h
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 12186
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 125320
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+124861, b+32)
	a = m.M
	goto c
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto k
v:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
H:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto r
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	l = A
	T = b + 56
	j = B
	U = 2
	goto w
s:
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
x:
	aa = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aa < 0 {
		u = c
		goto s
	}
	ab = aa
	goto y
q:
	aO = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[145])))
	aP = m.G5
	if n != aP {
		goto I
	}
	aQ = m.G5
	aR = m.G18
	if d != aQ {
		goto f
	}
	e = aR
	goto d
A:
	ag = m.Env.PyObject_GetAttr(m, C, ad)
	a = m.M
	if ag == 0 {
		goto b
	}
	d = ag
	goto q
z:
	if 1073741823 < i {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		E = c
		goto l
	}
	f = c
	goto a
f:
	ai = m.Env.PyObject_RichCompare(m, d, n, int32(2))
	a = m.M
	if ai != 0 {
		e = ai
		goto d
	}
	u = d
	goto s
I:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G10
	if D == aS {
		goto f
	}
	aT = m.G26
	if D != aT {
		goto J
	}
	aU = m.G18
	if d == n {
		e = aU
		goto d
	}
	goto f
J:
	aV = m.G27
	if D != aV {
		goto f
	}
	aW = m.G18
	if d == n {
		e = aW
		goto d
	}
	aX = m.G17
	aY = m.G18
	aZ = m.Env.PyUnicode_Equal(m, d, n)
	a = m.M
	if aZ != 0 {
		goto K
	}
	ah = aX
L:
	e = ah
	goto d
K:
	ah = aY
	goto L
}
func Fn10726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, c, U, l, n, h, V, W, X, Y, r, Z, aa, ab, ac int32
	var s, ad, ae, af, ag, t, ah, ai, aj, ak, u, al, am, an, ao, v int32
	var ap, aq, ar, as, w, at, au, av, aw, x, ax, ay, az, aA, y, aB int32
	var aC, aD, aE, z, aF, aG, aH, aI, A, aJ, aK, aL, d, aM, B, aN int32
	var C, aO, aP, aQ, e, aR, D, aS, E, aT, aU, aV, f, aW, F, aX int32
	var G, aY, aZ, a0, H, a1, a2, I, i, a3, a4, a5, o, p, j, J int32
	var K, L, N, a6, O, a7, q, k, P, Q, a8, R, S int32
	var g, a9, ba, bb, bc, bd int64
	_ = a5
	T = m.G0
	b = T - 128
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	c = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bd
	if l3 == 0 {
		goto d
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < l {
		o = l
		goto a
	}
	if n == 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
	h = 0
	V = m.G1
	W = Fn10720(m, l3, l1+l2<<2, b+32, h, b+80, h, n, V+16631, h)
	a = m.M
	if W < h {
		o = l
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X != 0 {
		goto k
	}
	Y = m.G18
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < r {
		goto l
	}
	Z = m.G18
	*(*int32)(unsafe.Add(a, uint32(Z))) = r + 1
l:
	aa = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab != 0 {
		goto m
	}
	ac = m.G18
	s = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < s {
		goto n
	}
	ad = m.G18
	*(*int32)(unsafe.Add(a, uint32(ad))) = s + 1
n:
	ae = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af != 0 {
		goto o
	}
	ag = m.G18
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < t {
		goto p
	}
	ah = m.G18
	*(*int32)(unsafe.Add(a, uint32(ah))) = t + 1
p:
	ai = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj != 0 {
		goto q
	}
	ak = m.G17
	u = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < u {
		goto r
	}
	al = m.G17
	*(*int32)(unsafe.Add(a, uint32(al))) = u + 1
r:
	am = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an != 0 {
		goto s
	}
	ao = m.G17
	v = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < v {
		goto t
	}
	ap = m.G17
	*(*int32)(unsafe.Add(a, uint32(ap))) = v + 1
t:
	aq = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar != 0 {
		goto u
	}
	as = m.G17
	w = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < w {
		goto v
	}
	at = m.G17
	*(*int32)(unsafe.Add(a, uint32(at))) = w + 1
v:
	au = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
u:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av != 0 {
		goto w
	}
	aw = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < x {
		goto x
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = x + 1
x:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az != 0 {
		goto y
	}
	aA = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < y {
		goto z
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = y + 1
z:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
y:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aD != 0 {
		goto A
	}
	aE = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < z {
		goto B
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = z + 1
B:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
A:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH != 0 {
		goto f
	}
	aI = m.G52
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < A {
		goto C
	}
	aJ = m.G52
	*(*int32)(unsafe.Add(a, uint32(aJ))) = A + 1
C:
	aK = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
f:
	a6 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < O {
		goto D
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = O + 1
D:
	q = 0
E:
	k = *(*int32)(unsafe.Add(a, uint32(b+80+q)))
	if k == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	a8 = m.G5
	R = q + 4
	if R != 40 {
		q = R
		goto E
	}
	S = a8
F:
	m.G0 = b + 128
	return S
a:
	p = o
G:
	j = *(*int32)(unsafe.Add(a, uint32(b+80+p)))
	if j == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	L = p + 4
	if L != 40 {
		p = L
		goto G
	}
	N = m.G1
	Fn10601(m, N+16607, 104, N+2275)
	a = m.M
	S = 0
	goto F
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 16631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	a3 = m.G15
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, i+124861, b)
	a = m.M
	o = I
	goto a
d:
	if l2 != 0 {
		goto e
	}
	aL = m.G18
	d = *(*int32)(unsafe.Add(a, uint32(aL)))
	if d < 1073741824 {
		goto H
	}
	aM = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
I:
	aN = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
g:
	aP = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = m.G17
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if e < 1073741824 {
		goto J
	}
	aR = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
K:
	aS = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
h:
	aU = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	aV = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(aV)))
	if f < 1073741824 {
		goto L
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
i:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
j:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = m.G52
	H = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < H {
		goto M
	}
	a1 = m.G52
	*(*int32)(unsafe.Add(a, uint32(a1))) = H + 1
M:
	a2 = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	goto f
N:
	C = m.G18
	*(*int32)(unsafe.Add(a, uint32(C))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	if 1073741821 < d {
		goto g
	}
	aO = m.G18
	*(*int32)(unsafe.Add(a, uint32(aO))) = d + 3
	goto g
H:
	B = m.G18
	*(*int32)(unsafe.Add(a, uint32(B))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if d != 1073741823 {
		goto N
	}
	goto I
O:
	E = m.G17
	*(*int32)(unsafe.Add(a, uint32(E))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	if 1073741821 < e {
		goto h
	}
	aT = m.G17
	*(*int32)(unsafe.Add(a, uint32(aT))) = e + 3
	goto h
J:
	D = m.G17
	*(*int32)(unsafe.Add(a, uint32(D))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	if e != 1073741823 {
		goto O
	}
	goto K
P:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	if 1073741821 < f {
		goto j
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = f + 3
	goto j
L:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	if f != 1073741823 {
		goto P
	}
	goto i
	goto i
}
func Fn10734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aM, e, f, aN, aO, I, aP, aQ, aR, aS, J, x, aT, K, aU, aV int32
	var y, aW, L, N, z, aX, O, aY, aZ, P, A, Q, a0, R, o, S int32
	var T, a1, U, V, B, a2, W, a3, a4, X, Y, Z, aa, l, b, ab int32
	var g, C, a5, ac, ad, D, ae, n, af, E, ag, h, ah, i, a6, ai int32
	var aj, F, a7, ak, a8, a9, al, am, j, an, ao, ap, aq, ar, as, p int32
	var at, au, q, av, aw, r, s, ax, ay, az, aA, aB, aC, aD, aE, k int32
	var t, u, ba, bb, v, aF, aG, aH, aI, aJ, aK, c, d, G, bc, aL int32
	var w, H int32
	_ = bb
	aM = m.G0
	e = aM - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aN {
	case 0:
		goto s
	case 1:
		goto t
	default:
		H = 0
	}
o:
	m.G0 = e + 16
	return H
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10617(m, l0)
	a = m.M
	H = w
	goto o
a:
	G = 0
	bc = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if bc == G {
		w = G
		goto b
	}
	aL = m.G1
	Fn10737(m)
	a = m.M
	Fn10601(m, aL+48943, d, aL+2275)
	a = m.M
	w = G
	goto b
p:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = 0
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	if g == C {
		goto u
	}
	a5 = m.G5
	if g != a5 {
		goto v
	}
u:
	if g == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c:
	ag = 0
	h = ag
	ah = C
	i = ag
w:
	Fn10736(m, b, e+12, e+8, e+4)
	a = m.M
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[152])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a7)+76))
	if ak == 0 {
		goto x
	}
	a8 = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, F, ai, aj)
	a = m.M
	al = a8
y:
	am = *(*int32)(unsafe.Add(a, uint32(b)+92))
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ah
	if -1 < al {
		goto z
	}
	if j == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	if i == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto e
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if h == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = 249
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s == 0 {
		c = b
		d = r
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		c = b
		d = r
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		c = b
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = b
	d = r
	goto a
t:
	if l2 != 0 {
		goto A
	}
	l = 247
	goto p
s:
	aO = m.G5
	if l2 == aO {
		goto B
	}
	I = 242
	if l2 == 0 {
		c = l1
		d = I
		goto a
	}
	aP = m.G1
	aQ = m.G15
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+36591)
	a = m.M
	c = l1
	d = I
	goto a
B:
	aS = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[152])))
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if K == 0 {
		goto C
	}
	aU = m.T0[K].(func(*base.Module, int32, int32) int32)(m, x, J)
	a = m.M
	y = aU
D:
	if y != 0 {
		goto E
	}
	c = l1
	d = 244
	goto a
C:
	aV = m.Env.PyObject_GetAttr(m, x, J)
	a = m.M
	y = aV
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	aW = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[152])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if O == 0 {
		goto F
	}
	aY = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, z, L, N)
	a = m.M
	P = aY
G:
	if 0 <= P {
		goto H
	}
	l = 246
	goto p
F:
	aZ = m.Env.PyObject_SetAttr(m, z, L, N)
	a = m.M
	P = aZ
	goto G
H:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		R = A
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = a0
I:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	H = R
	goto o
A:
	a1 = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[152])))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+76))
	if W == 0 {
		goto J
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, B, U, V)
	a = m.M
	X = a3
K:
	if 0 <= X {
		goto L
	}
	c = l1
	d = 249
	goto a
J:
	a4 = m.Env.PyObject_SetAttr(m, B, U, V)
	a = m.M
	X = a4
	goto K
L:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		w = Y
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	w = aa
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
M:
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if n != 0 {
		goto N
	}
	E = 0
q:
	h = E
	ah = g
	i = D
	goto w
N:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		E = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = af + 1
	E = n
	goto q
x:
	a9 = m.Env.PyObject_SetAttr(m, F, ai, aj)
	a = m.M
	al = a9
	goto y
z:
	if j == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if h == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ba == k {
		goto r
	}
	bb = m.Env.PyException_SetTraceback(m, u, k)
	a = m.M
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	if v == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if k == 0 {
		c = b
		d = l
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		c = b
		d = l
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		c = b
		d = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	c = b
	d = l
	goto a
}
func Fn11201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aB, b, aC, G, H, Q, I, aD, aE, g, n, aF, aG, aH, o int32
	var R, c, aI, S, aJ, T, aK, p, aL, aM, aN, U, V, aO, h, k int32
	var W, J, aP, q, aQ, aR, aS, X, d, Y, Z, aT, aa, aU, ab, aV int32
	var aW, i, ac, aX, r, aY, aZ, a0, ad, e, ae, af, a1, ag, a2, ah int32
	var a3, a4, j, a5, s, a6, a7, a8, ai, f, aj, ak, t, a9, ba, bb int32
	var bc, al, am, u, bd, be, bf, K, L, N, an, ao, v, w, x, y int32
	var ap, aq, ar, as, at, au, av, O, z, A, B, C, D, aw, ax, E int32
	var F, ay, az, aA, l int32
	var bg int64
	_, _ = aH, aN
	P = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aC = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bg
	if l3 == P {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+124861, b)
	a = m.M
a:
	aA = m.G1
	Fn11051(m, aA+99227, 268, aA+2158)
	a = m.M
	l = 0
b:
	m.G0 = b + 96
	return l
h:
	k = 270
	W = 0
	if h != 0 {
		goto t
	}
	J = 0
	v = J
	w = J
	x = J
	y = k
c:
	z = v
	A = 0
	B = w
	C = x
	D = y
d:
	Fn11025(m, A)
	a = m.M
	Fn11025(m, z)
	a = m.M
	Fn11025(m, B)
	a = m.M
	Fn11025(m, C)
	a = m.M
	aw = m.G1
	Fn11051(m, aw+99227, D, aw+2158)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ax == 0 {
		l = W
		goto b
	}
	E = ax
	F = W
u:
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		l = F
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		l = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	l = F
	goto b
v:
	aO = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	h = aO
	goto h
w:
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
e:
	aI = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[154])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if T == 0 {
		goto v
	}
	aK = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	h = aK
	goto h
f:
	if l2 != 1 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = R + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto e
g:
	I = 0
	aD = m.G1
	aE = Fn11157(m, l3, l1+l2<<2, b+64, I, b+60, l2, G, aD+99445, I)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE < I {
		goto w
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 99445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+124861, b+32)
	a = m.M
	goto a
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Q + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto g
i:
	O = 0
	z = O
	A = h
	B = O
	C = O
	D = k
	goto d
j:
	av = 0
	z = d
	A = i
	B = av
	C = av
	D = k
	goto d
k:
	z = d
	A = j
	B = e
	C = 0
	D = 271
	goto d
z:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	E = c
	F = ao
	goto u
t:
	aP = m.G1
	q = m.Env.PyObject_Repr(m, h)
	a = m.M
	if q == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[155])))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = m.G27
	if aR == aS {
		d = q
		goto A
	}
	X = Fn11169(m, q, aQ)
	a = m.M
	if X == 0 {
		goto i
	}
	d = X
A:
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
	aT = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[156])))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if ab == 0 {
		goto B
	}
	aV = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	i = aV
C:
	if i != 0 {
		goto D
	}
	ac = 0
	v = d
	w = ac
	x = ac
	y = k
	goto c
B:
	aW = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	i = aW
	goto C
D:
	aX = m.G1
	r = m.Env.PyObject_Repr(m, i)
	a = m.M
	if r == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[155])))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = m.G27
	if aZ == a0 {
		e = r
		goto E
	}
	ad = Fn11169(m, r, aY)
	a = m.M
	if ad == 0 {
		goto j
	}
	e = ad
E:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a1 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[157])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ah == 0 {
		goto F
	}
	a3 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	j = a3
G:
	if j != 0 {
		goto H
	}
	v = d
	w = e
	x = 0
	y = 271
	goto c
F:
	a4 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	j = a4
	goto G
H:
	a5 = m.G1
	s = m.Env.PyObject_Repr(m, j)
	a = m.M
	if s == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[155])))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = m.G27
	if a7 == a8 {
		f = s
		goto I
	}
	ai = Fn11169(m, s, a6)
	a = m.M
	if ai == 0 {
		goto k
	}
	f = ai
I:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	t = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	al = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	u = 7
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = 25
	L = 31
	N = 2
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ao = Fn11170(m, b+64, u, bd+be+bf+71, am<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(am)>>(uint(N)%32))&u|(al<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(al)>>(uint(N)%32))&u)|(an<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(an)>>(uint(N)%32))&u))
	a = m.M
	if ao != 0 {
		goto z
	}
	v = d
	w = e
	x = f
	y = k
	goto c
}
func Fn11485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aA, b, aB, A, B, K, C, aC, aD, f, t, aE, aF, aG, u int32
	var L, i, aH, N, aI, O, aJ, v, aK, aL, aM, P, Q, aN, c, w int32
	var R, x, S, aO, T, U, j, aP, aQ, V, W, X, Y, g, Z, aR int32
	var k, aS, aT, aU, aV, aW, d, aa, ab, ac, ad, aX, aY, D, aZ, a0 int32
	var a1, l, y, ae, af, ag, a2, a3, E, h, ah, ai, a4, a5, n, o int32
	var p, aj, ak, al, a6, a7, a8, e, am, a9, ba, an, ao, ap, aq, F int32
	var G, H, I, ar, as, at, q, r, au, av, z, aw, ax, ay, s int32
	var bb, az int64
	_, _, _, _ = aG, aM, aP, a3
	J = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aB = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == J {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 125320
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+124861, b)
	a = m.M
a:
	ay = m.G1
	Fn11392(m, ay+97545, 166, ay+1743)
	a = m.M
	s = 0
b:
	m.G0 = b + 80
	return s
i:
	w = 167
	if c != 0 {
		goto t
	}
	o = 0
	p = w
c:
	aj = 0
	F = aj
	G = o
	H = aj
	I = p
j:
	Fn11374(m, G)
	a = m.M
	Fn11374(m, H)
	a = m.M
	ar = m.G1
	Fn11392(m, ar+97545, I, ar+1743)
	a = m.M
	q = F
	r = 0
u:
	if q == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		s = r
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		s = r
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		s = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = r
	goto b
v:
	aN = m.Env.PyObject_GetAttr(m, i, N)
	a = m.M
	c = aN
	goto i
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
e:
	aH = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[163])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if O == 0 {
		goto v
	}
	aJ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, i, N)
	a = m.M
	c = aJ
	goto i
g:
	if l2 != 1 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	i = u
	goto e
h:
	C = 0
	aC = m.G1
	aD = Fn11476(m, l3, l1+l2<<2, b+64, C, b+76, l2, A, aC+98090, C)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD < C {
		goto w
	}
	if l2 != 0 {
		i = f
		goto e
	}
	if f != 0 {
		i = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125320
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+124861, b+32)
	a = m.M
	goto a
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto h
z:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	q = n
	r = an
	goto u
l:
	F = ao
	G = 0
	H = ap
	I = aq
	goto j
A:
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
	a6 = m.G5
	if n != a6 {
		e = n
		goto B
	}
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[171])))
	e = a8
B:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
C:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[172])))
	an = m.Env.PyUnicode_Concat(m, ba, e)
	a = m.M
	if an != 0 {
		goto z
	}
	ao = n
	ap = e
	aq = 168
	goto l
t:
	R = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[164])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[165])))
	if S < 1 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aO != 16 {
		goto n
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[165]))) = U
	j = *(*int32)(unsafe.Add(a, uint32(T+1061780+U<<2)+1808))
	az = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(j))) = az
	aP = m.Env.PyObject_Init(m, j, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	g = j
D:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
E:
	aR = m.G2
	k = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	d = Fn11487(m, aS, aR+6255, aT, g, aU, aV, aW)
	a = m.M
	if d == 0 {
		l = g
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aY)
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	if aX != D {
		aZ = m.G1
		a0 = m.G9
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
		m.Env.PyErr_SetString(m, a1, aZ+54900)
		a = m.M
		F = 0
		G = D
		H = d
		I = w
		goto j
	}
	a2 = m.G5
	a3 = Fn11409(m, d, a2, b+64)
	a = m.M
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(E)
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h == E {
		ao = E
		ap = d
		aq = w
		goto l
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
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[173])))
	n = m.Env.PyUnicode_Join(m, a5, h)
	a = m.M
	if n != 0 {
		goto A
	}
	o = h
	p = w
	goto c
f:
	y = 167
	ae = m.G1
	Fn11392(m, ae+35562, y, ae+1743)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		o = c
		p = y
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		o = c
		p = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = c
	p = y
	goto c
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+152))
	V = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if V != 0 {
		g = V
		goto D
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		l = W
		goto f
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	l = Y
	goto f
}
func Fn11491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aA, b, aB, A, B, K, C, aC, aD, f, t, aE, aF, aG, u int32
	var L, i, aH, N, aI, O, aJ, v, aK, aL, aM, P, Q, aN, c, w int32
	var R, x, S, aO, T, U, j, aP, aQ, V, W, X, Y, g, Z, aR int32
	var k, aS, aT, aU, aV, aW, d, aa, ab, ac, ad, aX, aY, D, aZ, a0 int32
	var a1, l, y, ae, af, ag, a2, a3, E, h, ah, ai, a4, a5, n, o int32
	var p, aj, ak, al, a6, a7, a8, e, am, a9, ba, an, ao, ap, aq, F int32
	var G, H, I, ar, as, at, q, r, au, av, z, aw, ax, ay, s int32
	var bb, az int64
	_, _, _, _ = aG, aM, aP, a3
	J = 0
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aB = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == J {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 125320
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+124861, b)
	a = m.M
a:
	ay = m.G1
	Fn11392(m, ay+97591, 237, ay+1743)
	a = m.M
	s = 0
b:
	m.G0 = b + 80
	return s
i:
	w = 238
	if c != 0 {
		goto t
	}
	o = 0
	p = w
c:
	aj = 0
	F = aj
	G = o
	H = aj
	I = p
j:
	Fn11374(m, G)
	a = m.M
	Fn11374(m, H)
	a = m.M
	ar = m.G1
	Fn11392(m, ar+97591, I, ar+1743)
	a = m.M
	q = F
	r = 0
u:
	if q == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		s = r
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		s = r
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax != 0 {
		s = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = r
	goto b
v:
	aN = m.Env.PyObject_GetAttr(m, i, N)
	a = m.M
	c = aN
	goto i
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
e:
	aH = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[174])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if O == 0 {
		goto v
	}
	aJ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, i, N)
	a = m.M
	c = aJ
	goto i
g:
	if l2 != 1 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	i = u
	goto e
h:
	C = 0
	aC = m.G1
	aD = Fn11476(m, l3, l1+l2<<2, b+64, C, b+76, l2, A, aC+98090, C)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD < C {
		goto w
	}
	if l2 != 0 {
		i = f
		goto e
	}
	if f != 0 {
		i = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 125320
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+124861, b+32)
	a = m.M
	goto a
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto h
z:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	q = n
	r = an
	goto u
l:
	F = ao
	G = 0
	H = ap
	I = aq
	goto j
A:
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
	a6 = m.G5
	if n != a6 {
		e = n
		goto B
	}
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[171])))
	e = a8
B:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
C:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[179])))
	an = m.Env.PyUnicode_Concat(m, ba, e)
	a = m.M
	if an != 0 {
		goto z
	}
	ao = n
	ap = e
	aq = 239
	goto l
t:
	R = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[175])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[176])))
	if S < 1 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aO != 16 {
		goto n
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[176]))) = U
	j = *(*int32)(unsafe.Add(a, uint32(T+1061780+U<<2)+1844))
	az = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(j))) = az
	aP = m.Env.PyObject_Init(m, j, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	g = j
D:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
E:
	aR = m.G2
	k = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170])))
	d = Fn11487(m, aS, aR+6256, aT, g, aU, aV, aW)
	a = m.M
	if d == 0 {
		l = g
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aY)
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	if aX != D {
		aZ = m.G1
		a0 = m.G9
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
		m.Env.PyErr_SetString(m, a1, aZ+54900)
		a = m.M
		F = 0
		G = D
		H = d
		I = w
		goto j
	}
	a2 = m.G5
	a3 = Fn11409(m, d, a2, b+64)
	a = m.M
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(E)
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h == E {
		ao = E
		ap = d
		aq = w
		goto l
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
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[173])))
	n = m.Env.PyUnicode_Join(m, a5, h)
	a = m.M
	if n != 0 {
		goto A
	}
	o = h
	p = w
	goto c
f:
	y = 238
	ae = m.G1
	Fn11392(m, ae+35616, y, ae+1743)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		o = c
		p = y
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		o = c
		p = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = c
	p = y
	goto c
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+152))
	V = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if V != 0 {
		g = V
		goto D
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		l = W
		goto f
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	l = Y
	goto f
}
func Fn11495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+89973, 318, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+89973, 319, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+89779, 326, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+89779, 327, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+90072, 339, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+90072, 340, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+89878, 347, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+89878, 348, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+90020, 355, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+90020, 356, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+89826, 363, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+89826, 364, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+90118, 371, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+90118, 372, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+89924, 379, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+89924, 380, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+89346, 391, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+89346, 392, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[190])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+90354, 396, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+90354, 397, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+90303, 429, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+90303, 430, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[194])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+89433, 446, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+89433, 447, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[198])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+89577, 454, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+89577, 455, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[202])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+89483, 462, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+89483, 463, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[206])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, z, am, i, A, r, B, s, an, ao, t, ap, aq, ar, as int32
	var j, at, au, av, u, aw, ax, ay, k, az, aA, aB, f, C, aC, aD int32
	var aE, aF, aG, l, D, E, n, F, G, H, g, d, aH, aI, aJ, I int32
	var J, K, o, v, aK, aL, aM, L, N, aN, aO, c, O, P, w, Q int32
	var x, aP, e, R, aQ, aR, p, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, y, ad, ae, af, ag, h, ah, ai, aj, ak, q int32
	var aS int64
	_, _, _, _ = as, av, aB, aG
	al = m.G0
	b = al - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	z = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aS
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+124861, b+16)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	H = m.G1
	Fn11392(m, H+89734, 504, H+1743)
	a = m.M
	q = 0
e:
	m.G0 = b + 112
	return q
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto t
	}
	aH = m.G1
	aI = m.G6
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51400)
	a = m.M
b:
	ag = m.G1
	Fn11392(m, ag+89734, 505, ag+1743)
	a = m.M
	h = 0
h:
	if g == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto f
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		q = h
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		q = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = h
	goto e
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f != 0 {
		goto s
	}
	C = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+109862, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn11476(m, l3, A, b+96, u, b+88, l2, i, aw+94045, u)
	a = m.M
	if ax < u {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 125320
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+124861, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 94045
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G15
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+109862, b)
	a = m.M
	goto a
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	s = 0
	an = m.G1
	ao = Fn11476(m, l3, A, b+96, s, b+88, l2, i, an+94045, s)
	a = m.M
	if ao < s {
		goto a
	}
	goto i
t:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	J = b + 100
	K = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[183])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[184])))
	if v != aK {
		goto w
	}
	L = 24
x:
	N = *(*int32)(unsafe.Add(a, uint32(o+L)))
	if N == 0 {
		goto j
	}
	aN = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, J, -2147483646, 0)
	a = m.M
	c = aN
y:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		x = w
		goto z
	}
	Q = w + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	x = Q
z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aP = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[210])))
	if e == 0 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
B:
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[186])))
	p = m.Env.PyObject_VectorcallMethod(m, aR, b+96, int32(-2147483647), e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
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
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if p == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto h
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto h
j:
	aO = m.Env.PyObject_VectorcallDict(m, o, J, int32(-2147483646), int32(0))
	a = m.M
	c = aO
	goto y
w:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if aL&8 == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	L = aM
	goto x
A:
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ae = y
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad
C:
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn11752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, az, b, v, l, N, w, O, x, P, y, Q, z, R, A, S int32
	var B, aA, aB, C, T, D, U, E, V, F, W, G, X, n, aC, aD int32
	var aE, H, aF, aG, Y, I, Z, J, aH, aa, ab, K, c, d, aI, aJ int32
	var aK, aL, ac, e, f, g, h, i, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, j, p, aM, aN, aO, q, an, ao, r, ap, aq, s, ar int32
	var as, t, at, au, u, av, aw, ax, k int32
	var ay, aP, aQ, aR int64
	_, _ = aE, aO
	L = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	v = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == L {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 66131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+124861, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = m.G1
	Fn11546(m, ax+66101, 898, ax+2541)
	a = m.M
	k = 0
e:
	m.G0 = b + 128
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 66131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27635
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+124861, b+32)
	a = m.M
	goto c
w:
	j = d + 2
	goto a
x:
	j = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = Fn11753(m, e, f, g, h, i)
	a = m.M
	if e == 0 {
		goto j
	}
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
	if f == 0 {
		goto k
	}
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
	if g == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		k = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = o
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = o
	goto e
s:
	Y = (1 - l2) & 3
	if Y == 0 {
		K = l2
		goto y
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
z:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		j = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto z
	}
	K = aa
y:
	if uint32(l2+-2) < 3 {
		goto b
	}
	c = b + 96 + K<<2
	d = K
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		j = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aJ != 0 {
		goto B
	}
	j = d + 1
	goto a
t:
	H = 0
	aF = m.G1
	aG = Fn11665(m, l3, N, b+64, H, b+96, l2, l, aF+66131, H)
	a = m.M
	if aG < H {
		goto c
	}
	goto s
n:
	if l2 != 5 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = 0
	aA = m.G1
	aB = Fn11665(m, l3, N, b+64, B, b+96, l2, l, aA+66131, B)
	a = m.M
	if aB < B {
		goto c
	}
	if 4 < uint32(l2) {
		goto b
	}
	goto s
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto r
B:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL == 0 {
		goto x
	}
	ac = d + 4
	if ac != 5 {
		c = c + 16
		d = ac
		goto A
	}
	goto b
	goto b
}
func Fn11759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, az, b, v, l, N, w, O, x, P, y, Q, z, R, A, S int32
	var B, aA, aB, C, T, D, U, E, V, F, W, G, X, n, aC, aD int32
	var aE, H, aF, aG, Y, I, Z, J, aH, aa, ab, K, c, d, aI, aJ int32
	var aK, aL, ac, e, f, g, h, i, o, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, j, p, aM, aN, aO, q, an, ao, r, ap, aq, s, ar int32
	var as, t, at, au, u, av, aw, ax, k int32
	var ay, aP, aQ, aR int64
	_, _ = aE, aO
	L = 0
	az = m.G0
	b = az - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	v = m.G1
	aP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
	if l3 == L {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 49259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+124861, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if r == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	ax = m.G1
	Fn11546(m, ax+49229, 1100, ax+2541)
	a = m.M
	k = 0
e:
	m.G0 = b + 128
	return k
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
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
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 49259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27635
	aM = m.G15
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+124861, b+32)
	a = m.M
	goto c
w:
	j = d + 2
	goto a
x:
	j = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	o = Fn11760(m, e, f, g, h, i)
	a = m.M
	if e == 0 {
		goto j
	}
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
	if f == 0 {
		goto k
	}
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
	if g == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto m
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		k = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		k = o
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	if am != 0 {
		k = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = o
	goto e
s:
	Y = (1 - l2) & 3
	if Y == 0 {
		K = l2
		goto y
	}
	I = b + 96 + l2<<2
	Z = Y
	J = l2
z:
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if aH == 0 {
		j = J
		goto a
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		I = I + 4
		Z = ab
		J = aa
		goto z
	}
	K = aa
y:
	if uint32(l2+-2) < 3 {
		goto b
	}
	c = b + 96 + K<<2
	d = K
A:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI == 0 {
		j = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aJ != 0 {
		goto B
	}
	j = d + 1
	goto a
t:
	H = 0
	aF = m.G1
	aG = Fn11665(m, l3, N, b+64, H, b+96, l2, l, aF+49259, H)
	a = m.M
	if aG < H {
		goto c
	}
	goto s
n:
	if l2 != 5 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto b
o:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = A
	B = 0
	aA = m.G1
	aB = Fn11665(m, l3, N, b+64, B, b+96, l2, l, aA+49259, B)
	a = m.M
	if aB < B {
		goto c
	}
	if 4 < uint32(l2) {
		goto b
	}
	goto s
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	goto o
q:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	goto r
B:
	aK = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aL == 0 {
		goto x
	}
	ac = d + 4
	if ac != 5 {
		c = c + 16
		d = ac
		goto A
	}
	goto b
	goto b
}
