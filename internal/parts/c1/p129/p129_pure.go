//go:build !arm64 && !amd64

package p129

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p128"
	"unsafe"
)

func Fn457(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+85923)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+78289)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+85879)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G36
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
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
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G23
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn487(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+85923)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+78289)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+85879)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G36
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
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
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G23
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[1])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G12
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G12
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G11
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G11
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G11
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98797, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G43
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G12
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, S, b, T, l, n, q, U, V, e, g, W, X, Y, h, r int32
	var c, Z, s, aa, t, u, ab, ac, d, v, w, x, y, ad, ae, f int32
	var z, o, A, B, C, af, ag, D, E, F, ah, G, ai, H, I, i int32
	var aj, ak, al, J, K, am, L, an, N, ao, O, j, P, Q, R, k int32
	var ap int64
	_, _ = Y, al
	p = 0
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	T = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == p {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 72288
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 99017
	aj = m.G26
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, i+98397, b)
	a = m.M
a:
	R = m.G1
	Fn849(m, R+72096, 65, R+2265)
	a = m.M
	k = 0
d:
	m.G0 = b + 64
	return k
h:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		k = j
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto d
b:
	O = m.G1
	Fn849(m, O+72096, 65, O+2265)
	a = m.M
	j = 0
	goto h
i:
	am = m.G17
	L = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < L {
		goto b
	}
	an = m.G17
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = N
	if N != 0 {
		goto b
	}
	ao = m.G17
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto b
o:
	if e == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	Z = m.G17
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < s {
		goto p
	}
	aa = m.G17
	*(*int32)(unsafe.Add(a, uint32(aa))) = s + 1
p:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
q:
	u = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ac, b+56, int32(-2147483646), int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if d == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
r:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483647), y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto e
	}
	o = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		B = o
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto e
	}
	B = A
s:
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	D = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < F {
		goto k
	}
	ah = m.G17
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = G
	if G != 0 {
		goto k
	}
	ai = m.G17
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if E == 0 {
		goto b
	}
	j = E
	goto h
f:
	if l2 != 1 {
		goto n
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	c = h
	goto c
g:
	U = m.G1
	V = Fn934(m, l3, l1+l2<<2, b+56, b+52, l2, l, U+72288)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if V < 0 {
		goto o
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 72288
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 99017
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, g+98397, b+32)
	a = m.M
	goto a
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto g
}
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, X, b, Y, r, s, w, Z, aa, c, k, ab, ac, ad, l, x int32
	var f, y, n, z, ae, A, B, d, af, o, ag, ah, ai, C, D, aj int32
	var E, F, G, H, I, e, J, ak, g, al, am, an, ao, ap, h, K int32
	var L, aq, ar, N, O, P, i, Q, R, S, T, t, U, p, q, V int32
	var W, j int32
	var as, u int64
	_, _, _ = ad, af, ai
	v = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	Y = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == v {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 40764
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	ag = m.G26
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+98397, b)
	a = m.M
a:
	I = m.G1
	Fn849(m, I+40743, 92, I+2265)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
h:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		j = q
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto b
c:
	T = m.G1
	Fn849(m, T+40743, 93, T+2265)
	a = m.M
	t = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == t {
		j = t
		goto b
	}
	p = U
	q = t
	goto h
d:
	Q = m.G1
	Fn849(m, Q+32632, 93, Q+2265)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
o:
	ak = m.G2
	g = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	h = Fn950(m, al, ak+318, am, e, an, ao, ap)
	a = m.M
	if h == 0 {
		i = e
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	N = Fn841(m, ar, b+60, -2147483647)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if N == 0 {
		goto c
	}
	p = f
	q = N
	goto h
l:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+152))
	E = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if E != 0 {
		e = E
		goto i
	}
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		i = F
		goto d
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	i = H
	goto d
p:
	if c == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if z < 1 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ae != 28 {
		goto l
	}
	A = m.G1
	B = z + -1
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))) = B
	d = *(*int32)(unsafe.Add(a, uint32(A+882804+B<<2)+772))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	af = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
	goto i
f:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	f = l
	goto e
g:
	Z = m.G1
	aa = Fn934(m, l3, l1+l2<<2, b+56, b+52, l2, r, Z+40764)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto p
	}
	if l2 != 0 {
		f = c
		goto e
	}
	if c != 0 {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 40764
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+98397, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, l, ao, j, B, c, i, C, ap, aq, ar, D, as, at, E, F int32
	var G, n, au, H, b, o, r, g, av, aw, I, ax, s, J, t, K int32
	var L, u, v, N, O, ay, az, aA, P, Q, p, R, q, S, T, aB int32
	var U, w, aC, V, aD, aE, d, x, aF, aG, aH, aI, W, X, Y, Z int32
	var aJ, aa, y, aK, ab, aL, aM, h, aN, z, aO, aP, ac, ad, ae, e int32
	var f, af, ag, ah, ai, aj, ak, A, aQ, al, k, am int32
	_ = ar
	an = m.G0
	l = an - 16
	m.G0 = l
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ao != 0 {
		am = 0
		goto p
	}
	if l2 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = 0
	c = m.Env.PyList_New(m, B)
	a = m.M
	if c == B {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i != 0 {
		goto q
	}
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 89567
	ap = m.G50
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, C+9653, l)
	a = m.M
	ae = 0
r:
	e = ae
	f = 0
a:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if e == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if f == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	A = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aQ == A {
		k = A
		goto c
	}
	al = m.G1
	Fn1168(m)
	a = m.M
	Fn1009(m, al+34517, 151, al+2354)
	a = m.M
	k = A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1020(m, l0)
	a = m.M
	am = k
p:
	m.G0 = l + 16
	return am
q:
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	as = m.G22
	if D == as {
		goto s
	}
	at = m.G16
	if D != at {
		goto t
	}
s:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E <= 1073741823 {
		goto u
	}
	b = i
	o = 0
	r = 0
i:
	g = r
f:
	if o != 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = m.G22
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av != aw {
		goto w
	}
	if I <= g {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(ax+g<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J < 1073741824 {
		L = J
		u = s
		goto j
	}
	v = s
k:
	p = g + 1
	R = v
x:
	q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	if q == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aB = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[16])))
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if V == 0 {
		goto y
	}
	aD = m.T0[V].(func(*base.Module, int32, int32) int32)(m, w, U)
	a = m.M
	d = aD
z:
	x = 0
	if d == x {
		e = b
		f = x
		goto a
	}
	aF = m.G33
	if d == aF {
		goto l
	}
	aG = m.G34
	if d == aG {
		goto l
	}
	aH = m.G5
	if d != aH {
		goto A
	}
l:
	aI = m.G33
	X = base.B2i32(d == aI)
B:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if X == 0 {
		g = p
		goto f
	}
	aJ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[16])))
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if ab == 0 {
		goto C
	}
	aL = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, y, aa)
	a = m.M
	h = aL
D:
	if h == 0 {
		e = b
		f = x
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN <= z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z + 1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aO+z<<2))) = h
	g = p
	goto f
t:
	G = 0
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n != 0 {
		goto F
	}
	e = 0
	f = G
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(i))) = E + 1
	F = 0
	b = i
	o = F
	r = F
	goto i
F:
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	H = *(*int32)(unsafe.Add(a, uint32(au)+112))
	if H == 0 {
		e = n
		f = G
		goto a
	}
	b = n
	o = H
	r = -1
	goto i
n:
	e = b
	f = h
	goto a
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		k = c
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	k = c
	goto c
v:
	N = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if N != 0 {
		p = g
		R = N
		goto x
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto d
	}
	ay = m.G37
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = Fn1033(m, O, az)
	a = m.M
	if aA == 0 {
		ae = b
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	v = u
	goto k
w:
	if I <= g {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		v = t
		goto k
	}
	L = K
	u = t
	goto j
y:
	aE = m.Env.PyObject_GetAttr(m, w, U)
	a = m.M
	d = aE
	goto z
A:
	W = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= W {
		X = W
		goto B
	}
	e = b
	f = d
	goto a
C:
	aM = m.Env.PyObject_GetAttr(m, y, aa)
	a = m.M
	h = aM
	goto D
E:
	aP = m.Env.PyList_Append(m, c, h)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if aP == 0 {
		g = p
		goto f
	}
	goto n
	goto n
}
func Fn2250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, R, b, S, o, p, v, T, U, f, i, V, W, X, j, w int32
	var d, x, y, Y, Z, c, z, A, B, k, aa, ab, ac, C, D, ad int32
	var h, ae, af, q, ag, ah, ai, aj, E, e, ak, al, am, an, ao, r int32
	var F, G, H, ap, aq, I, s, J, ar, K, L, l, t, N, g, O int32
	var P, Q, n int32
	var as int64
	_, _ = X, ac
	u = 0
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	S = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == u {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 73172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 99017
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, k+98397, b)
	a = m.M
a:
	Q = m.G1
	Fn2141(m, Q+73139, 129, Q+2327)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
b:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		n = g
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = g
	goto e
p:
	ad = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[19])))
	ae = m.G5
	if h != ae {
		goto q
	}
	af = m.G5
	if c != af {
		goto c
	}
f:
	ap = m.G37
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	I = 0
	Fn2175(m, aq, I, I)
	a = m.M
	s = 132
i:
	J = m.G1
	Fn2141(m, J+73139, s, J+2327)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 0
	t = ar
r:
	if 1073741823 < t {
		g = l
		goto b
	}
	N = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = l
	goto b
s:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
t:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, Z, b+56, int32(-2147483647), y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto j
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if c != 0 {
		goto p
	}
	B = m.G1
	Fn2141(m, B+73139, 130, B+2327)
	a = m.M
	g = 0
	goto b
g:
	if l2 != 1 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	d = j
	goto d
h:
	T = m.G1
	U = Fn2227(m, l3, l1+l2<<2, b+56, b+52, l2, o, T+73172)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U < 0 {
		goto s
	}
	if l2 != 0 {
		d = f
		goto d
	}
	if f != 0 {
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 73172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 99017
	V = m.G26
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, i+98397, b+32)
	a = m.M
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto h
v:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K <= 1073741823 {
		goto w
	}
	g = c
	goto b
k:
	if H == 0 {
		goto v
	}
	goto f
c:
	E = 131
	e = m.Env.PyObject_RichCompare(m, c, h, int32(2))
	a = m.M
	if e == 0 {
		s = E
		goto i
	}
	ak = m.G33
	if e == ak {
		goto l
	}
	al = m.G34
	if e == al {
		goto l
	}
	am = m.G5
	if e != am {
		goto x
	}
l:
	an = m.G33
	r = base.B2i32(e == an)
y:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto m
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if r < 0 {
		s = E
		goto i
	}
	H = r
	goto k
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = m.G12
	if q == ag {
		goto c
	}
	ah = m.G11
	if q != ah {
		goto z
	}
	if c == h {
		goto f
	}
	goto c
z:
	ai = m.G15
	if q != ai {
		goto c
	}
	if c == h {
		goto f
	}
	aj = m.Env.PyUnicode_Equal(m, c, h)
	a = m.M
	H = base.B2i32(aj != 0)
	goto k
x:
	ao = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	r = ao
	goto y
w:
	L = K + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	l = c
	t = L
	goto r
}
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, X, b, Y, r, s, w, Z, aa, e, n, ab, ac, ad, o, x int32
	var f, ae, y, af, z, ag, p, ah, ai, aj, A, B, ak, d, i, al int32
	var C, am, D, an, ao, c, E, F, ap, G, aq, H, ar, as, t, I int32
	var at, au, av, aw, u, J, q, K, L, N, O, P, Q, R, g, h int32
	var S, T, j, k, U, V, W, l int32
	var ax int64
	_, _ = ad, aj
	v = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	Y = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == v {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 43124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 99017
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, p+98397, b)
	a = m.M
a:
	W = m.G1
	Fn2297(m, W+43095, 444, W+2516)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	i = 0
	if d == i {
		g = i
		h = i
		goto b
	}
	al = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[22])))
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(am)+72))
	if D == 0 {
		goto o
	}
	an = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	c = an
p:
	if c != 0 {
		goto q
	}
	g = 0
	h = d
b:
	Fn2275(m, h)
	a = m.M
	Fn2275(m, g)
	a = m.M
	S = m.G1
	Fn2297(m, S+43095, 445, S+2516)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		l = i
		goto c
	}
	j = T
	k = i
h:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		l = k
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = k
	goto c
r:
	ak = m.Env.PyObject_GetAttr(m, f, y)
	a = m.M
	d = ak
	goto g
s:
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
d:
	ae = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if z == 0 {
		goto r
	}
	ag = m.T0[z].(func(*base.Module, int32, int32) int32)(m, f, y)
	a = m.M
	d = ag
	goto g
e:
	if l2 != 1 {
		goto n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	f = o
	goto d
f:
	Z = m.G1
	aa = Fn2386(m, l3, l1+l2<<2, b+64, b+76, l2, r, Z+43124)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < 0 {
		goto s
	}
	if l2 != 0 {
		f = e
		goto d
	}
	if e != 0 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 43124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 99017
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, n+98397, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < w {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = w + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto f
o:
	ao = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	c = ao
	goto p
q:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[23])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+64))
	if H == 0 {
		goto v
	}
	ar = m.G1
	as = m.Env.Py_EnterRecursiveCall(m, ar+12836)
	a = m.M
	if as == 0 {
		goto w
	}
	g = c
	h = 0
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		j = f
		k = P
		goto h
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	j = f
	k = R
	goto h
v:
	u = 0
	J = m.Env.PyObject_Call(m, c, G, u)
	a = m.M
	if J == u {
		g = c
		h = u
		goto b
	}
	q = J
	goto j
w:
	t = 0
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, c, G, t)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if I != 0 {
		q = I
		goto j
	}
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at != 0 {
		g = c
		h = t
		goto b
	}
	au = m.G1
	av = m.G28
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	m.Env.PyErr_SetString(m, aw, au+47128)
	a = m.M
	g = c
	h = t
	goto b
}
func Fn2596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G12
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G12
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G11
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G11
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G11
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98797, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G43
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G12
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn3260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G12
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G12
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G11
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G11
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G11
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98797, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G43
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G12
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn3467(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[24])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G39
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 51096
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
	ak = Fn3484(m, e)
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
	al = m.G48
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn3471(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10497
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 51124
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
	ao = m.G48
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G37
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
	at = m.G30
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
	au = m.G30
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
	av = m.G30
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10529
	goto t
}
func Fn3477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G39
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 51096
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
	aE = m.G48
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
	aS = Fn3484(m, c)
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
	av = Fn3471(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	G = 51124
	goto s
f:
	Fn3486(m, l1, l2, l3, 0)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[25])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[24])))
	if D != aU {
		goto C
	}
B:
	ad = Fn3477(m, c, l1, l2, l3)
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
	aK = m.G30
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
	aQ = m.G30
	if f == aQ {
		i = n
		goto d
	}
	goto c
Q:
	Fn3472(m, l0)
	a = m.M
	goto f
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[26])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn3477(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[27])))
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
	p = Fn3480(m, j, b|4, ai+base.B2i32(l3 != 0)|-2147483648)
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
	a4 = Fn3485(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn3471(m, l0, k, b+28, ap)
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
	Fn3475(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn3475(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn3484(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[25])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[28])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn3480(m, d, b+8|4, -2147483648)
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
				e = Fn3467(m, D, b+8)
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
			A = Fn3467(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn3467(m, l0, b+4)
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
func Fn4537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aq = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 48096
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 99017
	an = m.G26
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, r+98397, b)
	a = m.M
a:
	V = m.G1
	Fn4446(m, V+48068, 29, V+2028)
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
	ad = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[30])))
	u = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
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
	H = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[32])))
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
	Fn4446(m, P+48068, g, P+2028)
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
	Z = Fn4532(m, l3, l1+l2<<2, b+64, b+76, l2, s, Y+48096)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 48096
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+98397, b+32)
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
	af = m.G8
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_GivenExceptionMatches(m, D, ag)
	a = m.M
	if ah != 0 {
		goto z
	}
	g = 30
	goto b
k:
	E = Fn4449(m, u)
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
func Fn4901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G12
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G12
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G11
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G11
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G11
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98797, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G43
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G12
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn4959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4618(m, l0)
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
	aA = m.G22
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
	e = Fn4912(m, aF, 1, 0)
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
	ap = m.G26
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+35711)
	a = m.M
	goto a
w:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = B + 89567
		ar = m.G50
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		at = m.Env.PyErr_Format(m, as, B+9653, g)
		a = m.M
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = m.G22
	if C == au {
		goto x
	}
	av = m.G16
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
	aC = m.G37
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn4642(m, N, aD)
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
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = X + 19428
		aH = m.G9
		aI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aJ = m.Env.PyErr_Format(m, aI, X+59457, g+16)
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
	Fn4896(m, aj)
	a = m.M
	ak = m.G1
	Fn4607(m, ak+34517, 1029, ak+1913)
	a = m.M
	r = aj
	goto c
}
func Fn4960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G12
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G12
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G11
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G11
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G11
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G33
	if c == aa {
		goto e
	}
	ab = m.G34
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G33
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G15
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G15
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G12
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G33
	if d == al {
		goto f
	}
	am = m.G34
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G33
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G17
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G17
	if S != av {
		goto F
	}
	aw = Fn4961(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G25
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G25
	if T != aA {
		goto G
	}
	aB = Fn4963(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G25
	if S != ax {
		goto c
	}
	ay = Fn4962(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G17
	if T != aC {
		goto c
	}
	aD = Fn4964(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G33
	if e == aE {
		goto g
	}
	aF = m.G34
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G33
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn4966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4618(m, l0)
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
	aA = m.G22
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
	e = Fn4912(m, aF, 1, 0)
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
	ap = m.G26
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.Env.PyErr_SetString(m, aq, ao+35711)
	a = m.M
	goto a
w:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = B + 89567
		ar = m.G50
		as = *(*int32)(unsafe.Add(a, uint32(ar)))
		at = m.Env.PyErr_Format(m, as, B+9653, g)
		a = m.M
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = m.G22
	if C == au {
		goto x
	}
	av = m.G16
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
	aC = m.G37
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = Fn4642(m, N, aD)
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
		*(*int32)(unsafe.Add(a, uint32(g)+16)) = X + 19428
		aH = m.G9
		aI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aJ = m.Env.PyErr_Format(m, aI, X+59457, g+16)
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
	Fn4896(m, aj)
	a = m.M
	ak = m.G1
	Fn4607(m, ak+34517, 1089, ak+1913)
	a = m.M
	r = aj
	goto c
}
func Fn5012(m *base.Module) int32 {
	a := m.M
	var D, b, p, d, g, E, F, G, H, I, q, f, J, K, L, N int32
	var O, P, r, h, Q, R, S, T, U, s, i, V, W, X, Y, Z int32
	var t, j, aa, ab, ac, ad, ae, u, k, af, ag, ah, ai, aj, v, e int32
	var ak, al, am, an, ao, ap, aq, ar, w, c, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, x, y, z, n, A, o, B, C, l int32
	var aR, aS int64
	D = m.G0
	b = D - 144
	m.G0 = b
	p = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		l = p
		goto b
	}
	g = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	q = Fn5026(m, b+28, b+32, G, H, I, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	r = Fn5026(m, b+24, b+32, N, O, P, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	s = Fn5026(m, b+20, b+32, S, T, U, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	t = Fn5026(m, b+16, b+32, X, Y, Z, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52]))) = t
	if t == 0 {
		goto a
	}
	j = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	u = Fn5026(m, b+12, b+32, ac, ad, ae, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	v = Fn5026(m, b+8, b+32, ah, ai, aj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58]))) = v
	if v == 0 {
		goto a
	}
	e = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	w = Fn5026(m, b+4, b+32, ap, aq, ar, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66]))) = w
	if w == 0 {
		goto a
	}
	c = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	aR = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aR
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	aS = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = base.I64_rotl(aS, int64(32))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	x = Fn5026(m, b, b+32, aP, aO, aN, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = x
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		l = 0
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	n = 0
	if z == n {
		C = n
		goto c
	}
	l = n
b:
	m.G0 = b + 144
	return l
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = C
	goto b
a:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		l = p
		goto b
	}
	o = -1
	B = A + o
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		l = o
		goto b
	}
	C = o
	goto c
}
func Fn5795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aa, c, ab, t, d, ac, u, ad, ae, af, v, b, o, w, p, x int32
	var ag, y, ah, q, z, ai, aj, A, ak, r, B, al, am, C, h, s int32
	var g, D, E, an, ao, F, ap, aq, ar, as, i, G, H, at, j, I int32
	var au, av, aw, J, ax, ay, K, az, aA, aB, e, aC, L, N, O, P int32
	var aD, Q, aE, R, aF, S, aG, aH, T, U, V, W, X, k, l, n int32
	var aI, Y, f, Z int32
	_, _, _ = af, as, aw
	aa = m.G0
	c = aa - 48
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ab != 0 {
		Z = 0
		goto j
	}
	t = 0
	if l2 != 0 {
		goto k
	}
	o = 511
e:
	w = 0
	k = w
	l = o
	n = w
b:
	Fn5645(m, k)
	a = m.M
	Fn5645(m, n)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aI == 0 {
		f = t
		goto a
	}
	Y = m.G1
	Fn5773(m)
	a = m.M
	Fn5664(m, Y+34517, l, Y+1996)
	a = m.M
	f = t
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5675(m, l0)
	a = m.M
	Z = f
j:
	m.G0 = c + 48
	return Z
l:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		y = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = ag
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	ah = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[93])))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		A = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[93])))
	A = aj
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	ak = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[94])))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		C = r
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[94])))
	C = am
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	if h == 1073741823 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	s = 16
p:
	g = *(*int32)(unsafe.Add(a, uint32(b+s)))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
q:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = m.G15
	if E == an {
		goto f
	}
	ao = m.G5
	if g == ao {
		goto f
	}
	F = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F + 26609
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap
	aq = m.G26
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, F+26051, c+32)
	a = m.M
	k = g
	l = v
	n = b
	goto b
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == 0 {
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = u + 89567
		ad = m.G50
		ae = *(*int32)(unsafe.Add(a, uint32(ad)))
		af = m.Env.PyErr_Format(m, ae, u+9653, c)
		a = m.M
		o = 512
		goto e
	}
	v = 512
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b != 0 {
		goto l
	}
	o = v
	goto e
r:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto g
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	V = m.G34
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		goto a
	}
	X = m.G34
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
	goto a
h:
	aD = m.G33
	Q = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Q {
		goto s
	}
	aE = m.G33
	*(*int32)(unsafe.Add(a, uint32(aE))) = Q + 1
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = m.G33
	if 1073741823 < R {
		f = aF
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	aG = m.G33
	if S != 0 {
		f = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aH = m.G33
	f = aH
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	if i == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if j != 0 {
		goto t
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I + 44187
	au = m.G9
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, I+59457, c+16)
	a = m.M
u:
	k = 0
	l = 511
	n = b
	goto b
v:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = m.Env.PySequence_Contains(m, e, aC)
	a = m.M
	if 0 <= L {
		goto w
	}
	k = e
	l = 511
	n = b
	goto b
t:
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ax = m.G23
	ay = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	if J == ax {
		goto x
	}
	az = m.G18
	if J != az {
		goto y
	}
x:
	aA = Fn5776(m, j, K)
	a = m.M
	e = aA
z:
	if e != 0 {
		goto v
	}
	goto u
y:
	aB = m.Env.PyObject_GetItem(m, j, K)
	a = m.M
	e = aB
	goto z
w:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if L == 1 {
		goto h
	}
	P = s + 4
	if P == 28 {
		goto r
	}
	s = P
	goto p
	goto h
}
func Fn5982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G12
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G12
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G11
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G11
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G11
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G33
	if c == V {
		goto d
	}
	W = m.G34
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G33
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G15
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G12
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G33
	if d == ag {
		goto e
	}
	ah = m.G34
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G33
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G17
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G15
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G25
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G17
	if N == aq {
		ar = Fn5990(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G25
	if N != as {
		goto c
	}
	at = Fn5991(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G25
	if O == av {
		aw = Fn5992(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G17
	if O != ax {
		goto c
	}
	ay = Fn5993(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G33
	if e == az {
		goto f
	}
	aA = m.G34
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G33
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn6962(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G39
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 51096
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
	ak = Fn6978(m, e)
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
	al = m.G48
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn6966(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[96])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10497
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 51124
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
	ao = m.G48
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G37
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
	at = m.G30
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
	au = m.G30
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
	av = m.G30
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10529
	goto t
}
func Fn6972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G39
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto r
	}
	G = 51096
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
	aE = m.G48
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
	aS = Fn6978(m, c)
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
	av = Fn6966(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if av != 1 {
		goto A
	}
	e = aw
	goto a
r:
	G = 51124
	goto s
f:
	Fn6980(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[97])))
	if D == aT {
		goto B
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[96])))
	if D != aU {
		goto C
	}
B:
	ad = Fn6972(m, c, l1, l2, l3)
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
	aK = m.G30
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
	aQ = m.G30
	if f == aQ {
		i = n
		goto d
	}
	goto c
Q:
	Fn6967(m, l0)
	a = m.M
	goto f
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[98])))
	if D == aW {
		aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn6972(m, aX, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[99])))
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
	p = Fn6944(m, j, b|4, ai+base.B2i32(l3 != 0)|-2147483648)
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
	a4 = Fn6979(m, a3, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = 0
	aq = Fn6966(m, l0, k, b+28, ap)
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
	Fn6970(m, aq, au, 0)
	a = m.M
	e = at
	goto a
A:
	Fn6970(m, av, aw, 0)
	a = m.M
	e = l
	goto a
}
func Fn6978(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[96])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[98])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[100])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn6944(m, d, b+8|4, -2147483648)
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
				e = Fn6962(m, D, b+8)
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
			A = Fn6962(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn6962(m, l0, b+4)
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
func Fn7114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G12
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G12
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G11
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G11
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G11
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G33
	if c == aa {
		goto e
	}
	ab = m.G34
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G33
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G15
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G15
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G12
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G33
	if d == al {
		goto f
	}
	am = m.G34
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G33
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G17
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G17
	if S != av {
		goto F
	}
	aw = Fn7117(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G25
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G25
	if T != aA {
		goto G
	}
	aB = Fn7119(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G25
	if S != ax {
		goto c
	}
	ay = Fn7118(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G17
	if T != aC {
		goto c
	}
	aD = Fn7120(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G33
	if e == aE {
		goto g
	}
	aF = m.G34
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G33
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn7286(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G39
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 51096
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
	ak = Fn7302(m, e)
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
	al = m.G48
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn7290(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 10497
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 51124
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
	ao = m.G48
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G37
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
	at = m.G30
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
	au = m.G30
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
	av = m.G30
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10529
	goto t
}
func Fn7296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = m.G39
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aC == aB {
		goto r
	}
	G = 51096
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
	aF = m.G48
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
	aT = Fn7302(m, c)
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
	aw = Fn7290(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw != 1 {
		goto A
	}
	e = ax
	goto a
r:
	G = 51124
	goto s
f:
	Fn7304(m, l1, l2, l3)
	a = m.M
	goto z
y:
	ac = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[102])))
	if D == aU {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101])))
	if D != aV {
		goto C
	}
B:
	ad = Fn7296(m, c, l1, l2, l3)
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
	aL = m.G30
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
	aR = m.G30
	if f == aR {
		i = n
		goto d
	}
	goto c
Q:
	Fn7291(m, l0)
	a = m.M
	goto f
C:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[103])))
	if D == aX {
		aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ae = Fn7296(m, aY, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
		g = ae
		goto e
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[104])))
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
	p = Fn7264(m, j, b|4, ai+base.B2i32(l3 != aj)|-2147483648, aj)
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
	a5 = Fn7303(m, a4, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = 0
	ar = Fn7290(m, l0, k, b+28, aq)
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
	Fn7294(m, ar, av, 0)
	a = m.M
	e = au
	goto a
A:
	Fn7294(m, aw, ax, 0)
	a = m.M
	e = l
	goto a
}
func Fn7302(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[102])))
	if h != x {
		z = m.G1
		A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
		if h != A {
			C = m.G1
			D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
			if h != D {
				F = m.G1
				G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[105])))
				H = m.Env.PyObject_GetOptionalAttr(m, l0, G, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = 0
					o = Fn7264(m, d, b+8|4, -2147483648, n)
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
				e = Fn7286(m, E, b+8)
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
			B = Fn7286(m, l0, b+4)
			a = m.M
			c = B
		}
	} else {
		y = Fn7286(m, l0, b+4)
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
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	as = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[106])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 72963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 99017
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+98397, b)
	a = m.M
a:
	R = m.G1
	Fn7935(m, R+72867, 284, R+1860)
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
	Fn7935(m, O+72867, h, O+1860)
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
	x = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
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
	V = Fn8095(m, l3, l1+l2<<2, b+56, s, b+52, l2, q, U+72963, s)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 72963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 99017
	W = m.G26
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, i+98397, b+32)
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
	g = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[108])))
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	ai = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[109])))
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
	G = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[107])))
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
	K = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[107])))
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
func Fn8179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 48117
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 99017
	ao = m.G26
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, r+98397, b)
	a = m.M
a:
	W = m.G1
	Fn7935(m, W+48107, 500, W+1860)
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
	ae = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[111])))
	v = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[112])))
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
	I = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[113])))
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
	Fn7935(m, Q+48107, g, Q+1860)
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
	aa = Fn8095(m, l3, l1+l2<<2, b+64, u, b+76, l2, s, Z+48117, u)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 48117
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	ab = m.G26
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, l+98397, b+32)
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
	ag = m.G8
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_GivenExceptionMatches(m, E, ah)
	a = m.M
	if ai != 0 {
		goto z
	}
	g = 501
	goto b
k:
	F = Fn7933(m, v)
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
func Fn8182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G12
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G12
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G11
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G11
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G11
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15659
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98797, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G43
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15659
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G12
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn8208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G12
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G12
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G11
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G11
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G11
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G33
	if c == aa {
		goto e
	}
	ab = m.G34
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G33
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G15
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G15
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G12
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G33
	if d == al {
		goto f
	}
	am = m.G34
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G33
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G17
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G17
	if S != av {
		goto F
	}
	aw = Fn8211(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G25
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G25
	if T != aA {
		goto G
	}
	aB = Fn8213(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G25
	if S != ax {
		goto c
	}
	ay = Fn8212(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G17
	if T != aC {
		goto c
	}
	aD = Fn8214(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G33
	if e == aE {
		goto g
	}
	aF = m.G34
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G33
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn8221(m *base.Module, l0 int32) int32 {
	a := m.M
	var ak, k, al, am, x, y, z, A, an, u, ao, l, B, C, ap, aq int32
	var ar, D, f, E, F, G, H, I, J, as, K, at, L, au, av, b int32
	var N, r, O, s, P, aw, Q, R, n, ax, ay, S, T, U, V, g int32
	var W, az, o, aA, aB, aC, aD, aE, c, X, Y, Z, aa, aF, aG, v int32
	var aH, aI, aJ, p, t, ab, ac, ad, aK, aL, w, d, ae, af, q, ag int32
	var ah, h, i, j, ai, e int32
	var aj int64
	_, _ = ax, aL
	ak = m.G0
	k = ak - 16
	m.G0 = k
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if -1 < am {
		goto k
	}
	x = m.G33
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		e = x
		goto a
	}
	z = m.G33
	*(*int32)(unsafe.Add(a, uint32(z))) = y + 1
	e = z
a:
	m.G0 = k + 16
	return e
k:
	A = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[111])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[114])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, an, u, ao)
	a = m.M
	if l == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		f = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	f = l
d:
	E = m.Env.PyObject_IsInstance(m, l0, f)
	a = m.M
	if E != -1 {
		goto m
	}
	h = f
	i = 940
	j = 0
b:
	Fn7894(m, h)
	a = m.M
	Fn7894(m, j)
	a = m.M
	ai = m.G1
	Fn7935(m, ai+58875, i, ai+1860)
	a = m.M
	e = 0
	goto a
e:
	ah = 0
	h = ah
	i = 940
	j = ah
	goto b
l:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto n
	}
	ap = m.G8
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, C, aq)
	a = m.M
	if ar == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
n:
	D = Fn7933(m, u)
	a = m.M
	if D == 0 {
		goto e
	}
	f = D
	goto d
m:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if E != 0 {
		goto o
	}
	H = m.G34
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		e = H
		goto a
	}
	J = m.G34
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	e = J
	goto a
o:
	as = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[115])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if L == 0 {
		goto p
	}
	au = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, K)
	a = m.M
	b = au
q:
	N = 941
	r = 0
	if b != 0 {
		goto r
	}
	h = 0
	i = N
	j = r
	goto b
p:
	av = m.Env.PyObject_GetAttr(m, l0, K)
	a = m.M
	b = av
	goto q
r:
	O = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[116])))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[117])))
	if P < 1 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aw != 16 {
		goto g
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[117]))) = R
	n = *(*int32)(unsafe.Add(a, uint32(Q+944148+R<<2)+2904))
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(n))) = aj
	ax = m.Env.PyObject_Init(m, n, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	g = n
s:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 1
t:
	az = m.G2
	o = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	c = Fn8168(m, aA, az+4296, aB, g, aC, aD, aE)
	a = m.M
	if c == 0 {
		p = g
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aG)
	v = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	if aF == v {
		goto u
	}
	aH = m.G1
	aI = m.G39
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.Env.PyErr_SetString(m, aJ, aH+51096)
	a = m.M
	ag = v
v:
	h = ag
	i = N
	j = c
	goto b
u:
	aK = m.G5
	aL = Fn7953(m, c, aK, k+12)
	a = m.M
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(w)
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if d == w {
		ag = w
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	goto a
c:
	t = 941
	ab = m.G1
	Fn7935(m, ab+33578, t, ab+1860)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		h = b
		i = t
		j = r
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		h = b
		i = t
		j = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = b
	i = t
	j = r
	goto b
g:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+152))
	S = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if S != 0 {
		g = S
		goto s
	}
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		p = T
		goto c
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	p = V
	goto c
}
func Fn8442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G12
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G12
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G11
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G11
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G11
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G33
	if c == aa {
		goto e
	}
	ab = m.G34
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G33
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G15
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G15
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G12
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G33
	if d == al {
		goto f
	}
	am = m.G34
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G33
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G17
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G17
	if S != av {
		goto F
	}
	aw = Fn8447(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G25
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G25
	if T != aA {
		goto G
	}
	aB = Fn8449(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G25
	if S != ax {
		goto c
	}
	ay = Fn8448(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G17
	if T != aC {
		goto c
	}
	aD = Fn8450(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G33
	if e == aE {
		goto g
	}
	aF = m.G34
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G33
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn8611(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+85923)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+78289)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+85879)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G36
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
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
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G23
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn9212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G12
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G12
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G11
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G11
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G11
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G33
	if c == V {
		goto d
	}
	W = m.G34
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G33
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G15
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G12
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G33
	if d == ag {
		goto e
	}
	ah = m.G34
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G33
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G17
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G15
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G25
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G17
	if N == aq {
		ar = Fn9213(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G25
	if N != as {
		goto c
	}
	at = Fn9214(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G25
	if O == av {
		aw = Fn9215(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G17
	if O != ax {
		goto c
	}
	ay = Fn9216(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G33
	if e == az {
		goto f
	}
	aA = m.G34
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G33
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn9370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G12
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G12
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G11
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G11
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G11
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98797, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G43
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G12
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn9520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, w, V, i, x, p, y, q, z, W, X, r, A, s, B int32
	var j, Y, Z, aa, ab, ac, C, t, u, D, ad, E, F, v, e, f int32
	var ae, af, ag, ah, G, c, d, H, I, J, k, K, L, N, O, g int32
	var l, ai, aj, ak, n, P, Q, o, R, S, T, h int32
	var al int64
	_, _ = aa, ak
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	al = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	if l3 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto h
	}
	x = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 64897
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 26280
	Y = m.G26
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+98397, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	T = m.G1
	Fn9379(m, T+64834, 495, T+2242)
	a = m.M
	h = 0
d:
	m.G0 = b + 80
	return h
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 64897
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 26280
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+98397, b+32)
	a = m.M
	goto b
n:
	g = e + 2
	goto a
o:
	g = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto p
	}
	H = m.G1
	Fn9379(m, H+64834, 502, H+2242)
	a = m.M
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if c == 0 {
		h = d
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		h = d
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		h = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = d
	goto d
j:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto r
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
s:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if ad == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto s
	}
	v = E
r:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = v
	f = b + 72 + v<<2
t:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae == 0 {
		g = e
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if af != 0 {
		goto u
	}
	g = e + 1
	goto a
k:
	ab = m.G1
	ac = Fn9470(m, l3, x, b+56, b+72, l2, i, ab+64897)
	a = m.M
	if ac < 0 {
		goto b
	}
	goto j
h:
	if l2 != 2 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = m.G1
	X = Fn9470(m, l3, x, b+56, b+72, l2, i, W+64897)
	a = m.M
	if X < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
u:
	ag = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ag == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ah == 0 {
		goto o
	}
	G = e + 4
	if G != 2 {
		e = G
		f = f + 16
		goto t
	}
	goto e
p:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	goto q
}
func Fn9769(m *base.Module) int32 {
	a := m.M
	var B, b, l, C, n, D, o, E, F, G, H, I, J, e, K, p int32
	var L, q, N, O, P, Q, R, S, f, T, r, U, s, V, W, X int32
	var Y, Z, aa, g, ab, t, ac, u, ad, ae, af, ag, ah, ai, h, aj int32
	var v, ak, w, al, am, an, ao, ap, aq, i, ar, x, as, y, at, au int32
	var av, aw, ax, ay, j, az, z, aA, A, aB, aC, aD, aE, aF, aG, c int32
	var k, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, I, L, R, U, Z, ac, ah, ak, ap, as, ax, aA, aF
	B = m.G0
	b = B - 112
	m.G0 = b
	l = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	D = m.Env.PyObject_GetOptionalAttr(m, C, n, b+108)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))) = o
		K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
		p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
		L = m.Env.PyObject_GetOptionalAttr(m, K, p, b+108)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+108))
		if q != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = q
			T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
			r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
			U = m.Env.PyObject_GetOptionalAttr(m, T, r, b+108)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+108))
			if s != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132]))) = s
				ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
				t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
				ac = m.Env.PyObject_GetOptionalAttr(m, ab, t, b+108)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+108))
				if u != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134]))) = u
					aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
					v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
					ak = m.Env.PyObject_GetOptionalAttr(m, aj, v, b+108)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+108))
					if w != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136]))) = w
						ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
						x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
						as = m.Env.PyObject_GetOptionalAttr(m, ar, x, b+108)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+108))
						if y != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138]))) = y
							az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
							z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
							aA = m.Env.PyObject_GetOptionalAttr(m, az, z, b+108)
							a = m.M
							A = *(*int32)(unsafe.Add(a, uint32(b)+108))
							if A != 0 {
								c = m.G1
								k = m.G23
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = A
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = c + 980440
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = c + 980172
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = c + 979908
								d = 0
							} else {
								aB = m.Env.PyErr_Occurred(m)
								a = m.M
								if aB != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
									aC = m.G1
									aD = m.G9
									aE = *(*int32)(unsafe.Add(a, uint32(aD)))
									aF = m.Env.PyErr_Format(m, aE, aC+68755, b+96)
									a = m.M
								}
								aG = m.G1
								*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[143]))) = 0
								d = -1
							}
						} else {
							at = m.Env.PyErr_Occurred(m)
							a = m.M
							if at != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								au = m.G1
								av = m.G9
								aw = *(*int32)(unsafe.Add(a, uint32(av)))
								ax = m.Env.PyErr_Format(m, aw, au+68755, b+80)
								a = m.M
							}
							ay = m.G1
							*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[138]))) = 0
							d = -1
						}
					} else {
						al = m.Env.PyErr_Occurred(m)
						a = m.M
						if al != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							am = m.G1
							an = m.G9
							ao = *(*int32)(unsafe.Add(a, uint32(an)))
							ap = m.Env.PyErr_Format(m, ao, am+68755, b+64)
							a = m.M
						}
						aq = m.G1
						*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[136]))) = 0
						d = -1
					}
				} else {
					ad = m.Env.PyErr_Occurred(m)
					a = m.M
					if ad != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						ae = m.G1
						af = m.G9
						ag = *(*int32)(unsafe.Add(a, uint32(af)))
						ah = m.Env.PyErr_Format(m, ag, ae+68755, b+48)
						a = m.M
					}
					ai = m.G1
					*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[134]))) = 0
					d = -1
				}
			} else {
				V = m.Env.PyErr_Occurred(m)
				a = m.M
				if V != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					W = m.G1
					X = m.G9
					Y = *(*int32)(unsafe.Add(a, uint32(X)))
					Z = m.Env.PyErr_Format(m, Y, W+68755, b+32)
					a = m.M
				}
				aa = m.G1
				*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[132]))) = 0
				d = -1
			}
		} else {
			N = m.Env.PyErr_Occurred(m)
			a = m.M
			if N != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
				O = m.G1
				P = m.G9
				Q = *(*int32)(unsafe.Add(a, uint32(P)))
				R = m.Env.PyErr_Format(m, Q, O+68755, b+16)
				a = m.M
			}
			S = m.G1
			*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[130]))) = 0
			d = -1
		}
	} else {
		E = m.Env.PyErr_Occurred(m)
		a = m.M
		if E != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			F = m.G1
			G = m.G9
			H = *(*int32)(unsafe.Add(a, uint32(G)))
			I = m.Env.PyErr_Format(m, H, F+68755, b)
			a = m.M
		}
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[128]))) = 0
		d = -1
	}
	m.G0 = b + 112
	return d
}
func Fn10072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, f, v, aj, q, ak, g, w, x, al, am, an, y, c, ao, z int32
	var ap, A, aq, ar, b, n, B, C, o, D, as, E, F, d, at, au int32
	var G, H, I, J, K, L, e, N, av, h, aw, ax, ay, az, aA, i int32
	var O, P, Q, R, aB, S, T, p, r, aC, j, U, V, W, X, Y int32
	var aD, aE, Z, aa, ab, s, ac, ad, t, ae, af, k, ag, ah, l int32
	var u int64
	_ = at
	ai = m.G0
	f = ai - 16
	m.G0 = f
	v = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[147])))
	q = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[148])))
	ak = *(*int32)(unsafe.Add(a, uint32(q)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aj, q, ak)
	a = m.M
	if g == 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	c = g
d:
	ao = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[149])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if A == 0 {
		goto p
	}
	aq = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	b = aq
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto r
	}
	if 1073741823 < n {
		goto e
	}
	B = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	C = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	if D < 1 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if as != 28 {
		goto f
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[151]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+977540+F<<2)+3796))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	at = m.Env.PyObject_Init(m, d, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
s:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
t:
	av = m.G2
	h = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	az = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	i = Fn10008(m, aw, av+5331, ax, e, ay, az, aA)
	a = m.M
	if i == 0 {
		j = e
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	S = f + 8
	T = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[132])))
	r = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[157])))
	if r != aC {
		goto u
	}
	Z = 24
v:
	aa = *(*int32)(unsafe.Add(a, uint32(p+Z)))
	if aa == 0 {
		goto i
	}
	ab = 0
	s = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, S, -2147483646, ab)
	a = m.M
	if s == ab {
		ae = s
		goto j
	}
	k = s
k:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		l = k
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = k
b:
	m.G0 = f + 16
	return l
j:
	af = m.G1
	Fn9809(m, af+16965, 519, af+3661)
	a = m.M
	k = ae
	goto k
i:
	t = m.Env.PyObject_VectorcallDict(m, p, S, int32(-2147483646), int32(0))
	a = m.M
	if t != 0 {
		k = t
		goto k
	}
	ae = t
	goto j
a:
	ad = m.G1
	Fn9809(m, ad+16965, 517, ad+3661)
	a = m.M
	l = 0
	goto b
l:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto a
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+85)))
	if aD&8 == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)+28))
	Z = aE
	goto v
c:
	U = m.G1
	Fn9809(m, U+31562, 517, U+3661)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y == 0 {
		ac = b
		goto l
	}
	goto a
n:
	L = m.G1
	Fn9809(m, L+16965, 517, L+3661)
	a = m.M
	l = 0
	goto b
o:
	x = m.Env.PyErr_Occurred(m)
	a = m.M
	if x == 0 {
		goto w
	}
	al = m.G8
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, x, am)
	a = m.M
	if an == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	y = Fn9816(m, q)
	a = m.M
	if y == 0 {
		goto n
	}
	c = y
	goto d
p:
	ar = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	b = ar
	goto q
r:
	if 1073741823 < n {
		goto a
	}
	K = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto a
	}
	ac = c
	goto l
f:
	au = *(*int32)(unsafe.Add(a, uint32(o)+152))
	G = m.T0[au].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if G != 0 {
		e = G
		goto s
	}
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		j = H
		goto c
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	j = J
	goto c
}
func Fn10098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G12
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G12
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G11
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G11
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G11
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98797, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G43
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G12
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn10236(m *base.Module, l0 int32) int32 {
	a := m.M
	var ah, g, ai, p, v, aj, ak, e, al, am, an, ao, w, x, y, ap int32
	var aq, f, z, l, A, B, C, ar, q, as, i, D, E, at, au, av int32
	var F, G, H, d, aw, I, ax, J, ay, az, b, n, K, j, aA, aB int32
	var r, s, L, N, O, P, Q, h, R, k, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, t, u, c, ae, o, af, ag int32
	ah = m.G0
	g = ah - 16
	m.G0 = g
	ai = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[158])))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		e = p
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[158])))
	e = ak
n:
	al = m.G33
	if l0 == al {
		goto g
	}
	am = m.G34
	if l0 == am {
		goto g
	}
	an = m.G5
	if l0 != an {
		goto o
	}
g:
	ao = m.G33
	x = base.B2i32(l0 == ao)
p:
	if x == 0 {
		goto q
	}
	y = 109
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[159])))
	f = m.Env.PyUnicode_Concat(m, aq, e)
	a = m.M
	if f == 0 {
		c = y
		goto a
	}
	z = m.Env.PySequence_Contains(m, l0, f)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if z < 0 {
		goto r
	}
	if 1073741823 < l {
		goto h
	}
	A = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if z != 0 {
		goto s
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < B {
		o = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = B + 1
	o = l0
b:
	if e == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	m.G0 = g + 16
	return o
a:
	ae = m.G1
	Fn10176(m, ae+9925, c, ae+1462)
	a = m.M
	o = 0
	goto b
o:
	w = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if 0 <= w {
		x = w
		goto p
	}
	c = 109
	goto a
d:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	c = u
	goto a
e:
	aw = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[160])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if J == 0 {
		goto t
	}
	ay = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	b = ay
u:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto v
	}
	if 1073741823 < n {
		goto i
	}
	K = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	j = m.Env.PyNumber_Add(m, e, l0)
	a = m.M
	if j == 0 {
		goto w
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G32
	if aA == aB {
		goto x
	}
	Q = g + 12
	h = 0
	R = -2147483647
	k = b
y:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	S = Fn10173(m, k, Q, R)
	a = m.M
	if h == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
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
	if S != 0 {
		o = S
		goto b
	}
	c = 111
	goto a
r:
	if 1073741823 < l {
		c = y
		goto a
	}
	G = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 109
	if G == 0 {
		t = f
		u = H
		goto d
	}
	c = H
	goto a
s:
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[161])))
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[162])))
	as = *(*int32)(unsafe.Add(a, uint32(q)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ar, q, as)
	a = m.M
	if i == 0 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	d = i
	goto e
z:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto l
	}
	at = m.G8
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, E, au)
	a = m.M
	if av != 0 {
		goto A
	}
	c = 111
	goto a
l:
	F = Fn10178(m, q)
	a = m.M
	if F != 0 {
		d = F
		goto e
	}
	c = 111
	goto a
A:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
t:
	az = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	b = az
	goto u
w:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab <= 1073741823 {
		goto B
	}
	c = 111
	goto a
v:
	if n <= 1073741823 {
		goto C
	}
	c = 111
	goto a
x:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 1
D:
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
E:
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
	Q = g + 8
	h = s
	R = 2
	k = r
	goto y
C:
	Z = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	aa = 111
	if Z == 0 {
		t = d
		u = aa
		goto d
	}
	c = aa
	goto a
B:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = 111
	if ac != 0 {
		c = ad
		goto a
	}
	t = b
	u = ad
	goto d
}
func Fn10320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ad, b, ae, v, w, z, af, ag, e, o, ah, ai, aj, p, A int32
	var i, B, q, C, ak, D, E, j, al, r, am, an, ao, F, G, ap int32
	var H, I, J, K, L, N, c, O, s, k, P, aq, ar, as, at, d int32
	var au, Q, x, av, R, aw, ax, S, t, T, U, V, W, X, f, g int32
	var Y, h, l, Z, aa, u, ab, ac, n int32
	var ay int64
	_, _, _ = aj, al, ao
	y = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ae = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == y {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 53076
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 99017
	am = m.G26
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, r+98397, b)
	a = m.M
a:
	N = m.G1
	Fn10268(m, N+53023, 24, N+1693)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		n = h
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		n = h
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = h
	goto c
b:
	Y = m.G1
	Fn10268(m, Y+53023, g, Y+1693)
	a = m.M
	h = 0
	l = f
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
n:
	s = 25
	k = m.G1
	P = 0
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[167])))
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	d = Fn10264(m, k+847616, P, aq, c, ar, as, at)
	a = m.M
	if d == P {
		f = c
		g = s
		goto b
	}
	au = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[170])))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(x)+4))
	R = *(*int32)(unsafe.Add(a, uint32(av)+76))
	if R == 0 {
		goto o
	}
	aw = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, x, Q, d)
	a = m.M
	S = aw
p:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if S < 0 {
		goto q
	}
	if 1073741823 < t {
		goto j
	}
	T = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		h = U
		l = c
		goto d
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	h = W
	l = c
	goto d
k:
	ap = *(*int32)(unsafe.Add(a, uint32(q)+152))
	H = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if H != 0 {
		c = H
		goto i
	}
	I = 24
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		f = J
		g = I
		goto b
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	f = L
	g = I
	goto b
r:
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
e:
	B = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[164])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[165])))
	if C < 1 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ak != 12 {
		goto k
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[165]))) = E
	j = *(*int32)(unsafe.Add(a, uint32(D+982500+E<<2)+364))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	al = m.Env.PyObject_Init(m, j, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
	goto i
f:
	if l2 != 1 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	i = p
	goto e
g:
	af = m.G1
	ag = Fn10315(m, l3, l1+l2<<2, b+64, b+76, l2, v, af+53076)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag < 0 {
		goto r
	}
	if l2 != 0 {
		i = e
		goto e
	}
	if e != 0 {
		i = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 53076
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 99017
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, o+98397, b+32)
	a = m.M
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto g
o:
	ax = m.Env.PyObject_SetAttr(m, x, Q, d)
	a = m.M
	S = ax
	goto p
q:
	if 1073741823 < t {
		f = c
		g = s
		goto b
	}
	X = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		f = c
		g = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = s
	goto b
}
func Fn10330(m *base.Module) int32 {
	a := m.M
	var I, b, r, c, f, J, K, L, N, O, P, Q, s, g, R, S int32
	var T, U, V, W, t, i, X, Y, Z, aa, ab, u, j, ac, ad, ae int32
	var af, ag, v, k, ah, ai, aj, ak, al, w, l, am, an, ao, ap, aq int32
	var x, d, ar, as, at, au, av, aw, ax, ay, y, n, az, aA, aB, aC int32
	var aD, z, e, aE, aF, aG, A, aH, aI, aJ, aK, B, h, aL, aM, aN int32
	var aO, aP, aQ, C, D, E, p, F, q, G, H, o int32
	I = m.G0
	b = I - 80
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	f = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	s = Fn10342(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[182])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	t = Fn10342(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	u = Fn10342(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188]))) = u
	if u == 0 {
		goto a
	}
	j = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	v = Fn10342(m, b+32, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	w = Fn10342(m, b+28, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[195]))) = w
	if w == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[191])))
	x = Fn10342(m, b+24, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	y = Fn10342(m, b+20, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	z = Fn10342(m, b+16, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	B = Fn10342(m, b+12, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214]))) = B
	if B == 0 {
		goto a
	}
	h = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	C = Fn10342(m, b+8, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218]))) = C
	if C == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		o = 0
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	p = 0
	if E == p {
		H = p
		goto c
	}
	o = p
b:
	m.G0 = b + 80
	return o
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = H
	goto b
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		o = r
		goto b
	}
	q = -1
	G = F + q
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		o = q
		goto b
	}
	H = q
	goto c
}
func Fn10730(m *base.Module) int32 {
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
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	s = Fn10743(m, b+44, b+48, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225]))) = s
	if s == 0 {
		goto a
	}
	f = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227])))
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	t = Fn10743(m, b+40, b+48, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[230])))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	u = Fn10743(m, b+36, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[231])))
	v = Fn10743(m, b+32, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[222])))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[237])))
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[238])))
	w = Fn10743(m, b+28, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[239]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	x = Fn10743(m, b+24, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[243]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[245])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	y = Fn10743(m, b+20, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	z = Fn10743(m, b+16, b+48, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[251]))) = z
	if z == 0 {
		goto a
	}
	k = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[222])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[254])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	A = Fn10743(m, b+12, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[256]))) = A
	if A == 0 {
		goto a
	}
	d = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	B = Fn10743(m, b+8, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263]))) = B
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
func Fn11169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, A, b, B, l, n, p, C, D, d, e, E, F, G, f, q int32
	var c, H, r, I, s, J, g, K, L, N, t, u, O, h, i, v int32
	var w, j, x, y, z, k int32
	var P int64
	_, _ = G, N
	o = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	B = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == o {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 3852
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 99017
	K = m.G26
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+98397, b)
	a = m.M
a:
	z = m.G1
	Fn10864(m, z+3829, 607, z+1359)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if h == 0 {
		goto g
	}
	i = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if i == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	j = i
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		k = j
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = j
	goto c
l:
	O = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	h = O
	goto f
m:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	H = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[265])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(I)+72))
	if s == 0 {
		goto l
	}
	J = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	h = J
	goto f
d:
	if l2 != 1 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	c = f
	goto b
e:
	C = m.G1
	D = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, l, C+3852)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D < 0 {
		goto m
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
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 3852
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 99017
	E = m.G26
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+98397, b+32)
	a = m.M
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
g:
	Fn10823(m, h)
	a = m.M
	w = m.G1
	Fn10864(m, w+3829, 608, w+1359)
	a = m.M
	j = 0
	goto k
}
func Fn11194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[264])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 16594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 99017
	af = m.G26
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, j+98397, b)
	a = m.M
a:
	S = m.G1
	Fn10864(m, S+16571, 776, S+1359)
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
	Fn10864(m, P+16571, 781, P+1359)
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
	Fn10864(m, L+16571, l, L+1359)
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
	ai = m.G58
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = Fn10857(m, aj, b+68, -2147483647)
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
	Fn10864(m, G+16571, 782, G+1359)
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
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[266])))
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
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[267])))
	e = Fn11051(m, b+76, ae)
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
	W = Fn11049(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+16594)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 16594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 99017
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+98397, b+32)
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
	Fn10898(m, g, s, s, s)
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
func Fn11292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[264])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 48522
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 99017
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+98397, b)
	a = m.M
a:
	S = m.G1
	Fn10864(m, S+48403, 2117, S+1359)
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
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[270])))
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
	Fn10823(m, s)
	a = m.M
	N = m.G1
	Fn10864(m, N+48403, t, N+1359)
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
	x = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[268])))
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
	W = Fn11049(m, l3, l1+l2<<2, b+64, b+76, l2, p, V+48522)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48522
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 99017
	X = m.G26
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, k+98397, b+32)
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
	Fn10864(m, L+48403, 2132, L+1359)
	a = m.M
	g = 0
	goto d
o:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[269])))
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
	aq = m.G33
	if c == aq {
		goto j
	}
	ar = m.G34
	if c == ar {
		goto j
	}
	as = m.G5
	if c != as {
		goto y
	}
j:
	at = m.G33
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
	au = m.G33
	av = m.G34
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
func Fn11607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G12
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G12
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G11
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G11
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G11
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98797, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G43
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G12
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn11637(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+85923)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+78289)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+85879)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G36
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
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
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G23
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[271])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn11757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G12
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G12
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G11
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G11
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G11
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G33
	if c == V {
		goto d
	}
	W = m.G34
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G33
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G15
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G12
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G33
	if d == ag {
		goto e
	}
	ah = m.G34
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G33
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G17
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G15
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G25
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G17
	if N == aq {
		ar = Fn11759(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G25
	if N != as {
		goto c
	}
	at = Fn11760(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G25
	if O == av {
		aw = Fn11761(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G17
	if O != ax {
		goto c
	}
	ay = Fn11762(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G33
	if e == az {
		goto f
	}
	aA = m.G34
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G33
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn12050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	an = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[273])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 87963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 26280
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+98397, b)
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
	Fn11997(m, V+87879, 116, V+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 87963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 26280
	ak = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+98397, b+32)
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
	n = Fn12051(m, g, f)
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
	ae = Fn12037(m, l3, z, b+56, b+72, l2, k, ad+87963)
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
	Z = Fn12037(m, l3, z, b+56, b+72, l2, k, Y+87963)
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
	Fn11982(m, f)
	a = m.M
	L = m.G1
	Fn11997(m, L+87879, 118, L+1590)
	a = m.M
	c = 0
	goto g
}
func Fn12051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G12
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G12
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G11
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G11
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G11
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98797, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G43
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G12
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn12052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	an = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[273])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 87832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 26280
	aa = m.G26
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+98397, b)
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
	Fn11997(m, V+87816, 120, V+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 87832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 26280
	ak = m.G26
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+98397, b+32)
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
	n = Fn12051(m, f, g)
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
	ae = Fn12037(m, l3, z, b+56, b+72, l2, k, ad+87832)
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
	Z = Fn12037(m, l3, z, b+56, b+72, l2, k, Y+87832)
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
	Fn11982(m, f)
	a = m.M
	L = m.G1
	Fn11997(m, L+87816, 122, L+1590)
	a = m.M
	c = 0
	goto g
}
func Fn12067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, B, Z, j, C, q, D, r, E, aa, ab, s, F, t, G int32
	var k, ac, ad, ae, af, ag, H, u, v, I, ah, J, K, w, c, d int32
	var ai, aj, ak, al, L, x, e, f, y, N, z, l, A, O, g, P int32
	var Q, R, S, h, n, am, an, ao, o, T, U, p, V, W, X, i int32
	var ap int64
	_, _ = ae, ao
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	ap = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[273])))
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
	C = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 87261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 26280
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+98397, b)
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
	Fn11997(m, X+87248, 222, X+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 87261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 26280
	am = m.G26
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+98397, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	x = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	y = m.Env.PyNumber_FloorDivide(m, e, f)
	a = m.M
	if y == x {
		A = x
		goto j
	}
	N = 0
	z = m.Env.PyNumber_Remainder(m, e, f)
	a = m.M
	if z == N {
		A = N
		goto j
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto q
	}
	A = z
j:
	Fn11982(m, y)
	a = m.M
	Fn11982(m, A)
	a = m.M
	O = m.G1
	Fn11997(m, O+87248, 228, O+1590)
	a = m.M
	g = x
r:
	if e == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if f == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	H = (2 - l2) & 3
	if H == 0 {
		w = l2
		goto s
	}
	u = l2
	v = b + 72 + l2<<2
	I = H
t:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if ah == 0 {
		h = u
		goto a
	}
	J = u + 1
	K = I + -1
	if K != 0 {
		u = J
		v = v + 4
		I = K
		goto t
	}
	w = J
s:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = w
	d = b + 72 + w<<2
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto v
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn12037(m, l3, C, b+56, b+72, l2, j, af+87261)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aa = m.G1
	ab = Fn12037(m, l3, C, b+56, b+72, l2, j, aa+87261)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	L = c + 4
	if L != 2 {
		c = L
		d = d + 16
		goto u
	}
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	g = l
	goto r
}
func Fn12068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, B, Z, j, C, q, D, r, E, aa, ab, s, F, t, G int32
	var k, ac, ad, ae, af, ag, H, u, v, I, ah, J, K, w, c, d int32
	var ai, aj, ak, al, L, x, e, f, y, N, z, l, A, O, g, P int32
	var Q, R, S, h, n, am, an, ao, o, T, U, p, V, W, X, i int32
	var ap int64
	_, _ = ae, ao
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	ap = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[273])))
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
	C = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 87236
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 26280
	ac = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+98397, b)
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
	Fn11997(m, X+87223, 230, X+1590)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 87236
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 26280
	am = m.G26
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+98397, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	x = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = m.Env.PyNumber_FloorDivide(m, e, f)
	a = m.M
	if y == x {
		A = x
		goto j
	}
	N = 0
	z = m.Env.PyNumber_Remainder(m, e, f)
	a = m.M
	if z == N {
		A = N
		goto j
	}
	l = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if l != 0 {
		goto q
	}
	A = z
j:
	Fn11982(m, y)
	a = m.M
	Fn11982(m, A)
	a = m.M
	O = m.G1
	Fn11997(m, O+87223, 236, O+1590)
	a = m.M
	g = x
r:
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
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	H = (2 - l2) & 3
	if H == 0 {
		w = l2
		goto s
	}
	u = l2
	v = b + 72 + l2<<2
	I = H
t:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if ah == 0 {
		h = u
		goto a
	}
	J = u + 1
	K = I + -1
	if K != 0 {
		u = J
		v = v + 4
		I = K
		goto t
	}
	w = J
s:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = w
	d = b + 72 + w<<2
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto v
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn12037(m, l3, C, b+56, b+72, l2, j, af+87236)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aa = m.G1
	ab = Fn12037(m, l3, C, b+56, b+72, l2, j, aa+87236)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
v:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	L = c + 4
	if L != 2 {
		c = L
		d = d + 16
		goto u
	}
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = y
	g = l
	goto r
}
func Fn12075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, K, b, L, q, r, t, N, O, d, l, P, Q, R, n, u int32
	var c, h, S, v, o, T, U, V, w, x, W, y, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, e, al, am, an, i, f int32
	var z, ao, A, B, C, D, E, F, j, p, G, H, I, k int32
	var ap int64
	var aq, ar, as, at, au, g, J float64
	_, _ = R, V
	s = 0
	K = m.G0
	b = K - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	L = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == s {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 99017
	T = m.G26
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, o+98397, b)
	a = m.M
b:
	I = m.G1
	Fn11997(m, I+72479, 271, I+1590)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		k = j
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		k = j
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	if H != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto d
a:
	F = m.G1
	Fn11997(m, F+72479, 273, F+1590)
	a = m.M
	j = 0
	goto i
n:
	if i == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
e:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	ao = m.G14
	A = Fn11996(m, ao, b+68, -2147483647, z)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto j
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if A == 0 {
		goto a
	}
	j = A
	goto i
o:
	W = m.G11
	if h != W {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(y) {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = m.Env.PyFloat_FromDouble(m, base.F64_convert_i32_s(X*(1-y&3)))
	a = m.M
	e = Y
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if e == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = m.G12
	if al == am {
		f = e
		goto e
	}
	an = Fn12078(m, b+76)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if an < 0 {
		goto n
	}
	f = i
	goto e
r:
	if d == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = m.G12
	if h != S {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	f = c
	goto e
g:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	c = n
	goto f
h:
	N = m.G1
	O = Fn12037(m, l3, l1+l2<<2, b+64, b+60, l2, q, N+72492)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O < 0 {
		goto r
	}
	if l2 != 0 {
		c = d
		goto f
	}
	if d != 0 {
		c = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 72492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 99017
	P = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, l+98397, b+32)
	a = m.M
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto h
v:
	ak = m.Env.PyNumber_Float(m, c)
	a = m.M
	e = ak
	goto k
c:
	if base.F64_ne(g, float64(-1)) != 0 {
		J = g
		goto w
	}
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai != 0 {
		goto a
	}
	J = float64(-1)
w:
	aj = m.Env.PyFloat_FromDouble(m, J)
	a = m.M
	e = aj
	goto k
q:
	au = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	g = au
	goto c
p:
	Z = m.G15
	if h != Z {
		goto x
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&64 == 0 {
		goto y
	}
	ab = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+64)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aq = Fn12076(m, c, ab, ac)
	a = m.M
	g = aq
	goto c
x:
	ad = m.G17
	if h != ad {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = Fn12076(m, c, c+16, ae)
	a = m.M
	g = as
	goto c
y:
	ar = Fn12077(m, c)
	a = m.M
	g = ar
	goto c
z:
	af = m.G25
	if h != af {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = Fn12076(m, c, ag, ah)
	a = m.M
	g = at
	goto c
}
func Fn12288(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, k, I, J, K, L, N, s, g, O, P, Q, R int32
	var S, T, t, d, U, V, W, X, Y, Z, aa, ab, u, f, ac, ad int32
	var ae, af, ag, ah, ai, v, l, aj, ak, al, am, an, w, h, ao, ap int32
	var aq, ar, as, at, x, n, au, av, aw, ax, ay, y, e, az, aA, aB int32
	var aC, aD, aE, aF, aG, z, i, aH, aI, aJ, aK, aL, aM, A, j, aN int32
	var aO, aP, aQ, aR, aS, B, C, D, p, E, q, F, G, o int32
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
	k = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[277])))
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278])))
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[279])))
	s = Fn12299(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[283])))
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[284])))
	t = Fn12299(m, b+40, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[277])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[289])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[290])))
	u = Fn12299(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[291]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277])))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[293])))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294])))
	v = Fn12299(m, b+32, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[295]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[277])))
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[297])))
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	w = Fn12299(m, b+28, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	x = Fn12299(m, b+24, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[303]))) = x
	if x == 0 {
		goto a
	}
	n = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[277])))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[305])))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306])))
	y = Fn12299(m, b+20, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[307]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	z = Fn12299(m, b+16, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318])))
	A = Fn12299(m, b+12, b+48, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[319]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[321])))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[322])))
	B = Fn12299(m, b+8, b+48, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[323]))) = B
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
func Fn12294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G12
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G12
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G11
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G11
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G11
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G12
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G43
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G26
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+98797, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G43
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G43
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G43
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G43
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G26
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+98797, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G12
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G11
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
