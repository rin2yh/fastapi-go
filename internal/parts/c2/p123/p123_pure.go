//go:build !arm64 && !amd64

package p123

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p122"
	"unsafe"
)

func Fn2649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 72201
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 122704
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+122245, b+16)
	a = m.M
b:
	Y = m.G1
	Fn2452(m, Y+72138, 264, Y+2445)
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
	Fn2427(m, i)
	a = m.M
	av = m.G1
	Fn2452(m, av+72138, k, av+2445)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 18170
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, ab+61685, b)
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
	o = *(*int32)(unsafe.Add(a, uint32(P+915796+Q<<2)+1496))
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
	aE = Fn2566(m, l3, l1+l2<<2, b+80, D, b+92, l2, B, aD+72201, D)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 72201
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 122704
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+122245, b+48)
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
	h = *(*int32)(unsafe.Add(a, uint32(ae+915796+af<<2)+1532))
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
	d = Fn2651(m, aW, aV+1255, aX, e, aY, aZ, a0)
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
	a2 = m.G29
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
	Fn2452(m, ap+34286, y, ap+2445)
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
func Fn2661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 72201
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 122704
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+122245, b+16)
	a = m.M
b:
	Y = m.G1
	Fn2452(m, Y+72172, 295, Y+2445)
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
	Fn2427(m, i)
	a = m.M
	av = m.G1
	Fn2452(m, av+72172, k, av+2445)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 19817
	aP = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, ab+61685, b)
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
	o = *(*int32)(unsafe.Add(a, uint32(P+915796+Q<<2)+1604))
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
	aE = Fn2566(m, l3, l1+l2<<2, b+80, E, b+92, l2, C, aD+72201, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 72201
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 122704
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, s+122245, b+48)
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
	h = *(*int32)(unsafe.Add(a, uint32(ae+915796+af<<2)+1640))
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
	d = Fn2651(m, aW, aV+1256, aX, e, aY, aZ, a0)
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
	a2 = m.G29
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
	Fn2452(m, ap+34328, y, ap+2445)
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
func Fn3581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52002
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, p+122245, b)
	a = m.M
a:
	aq = m.G1
	Fn3370(m, aq+51984, 1351, aq+3301)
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
	Fn3370(m, am+51984, k, am+3301)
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
	au = Fn3462(m, l3, l1+l2<<2, b+64, b+76, l2, w, at+52002)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 52002
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122704
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+122245, b+32)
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
	Fn3370(m, af+51984, 1352, af+3301)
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
	aK = m.G28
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
	aP = Fn3583(m, d)
	a = m.M
	f = aP
	goto l
C:
	aO = Fn3582(m, d)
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
func Fn4380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, b, n, o, p, K, L, N, q, r, O, P, i, s, Q, g int32
	var t, R, S, T, l, u, v, d, w, e, x, U, y, V, z, W int32
	var j, X, Y, Z, A, aa, c, ab, ac, ad, B, ae, af, h, C, D int32
	var E, f, F, G, H, I, k int32
	_, _ = T, Z
	J = m.G0
	b = J - 48
	m.G0 = b
	if l3 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if K&4 == o {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)+52))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	q = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q
	g = q
b:
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 95727
	R = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, t+122660, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a:
	A = m.G1
	Fn4266(m, A+95315, 201, A+1361)
	a = m.M
	k = 0
c:
	m.G0 = b + 48
	return k
f:
	if c == 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+87)))
	if ac&16 == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if B == 0 {
		goto h
	}
	ae = m.T0[B].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	h = ae
k:
	if h == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		f = h
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		f = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = h
d:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		k = f
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = f
	goto c
l:
	aa = m.Env.PyObject_GetAttr(m, d, y)
	a = m.M
	c = aa
	goto f
e:
	if l2 != 2 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
n:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
o:
	U = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if z == 0 {
		goto l
	}
	W = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	c = W
	goto f
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	O = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if O == r {
		goto a
	}
	P = m.Env.PyDict_Next(m, l3, b+40, b+44, int32(0))
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if P != 1 {
		g = i
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = Q
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+122245, b)
	a = m.M
	goto a
g:
	Fn4244(m, c)
	a = m.M
	E = m.G1
	Fn4266(m, E+95315, 203, E+1361)
	a = m.M
	f = 0
	goto d
h:
	af = m.Env.PyObject_GetAttr(m, c, e)
	a = m.M
	h = af
	goto k
}
func Fn4796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4666(m, l0)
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
	Fn4797(m)
	a = m.M
	Fn4655(m, aM+35496, g, aM+2246)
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
	a2 = m.G28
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai + 84747
	a8 = m.G11
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, ai+61685, d+16)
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
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+36199)
	a = m.M
	g = L
	goto a
C:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = N + 115234
		aT = m.G41
		aU = *(*int32)(unsafe.Add(a, uint32(aT)))
		aV = m.Env.PyErr_Format(m, aU, N+8717, d)
		a = m.M
		g = 270
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aW = m.G28
	if O == aW {
		goto D
	}
	aX = m.G29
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[21])))
	aB = Fn4652(m, bq, d+28, -2147483647)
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
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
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
	a4 = m.G18
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = Fn4677(m, Z, a5)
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
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 114231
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
	Fn4944(m, aw+114132, 446, aw+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 114231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+122245, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[27])))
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
	Fn4944(m, am+114132, 446, am+3579)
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
	aF = Fn5146(m, l3, H, b+64, b+56, l2, o, aE+114231)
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
	aA = Fn5146(m, l3, H, b+64, b+56, l2, o, az+114231)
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
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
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
	aS = m.G13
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
	aa = Fn4947(m, E)
	a = m.M
	if aa == 0 {
		i = d
		goto i
	}
	h = aa
	goto m
}
func Fn5185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 111013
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
	Fn4944(m, aw+110962, 460, aw+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 111013
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+122245, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[28])))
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
	Fn4944(m, am+110962, 460, am+3579)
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
	aF = Fn5146(m, l3, H, b+64, b+56, l2, o, aE+111013)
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
	aA = Fn5146(m, l3, H, b+64, b+56, l2, o, az+111013)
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
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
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
	aS = m.G13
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
	aa = Fn4947(m, E)
	a = m.M
	if aa == 0 {
		i = d
		goto i
	}
	h = aa
	goto m
}
func Fn5230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 114801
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
	Fn4944(m, aw+114750, 523, aw+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 114801
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, t+122245, b+32)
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
	aL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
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
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[25])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[26])))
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[29])))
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
	Fn4944(m, am+114750, 523, am+3579)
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
	aF = Fn5146(m, l3, H, b+64, b+56, l2, o, aE+114801)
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
	aA = Fn5146(m, l3, H, b+64, b+56, l2, o, az+114801)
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
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, V, aO)
	a = m.M
	if aP == 0 {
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
	aS = m.G13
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
	aa = Fn4947(m, E)
	a = m.M
	if aa == 0 {
		i = d
		goto i
	}
	h = aa
	goto m
}
func Fn5376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, C, aK, h, S, T, aL, aM, aN int32
	var U, c, aO, V, aP, W, aQ, aR, d, p, X, aS, aT, D, E, Y int32
	var Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j, q int32
	var al, am, r, an, ao, k, s, aU, aV, aW, t, ap, aq, u, ar, as int32
	var at, l int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 114275
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
d:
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
	Fn4944(m, at+114239, 2660, at+3579)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 114275
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+122245, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32])))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, C, aK)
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
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[33])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto w
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aQ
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
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G27
	if aS == aT {
		goto z
	}
	i = d
	g = 0
	ac = b + 60
	ad = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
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
	A = b + 72 + l2<<2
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
	f = b + 72 + B<<2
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
	aC = Fn5146(m, l3, G, b+56, b+72, l2, n, aB+114275)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	ax = Fn5146(m, l3, G, b+56, b+72, l2, n, aw+114275)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	Fn4944(m, ak+114239, 2660, ak+3579)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, T, aM)
	a = m.M
	if aN == 0 {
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
	aR = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aR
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
	ac = b + 56
	ad = 2
	goto A
}
func Fn5380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, C, aK, h, S, T, aL, aM, aN int32
	var U, c, aO, V, aP, W, aQ, aR, d, p, X, aS, aT, D, E, Y int32
	var Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j, q int32
	var al, am, r, an, ao, k, s, aU, aV, aW, t, ap, aq, u, ar, as int32
	var at, l int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 110437
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
d:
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
	Fn4944(m, at+110401, 2664, at+3579)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 110437
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+122245, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32])))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, C, aK)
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
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[34])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto w
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aQ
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
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G27
	if aS == aT {
		goto z
	}
	i = d
	g = 0
	ac = b + 60
	ad = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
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
	A = b + 72 + l2<<2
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
	f = b + 72 + B<<2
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
	aC = Fn5146(m, l3, G, b+56, b+72, l2, n, aB+110437)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	ax = Fn5146(m, l3, G, b+56, b+72, l2, n, aw+110437)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	Fn4944(m, ak+110401, 2664, ak+3579)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, T, aM)
	a = m.M
	if aN == 0 {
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
	aR = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aR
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
	ac = b + 56
	ad = 2
	goto A
}
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	a2 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 27185
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, h+122245, b+16)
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
	Fn5641(m, L+92223, 33, L+2561)
	a = m.M
	p = 0
f:
	m.G0 = b + 144
	return p
s:
	aK = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[39])))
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
	Fn5641(m, ad+92223, o, ad+2561)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, C+107563, b+48)
	a = m.M
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 27185
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, i+122245, b+64)
	a = m.M
	goto a
j:
	if l2 != 2 {
		goto r
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 92332
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, v+107563, b)
	a = m.M
	goto a
k:
	ap = m.G1
	aq = Fn5725(m, l3, l1+l2<<2, b+96, b+128, l2, r, ap+92332)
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
	R = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[40])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[41])))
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
	X = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[42])))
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
func Fn7027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aU = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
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
	aD = Fn7028(m, l3, l1+l2<<2, b+56, b+72, J, u, aC+92332)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+122245, b+32)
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
	Fn6988(m, az+91113, 27, az+2097)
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
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+122245, b)
	a = m.M
	goto e
q:
	am = m.G1
	Fn6988(m, am+91113, 28, am+2097)
	a = m.M
	k = 0
	goto g
a:
	ak = m.G1
	Fn6988(m, ak+91113, 28, ak+2097)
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
func Fn7047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aU = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[47])))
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
	aD = Fn7028(m, l3, l1+l2<<2, b+56, b+72, J, u, aC+92332)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+122245, b+32)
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
	Fn6988(m, az+86976, 69, az+2097)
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
	X = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[48])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+122245, b)
	a = m.M
	goto e
q:
	am = m.G1
	Fn6988(m, am+86976, 70, am+2097)
	a = m.M
	k = 0
	goto g
a:
	ak = m.G1
	Fn6988(m, ak+86976, 70, ak+2097)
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
func Fn9026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	aZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 64516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+122245, b)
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
	Fn8890(m, aw+64492, 1317, aw+2197)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 64516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+122245, b+32)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[51])))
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
	j = 1319
f:
	ak = m.G1
	Fn8890(m, ak+64492, j, ak+2197)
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
	aF = Fn8994(m, l3, H, b+56, b+72, l2, n, aE+64516)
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
	aA = Fn8994(m, l3, H, b+56, b+72, l2, n, az+64516)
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
	Fn8890(m, an+64492, am, an+2197)
	a = m.M
	if ao != 0 {
		D = ao
		goto z
	}
	e = 0
	goto g
y:
	aN = m.G22
	if d == aN {
		goto o
	}
	aO = m.G21
	if d == aO {
		goto o
	}
	aP = m.G5
	if d != aP {
		goto J
	}
o:
	aQ = m.G22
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
	q = 1319
	goto q
L:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[52])))
	h = Fn8875(m, aS)
	a = m.M
	if h == 0 {
		goto i
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[53])))
	i = Fn8888(m, h, aU, 0)
	a = m.M
	if i != 0 {
		goto N
	}
	p = h
	q = 1322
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
	ah = 1322
	if ag != 0 {
		j = ah
		goto f
	}
	al = i
	am = ah
	goto n
i:
	j = 1322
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
	Fn8931(m, i, ae, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af <= 1073741823 {
		goto O
	}
	goto i
	goto i
}
func Fn9027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	aZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11218
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+122245, b)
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
	Fn8890(m, aw+11194, 1324, aw+2197)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11218
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+122245, b+32)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[54])))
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
	j = 1326
f:
	ak = m.G1
	Fn8890(m, ak+11194, j, ak+2197)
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
	aF = Fn8994(m, l3, H, b+56, b+72, l2, n, aE+11218)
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
	aA = Fn8994(m, l3, H, b+56, b+72, l2, n, az+11218)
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
	Fn8890(m, an+11194, am, an+2197)
	a = m.M
	if ao != 0 {
		D = ao
		goto z
	}
	e = 0
	goto g
y:
	aN = m.G22
	if d == aN {
		goto o
	}
	aO = m.G21
	if d == aO {
		goto o
	}
	aP = m.G5
	if d != aP {
		goto J
	}
o:
	aQ = m.G22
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
	q = 1326
	goto q
L:
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[52])))
	h = Fn8875(m, aS)
	a = m.M
	if h == 0 {
		goto i
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[55])))
	i = Fn8888(m, h, aU, 0)
	a = m.M
	if i != 0 {
		goto N
	}
	p = h
	q = 1329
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
	ah = 1329
	if ag != 0 {
		j = ah
		goto f
	}
	al = i
	am = ah
	goto n
i:
	j = 1329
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
	Fn8931(m, i, ae, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af <= 1073741823 {
		goto O
	}
	goto i
	goto i
}
func Fn9028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	aZ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+122245, b)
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
	Fn8890(m, aw+212, 1331, aw+2197)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 236
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+122245, b+32)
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
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[56])))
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
	Fn8890(m, ak+212, j, ak+2197)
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
	aF = Fn8994(m, l3, H, b+56, b+72, l2, n, aE+236)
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
	aA = Fn8994(m, l3, H, b+56, b+72, l2, n, az+236)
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
	Fn8890(m, an+212, am, an+2197)
	a = m.M
	if ao != 0 {
		D = ao
		goto z
	}
	e = 0
	goto g
y:
	aN = m.G22
	if d == aN {
		goto o
	}
	aO = m.G21
	if d == aO {
		goto o
	}
	aP = m.G5
	if d != aP {
		goto J
	}
o:
	aQ = m.G22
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
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[52])))
	h = Fn8875(m, aS)
	a = m.M
	if h == 0 {
		goto i
	}
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[57])))
	i = Fn8888(m, h, aU, 0)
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
	Fn8931(m, i, ae, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af <= 1073741823 {
		goto O
	}
	goto i
	goto i
}
func Fn9046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a8 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[58])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, t+122245, b)
	a = m.M
a:
	aq = m.G1
	Fn8890(m, aq+97241, 1570, aq+2197)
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
	L = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[60])))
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
	Fn8862(m, k)
	a = m.M
	Fn8862(m, l)
	a = m.M
	Fn8862(m, n)
	a = m.M
	an = m.G1
	Fn8890(m, an+97241, 1571, an+2197)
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
	H = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[59])))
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
	au = Fn8994(m, l3, l1+l2<<2, b+64, b+60, l2, y, at+97689)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, r+122245, b+32)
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
	aJ = m.G26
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
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[62])))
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
	aK = m.G24
	if A != aK {
		goto F
	}
	aL = m.G24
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
	aO = m.G25
	if A == aO {
		aP = m.G25
		aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
		aR = m.T0[aQ].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		u = aR
		goto l
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[61])))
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
	j = Fn8876(m, i, b+64|4, -2147483648)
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
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[61])))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = m.G26
	if a2 == a3 {
		g = w
		goto H
	}
	Z = Fn9047(m, w, a1)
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
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[64])))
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
	ai = Fn9015(m, b+64, 4, a6+a7+C, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(C)%32))&ah|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(C)%32))&ah))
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
func Fn9049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	a2 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 11153
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+122245, b)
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
	Fn8890(m, ar+11138, 1577, ar+2197)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11153
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, s+122245, b+32)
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
	W = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[67])))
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
	Fn8862(m, p)
	a = m.M
	af = m.G1
	Fn8890(m, af+11138, q, af+2197)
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
	aA = Fn8994(m, l3, L, b+56, b+72, l2, n, az+11153)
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
	av = Fn8994(m, l3, L, b+56, b+72, l2, n, au+11153)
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
	i = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[68])))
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
	aX = m.G26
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
	aQ = m.G22
	if e == aQ {
		goto q
	}
	aR = m.G21
	if e == aR {
		goto q
	}
	aS = m.G5
	if e != aS {
		goto P
	}
q:
	aT = m.G22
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
	aN = m.G25
	if E == aN {
		goto f
	}
	aO = m.G24
	if E != aO {
		goto R
	}
	if c != i {
		goto f
	}
	j = 1
	goto g
R:
	aP = m.G26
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
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, C, aK, h, S, T, aL, aM, aN int32
	var U, c, aO, V, aP, W, aQ, aR, d, p, X, aS, aT, D, E, Y int32
	var Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j, q int32
	var al, am, r, an, ao, k, s, aU, aV, aW, t, ap, aq, u, ar, as int32
	var at, l int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
d:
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
	Fn8890(m, at+65776, 2457, at+2197)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 65843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+122245, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[71])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[72])))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, C, aK)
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
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[73])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto w
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aQ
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
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G27
	if aS == aT {
		goto z
	}
	i = d
	g = 0
	ac = b + 60
	ad = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ae = Fn8876(m, i, ac, ad)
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
	A = b + 72 + l2<<2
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
	f = b + 72 + B<<2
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
	aC = Fn8994(m, l3, G, b+56, b+72, l2, n, aB+65843)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	ax = Fn8994(m, l3, G, b+56, b+72, l2, n, aw+65843)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	Fn8890(m, ak+65776, 2467, ak+2197)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, T, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn8893(m, C)
	a = m.M
	if U == 0 {
		goto a
	}
	c = U
	goto l
w:
	aR = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aR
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
	ac = b + 56
	ad = 2
	goto A
}
func Fn9127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, F, av, n, G, v, H, w, I, aw, ax, x, J, y, K int32
	var o, ay, az, aA, aB, aC, L, z, A, N, aD, O, P, B, e, f int32
	var aE, aF, aG, aH, Q, R, aI, aJ, C, aK, h, S, T, aL, aM, aN int32
	var U, c, aO, V, aP, W, aQ, aR, d, p, X, aS, aT, D, E, Y int32
	var Z, aa, ab, i, g, ac, ad, ae, af, ag, ah, ai, aj, ak, j, q int32
	var al, am, r, an, ao, k, s, aU, aV, aW, t, ap, aq, u, ar, as int32
	var at, l int32
	var aX int64
	_, _ = aA, aW
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aX = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
d:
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
	Fn8890(m, at+65737, 2508, at+2197)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 65843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+122245, b+32)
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
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[71])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[72])))
	aK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, C, aK)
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
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[74])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto w
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, V)
	a = m.M
	d = aQ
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
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G27
	if aS == aT {
		goto z
	}
	i = d
	g = 0
	ac = b + 60
	ad = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ae = Fn8876(m, i, ac, ad)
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
	A = b + 72 + l2<<2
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
	f = b + 72 + B<<2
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
	aC = Fn8994(m, l3, G, b+56, b+72, l2, n, aB+65843)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aw = m.G1
	ax = Fn8994(m, l3, G, b+56, b+72, l2, n, aw+65843)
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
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
	Fn8890(m, ak+65737, 2518, ak+2197)
	a = m.M
	j = 0
	goto B
v:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, T, aM)
	a = m.M
	if aN == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn8893(m, C)
	a = m.M
	if U == 0 {
		goto a
	}
	c = U
	goto l
w:
	aR = m.Env.PyObject_GetAttr(m, c, V)
	a = m.M
	d = aR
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
	ac = b + 56
	ad = 2
	goto A
}
func Fn9248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a0 = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 11901
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, t+122245, b)
	a = m.M
c:
	aq = m.G1
	Fn9173(m, aq+11873, 13, aq+2124)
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
	Fn9173(m, al+11873, 14, al+2124)
	a = m.M
	f = 0
	goto a
g:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = m.G27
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
	c = Fn9197(m, l, T, U, V)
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
	aI = m.G22
	if c == aI {
		goto o
	}
	aJ = m.G21
	if c == aJ {
		goto o
	}
	aK = m.G5
	if c != aK {
		goto x
	}
o:
	aL = m.G22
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
	ad = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[78])))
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
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, N, aE)
	a = m.M
	if aF == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	O = Fn9175(m, z)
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
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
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
	au = Fn9249(m, l3, l1+l2<<2, b+56, y, b+52, l2, w, at+11901, y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 11901
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 122704
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, q+122245, b+32)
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
	n = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[79])))
	aP = m.G5
	if n != aP {
		goto I
	}
	aQ = m.G5
	aR = m.G22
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
	aS = m.G25
	if D == aS {
		goto f
	}
	aT = m.G24
	if D != aT {
		goto J
	}
	aU = m.G22
	if d == n {
		e = aU
		goto d
	}
	goto f
J:
	aV = m.G26
	if D != aV {
		goto f
	}
	aW = m.G22
	if d == n {
		e = aW
		goto d
	}
	aX = m.G21
	aY = m.G22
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
func Fn9954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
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
	W = Fn9948(m, l3, l1+l2<<2, b+32, h, b+80, h, n, V+16441, h)
	a = m.M
	if W < h {
		o = l
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if X != 0 {
		goto k
	}
	Y = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < r {
		goto l
	}
	Z = m.G22
	*(*int32)(unsafe.Add(a, uint32(Z))) = r + 1
l:
	aa = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ab != 0 {
		goto m
	}
	ac = m.G22
	s = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < s {
		goto n
	}
	ad = m.G22
	*(*int32)(unsafe.Add(a, uint32(ad))) = s + 1
n:
	ae = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af != 0 {
		goto o
	}
	ag = m.G22
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < t {
		goto p
	}
	ah = m.G22
	*(*int32)(unsafe.Add(a, uint32(ah))) = t + 1
p:
	ai = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
o:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj != 0 {
		goto q
	}
	ak = m.G21
	u = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < u {
		goto r
	}
	al = m.G21
	*(*int32)(unsafe.Add(a, uint32(al))) = u + 1
r:
	am = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if an != 0 {
		goto s
	}
	ao = m.G21
	v = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < v {
		goto t
	}
	ap = m.G21
	*(*int32)(unsafe.Add(a, uint32(ap))) = v + 1
t:
	aq = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
s:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar != 0 {
		goto u
	}
	as = m.G21
	w = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < w {
		goto v
	}
	at = m.G21
	*(*int32)(unsafe.Add(a, uint32(at))) = w + 1
v:
	au = m.G21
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
	aI = m.G47
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < A {
		goto C
	}
	aJ = m.G47
	*(*int32)(unsafe.Add(a, uint32(aJ))) = A + 1
C:
	aK = m.G47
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
	Fn9830(m, N+16417, 104, N+2063)
	a = m.M
	S = 0
	goto F
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 16441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, i+122245, b)
	a = m.M
	o = I
	goto a
d:
	if l2 != 0 {
		goto e
	}
	aL = m.G22
	d = *(*int32)(unsafe.Add(a, uint32(aL)))
	if d < 1073741824 {
		goto H
	}
	aM = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
I:
	aN = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
g:
	aP = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = m.G21
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if e < 1073741824 {
		goto J
	}
	aR = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
K:
	aS = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
h:
	aU = m.G21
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
	a0 = m.G47
	H = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < H {
		goto M
	}
	a1 = m.G47
	*(*int32)(unsafe.Add(a, uint32(a1))) = H + 1
M:
	a2 = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
	goto f
N:
	C = m.G22
	*(*int32)(unsafe.Add(a, uint32(C))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	if 1073741821 < d {
		goto g
	}
	aO = m.G22
	*(*int32)(unsafe.Add(a, uint32(aO))) = d + 3
	goto g
H:
	B = m.G22
	*(*int32)(unsafe.Add(a, uint32(B))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if d != 1073741823 {
		goto N
	}
	goto I
O:
	E = m.G21
	*(*int32)(unsafe.Add(a, uint32(E))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	if 1073741821 < e {
		goto h
	}
	aT = m.G21
	*(*int32)(unsafe.Add(a, uint32(aT))) = e + 3
	goto h
J:
	D = m.G21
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
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9846(m, l0)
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
	Fn9965(m)
	a = m.M
	Fn9830(m, aL+48503, d, aL+2063)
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
	Fn9964(m, b, e+12, e+8, e+4)
	a = m.M
	a6 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[86])))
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
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+36199)
	a = m.M
	c = l1
	d = I
	goto a
B:
	aS = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[86])))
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
	L = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[86])))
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
	U = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[86])))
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
func Fn10428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bg = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[87])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, p+122245, b)
	a = m.M
a:
	aA = m.G1
	Fn10279(m, aA+97471, 268, aA+1946)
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
	Fn10253(m, A)
	a = m.M
	Fn10253(m, z)
	a = m.M
	Fn10253(m, B)
	a = m.M
	Fn10253(m, C)
	a = m.M
	aw = m.G1
	Fn10279(m, aw+97471, D, aw+1946)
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
	S = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[88])))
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
	aE = Fn10384(m, l3, l1+l2<<2, b+64, I, b+60, l2, G, aD+97689, I)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 97689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122704
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+122245, b+32)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[89])))
	aR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = m.G26
	if aR == aS {
		d = q
		goto A
	}
	X = Fn10396(m, q, aQ)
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
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[90])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[89])))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = m.G26
	if aZ == a0 {
		e = r
		goto E
	}
	ad = Fn10396(m, r, aY)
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
	ag = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[91])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[89])))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a8 = m.G26
	if a7 == a8 {
		f = s
		goto I
	}
	ai = Fn10396(m, s, a6)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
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
	ao = Fn10397(m, b+64, u, bd+be+bf+71, am<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(am)>>(uint(N)%32))&u|(al<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(al)>>(uint(N)%32))&u)|(an<<(uint(K)%32)>>(uint(L)%32)+int32(uint32(an)>>(uint(N)%32))&u))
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
func Fn10710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 96386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122704
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+122245, b)
	a = m.M
a:
	ay = m.G1
	Fn10618(m, ay+95841, 166, ay+1549)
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
	Fn10600(m, G)
	a = m.M
	Fn10600(m, H)
	a = m.M
	ar = m.G1
	Fn10618(m, ar+95841, I, ar+1549)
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
	N = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[97])))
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
	aD = Fn10701(m, l3, l1+l2<<2, b+64, C, b+76, l2, A, aC+96386, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 96386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122704
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+122245, b+32)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[105])))
	e = a8
B:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
C:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[106])))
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
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[98])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[99])))
	if S < 1 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aO != 16 {
		goto n
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[99]))) = U
	j = *(*int32)(unsafe.Add(a, uint32(T+1002036+U<<2)+1808))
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
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	d = Fn10712(m, aS, aR+5827, aT, g, aU, aV, aW)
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
		a0 = m.G17
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
		m.Env.PyErr_SetString(m, a1, aZ+54409)
		a = m.M
		F = 0
		G = D
		H = d
		I = w
		goto j
	}
	a2 = m.G5
	a3 = Fn10635(m, d, a2, b+64)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[107])))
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
	Fn10618(m, ae+35122, y, ae+1549)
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
func Fn10716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[96])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 96386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122704
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, v+122245, b)
	a = m.M
a:
	ay = m.G1
	Fn10618(m, ay+95887, 237, ay+1549)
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
	Fn10600(m, G)
	a = m.M
	Fn10600(m, H)
	a = m.M
	ar = m.G1
	Fn10618(m, ar+95887, I, ar+1549)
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
	N = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[108])))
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
	aD = Fn10701(m, l3, l1+l2<<2, b+64, C, b+76, l2, A, aC+96386, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 96386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122704
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+122245, b+32)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[105])))
	e = a8
B:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
C:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[113])))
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
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[109])))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[110])))
	if S < 1 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aO != 16 {
		goto n
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[110]))) = U
	j = *(*int32)(unsafe.Add(a, uint32(T+1002036+U<<2)+1844))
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
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	d = Fn10712(m, aS, aR+5828, aT, g, aU, aV, aW)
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
		a0 = m.G17
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
		m.Env.PyErr_SetString(m, a1, aZ+54409)
		a = m.M
		F = 0
		G = D
		H = d
		I = w
		goto j
	}
	a2 = m.G5
	a3 = Fn10635(m, d, a2, b+64)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[107])))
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
	Fn10618(m, ae+35176, y, ae+1549)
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
func Fn10720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+88224, 318, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+88224, 319, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[119])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+88030, 326, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+88030, 327, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[119])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+88323, 339, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+88323, 340, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[119])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+88129, 347, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+88129, 348, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[119])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+88271, 355, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+88271, 356, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[119])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+88077, 363, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+88077, 364, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[119])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+88369, 371, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+88369, 372, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[119])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+88175, 379, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+88175, 380, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[119])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+87828, 454, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+87828, 455, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[124])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[126])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+87734, 462, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+87734, 463, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[128])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	aS = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, j+122245, b+16)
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
	Fn10618(m, H+87985, 504, H+1549)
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
	m.Env.PyErr_SetString(m, aJ, aH+50908)
	a = m.M
b:
	ag = m.G1
	Fn10618(m, ag+87985, 505, ag+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, C+107563, b+48)
	a = m.M
	goto a
p:
	u = 0
	aw = m.G1
	ax = Fn10701(m, l3, A, b+96, u, b+88, l2, i, aw+92332, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k + 122704
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+122245, b+64)
	a = m.M
	goto a
g:
	if l2 != 1 {
		goto r
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 92332
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, t+107563, b)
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
	ao = Fn10701(m, l3, A, b+96, s, b+88, l2, i, an+92332, s)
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
	o = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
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
	e = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[132])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[120])))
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
func Fn10976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 64933
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+122245, b)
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
	Fn10771(m, ax+64903, 898, ax+2309)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 64933
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27185
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+122245, b+32)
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
	o = Fn10977(m, e, f, g, h, i)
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
	aG = Fn10889(m, l3, N, b+64, H, b+96, l2, l, aF+64933, H)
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
	aB = Fn10889(m, l3, N, b+64, B, b+96, l2, l, aA+64933, B)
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
func Fn10983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[135])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 48757
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+122245, b)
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
	Fn10771(m, ax+48727, 1100, ax+2309)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 48757
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27185
	aM = m.G10
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, p+122245, b+32)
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
	o = Fn10984(m, e, f, g, h, i)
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
	aG = Fn10889(m, l3, N, b+64, H, b+96, l2, l, aF+48757, H)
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
	aB = Fn10889(m, l3, N, b+64, B, b+96, l2, l, aA+48757, B)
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
func Fn11336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, I, aw, o, J, w, K, x, L, y, ax, ay, z, N, A int32
	var O, p, az, aA, aB, B, aC, aD, P, C, D, Q, aE, R, S, E int32
	var i, j, aF, aG, aH, aI, T, U, d, f, aJ, F, aK, k, V, W int32
	var aL, aM, aN, X, e, Y, q, Z, aa, aO, ab, aP, ac, aQ, aR, c int32
	var ad, ae, aS, aT, af, ag, G, ah, ai, aj, H, ak, g, al, r, s int32
	var am, an, h, ao, ap, l, t, aU, aV, aW, u, aq, ar, v, as, at int32
	var au, n int32
	var aX int64
	_, _ = aB, aW
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aX = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aX
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto j
	}
	J = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 16637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, p+122245, b)
	a = m.M
d:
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
	Fn11121(m, au+16610, 744, au+2982)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 16637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, t+122245, b+32)
	a = m.M
	goto c
t:
	l = i + 2
	goto b
u:
	l = i + 3
	goto b
f:
	U = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[139])))
	aK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, F, aK)
	a = m.M
	if k == 0 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		e = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	e = k
l:
	Y = m.Env.PyObject_IsInstance(m, d, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == -1 {
		goto w
	}
	if 1073741823 < q {
		goto m
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if Y == 0 {
		goto x
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		r = d
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
	r = d
n:
	if f == 0 {
		h = r
		goto h
	}
	s = r
y:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		h = s
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		h = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = s
h:
	if d == 0 {
		n = h
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		n = h
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = h
	goto e
o:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto z
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
A:
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if aE == 0 {
		l = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto A
	}
	E = R
z:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = E
	j = b + 72 + E<<2
B:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if aF == 0 {
		l = i
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aG != 0 {
		goto C
	}
	l = i + 1
	goto b
q:
	B = 0
	aC = m.G1
	aD = Fn11252(m, l3, J, b+56, B, b+72, l2, o, aC+16637, B)
	a = m.M
	if aD < B {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	ax = m.G1
	ay = Fn11252(m, l3, J, b+56, y, b+72, l2, o, ax+16637, y)
	a = m.M
	if ay < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
r:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
C:
	aH = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aI == 0 {
		goto u
	}
	T = i + 4
	if T != 2 {
		i = T
		j = j + 16
		goto B
	}
	goto f
a:
	al = m.G1
	Fn11121(m, al+16610, g, al+2982)
	a = m.M
	r = 0
	goto n
v:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto p
	}
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, W, aM)
	a = m.M
	if aN != 0 {
		goto H
	}
	g = 746
	goto a
p:
	X = Fn11124(m, F)
	a = m.M
	if X != 0 {
		e = X
		goto l
	}
	g = 746
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
w:
	H = 746
	if 1073741823 < q {
		g = H
		goto a
	}
	ak = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		g = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = H
	goto a
x:
	aO = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[140])))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ac == 0 {
		goto I
	}
	aQ = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	c = aQ
J:
	ad = 748
	if c == 0 {
		g = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	af = m.Env.PyObject_VectorcallMethod(m, aT, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto i
	}
	G = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ai = G
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah
L:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if af == 0 {
		g = ad
		goto a
	}
	s = af
	goto y
I:
	aR = m.Env.PyObject_GetAttr(m, f, ab)
	a = m.M
	c = aR
	goto J
}
