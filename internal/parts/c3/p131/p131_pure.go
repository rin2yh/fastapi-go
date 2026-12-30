//go:build !arm64 && !amd64

package p131

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p130"
	"unsafe"
)

func Fn805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, g, b, ay, az, x, aA, aB, aC, e, N, aD, aE, aF, k, aG int32
	var aH, O, P, y, l, Q, aI, R, n, z, S, T, aJ, f, A, d int32
	var aK, U, aL, B, V, C, W, X, D, E, Y, h, F, Z, aa, aM int32
	var aN, aO, ab, j, ac, ad, o, ae, af, aP, aQ, c, ag, aR, aS, aT int32
	var ah, G, aU, aV, aW, ai, aX, aY, p, aj, ak, q, H, al, aZ, am int32
	var r, an, ao, i, ap, aq, ar, as, at, au, I, J, s, av, t, u int32
	var v, K, a0, aw, w, L int32
	_, _ = aF, aT
	ax = m.G0
	g = ax - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ay {
	case 0:
		goto r
	case 1:
		goto s
	default:
		L = 0
	}
i:
	m.G0 = g + 32
	return L
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn603(m, l0)
	a = m.M
	L = w
	goto i
b:
	Fn557(m, u)
	a = m.M
	Fn557(m, t)
	a = m.M
	Fn557(m, v)
	a = m.M
	K = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == K {
		w = K
		goto a
	}
	aw = m.G1
	Fn783(m)
	a = m.M
	Fn589(m, aw+25400, 1139, aw+2522)
	a = m.M
	w = K
	goto a
c:
	av = 0
	t = s
	u = av
	v = av
	goto b
e:
	t = I
	u = J
	v = 0
	goto b
j:
	I = 0
	J = au
	goto e
d:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		w = ar
		goto a
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	w = at
	goto a
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	if o == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if c != 0 {
		goto u
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag + 35002
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, ag+54049, g+16)
	a = m.M
	au = j
	goto j
m:
	Z = m.T0[F].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if Z != 0 {
		ab = Y
		j = h
		ac = Z
		ad = F
		goto l
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		i = h
		goto d
	}
	aM = m.G27
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = Fn614(m, aa, aN)
	a = m.M
	if aO != 0 {
		goto t
	}
	au = h
	goto j
g:
	aK = m.G31
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != aK {
		goto v
	}
	if U <= f {
		i = d
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aL+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V < 1073741824 {
		X = V
		D = B
		goto n
	}
	E = B
o:
	ab = f + 1
	j = d
	ac = E
	ad = 0
	goto l
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if l2 == z {
		I = z
		J = n
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T != 0 {
		Y = S
		h = n
		F = T
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = S
	A = aJ
	d = n
	goto g
r:
	az = m.G5
	if l2 == az {
		goto w
	}
	x = 0
	if l2 == x {
		s = x
		goto c
	}
	aA = m.G1
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+25810)
	a = m.M
	s = x
	goto c
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = N + 93017
		aD = m.G39
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aF = m.Env.PyErr_Format(m, aE, N+7102, g)
		a = m.M
		s = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G31
	if k == aG {
		goto x
	}
	aH = m.G32
	if k != aH {
		goto y
	}
x:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		f = O
		A = k
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	f = O
	A = k
	d = e
	goto g
y:
	y = 0
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == y {
		s = y
		goto c
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if R == Q {
		t = y
		u = l
		v = Q
		goto b
	}
	Y = -1
	h = l
	F = R
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
	E = D
	goto o
v:
	if U <= f {
		i = d
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		E = C
		goto o
	}
	X = W
	D = C
	goto n
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if aV&16 == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ai == 0 {
		goto p
	}
	aX = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	p = aX
A:
	if p == 0 {
		I = c
		J = j
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto B
	}
	t = 0
	u = j
	v = p
	goto b
p:
	aY = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	p = aY
	goto A
B:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		am = H
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = aZ
C:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = q
	goto i
}
func Fn1456(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn1508(m *base.Module) int32 {
	a := m.M
	var B, b, l, C, n, D, o, E, F, G, H, I, J, f, K, p int32
	var L, q, N, O, P, Q, R, S, g, T, r, U, s, V, W, X int32
	var Y, Z, aa, h, ab, t, ac, u, ad, ae, af, ag, ah, ai, i, aj int32
	var v, ak, w, al, am, an, ao, ap, aq, j, ar, x, as, y, at, au int32
	var av, aw, ax, ay, k, az, z, aA, A, aB, aC, aD, aE, aF, aG, c int32
	var aH, e, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = D, I, L, R, U, Z, ac, ah, ak, ap, as, ax, aA, aF
	B = m.G0
	b = B - 112
	m.G0 = b
	l = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	D = m.Env.PyObject_GetOptionalAttr(m, C, n, b+108)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = o
		K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
		p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
		L = m.Env.PyObject_GetOptionalAttr(m, K, p, b+108)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+108))
		if q != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4]))) = q
			T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
			r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
			U = m.Env.PyObject_GetOptionalAttr(m, T, r, b+108)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+108))
			if s != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6]))) = s
				ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
				t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
				ac = m.Env.PyObject_GetOptionalAttr(m, ab, t, b+108)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+108))
				if u != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = u
					aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
					v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
					ak = m.Env.PyObject_GetOptionalAttr(m, aj, v, b+108)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+108))
					if w != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))) = w
						ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
						x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
						as = m.Env.PyObject_GetOptionalAttr(m, ar, x, b+108)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+108))
						if y != 0 {
							k = m.G1
							*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12]))) = y
							az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
							z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
							aA = m.Env.PyObject_GetOptionalAttr(m, az, z, b+108)
							a = m.M
							A = *(*int32)(unsafe.Add(a, uint32(b)+108))
							if A != 0 {
								c = m.G1
								aH = m.G31
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = aH
								e = m.G11
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = e
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = e
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = e
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = e
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = A
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = c + 848184
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = c + 848748
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = c + 848488
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = c + 848296
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = c + 848132
								d = 0
							} else {
								aB = m.Env.PyErr_Occurred(m)
								a = m.M
								if aB != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
									aC = m.G1
									aD = m.G16
									aE = *(*int32)(unsafe.Add(a, uint32(aD)))
									aF = m.Env.PyErr_Format(m, aE, aC+64351, b+96)
									a = m.M
								}
								aG = m.G1
								*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[19]))) = 0
								d = -1
							}
						} else {
							at = m.Env.PyErr_Occurred(m)
							a = m.M
							if at != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								au = m.G1
								av = m.G16
								aw = *(*int32)(unsafe.Add(a, uint32(av)))
								ax = m.Env.PyErr_Format(m, aw, au+64351, b+80)
								a = m.M
							}
							ay = m.G1
							*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[12]))) = 0
							d = -1
						}
					} else {
						al = m.Env.PyErr_Occurred(m)
						a = m.M
						if al != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							am = m.G1
							an = m.G16
							ao = *(*int32)(unsafe.Add(a, uint32(an)))
							ap = m.Env.PyErr_Format(m, ao, am+64351, b+64)
							a = m.M
						}
						aq = m.G1
						*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[10]))) = 0
						d = -1
					}
				} else {
					ad = m.Env.PyErr_Occurred(m)
					a = m.M
					if ad != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						ae = m.G1
						af = m.G16
						ag = *(*int32)(unsafe.Add(a, uint32(af)))
						ah = m.Env.PyErr_Format(m, ag, ae+64351, b+48)
						a = m.M
					}
					ai = m.G1
					*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[8]))) = 0
					d = -1
				}
			} else {
				V = m.Env.PyErr_Occurred(m)
				a = m.M
				if V != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					W = m.G1
					X = m.G16
					Y = *(*int32)(unsafe.Add(a, uint32(X)))
					Z = m.Env.PyErr_Format(m, Y, W+64351, b+32)
					a = m.M
				}
				aa = m.G1
				*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[6]))) = 0
				d = -1
			}
		} else {
			N = m.Env.PyErr_Occurred(m)
			a = m.M
			if N != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
				O = m.G1
				P = m.G16
				Q = *(*int32)(unsafe.Add(a, uint32(P)))
				R = m.Env.PyErr_Format(m, Q, O+64351, b+16)
				a = m.M
			}
			S = m.G1
			*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[4]))) = 0
			d = -1
		}
	} else {
		E = m.Env.PyErr_Occurred(m)
		a = m.M
		if E != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			F = m.G1
			G = m.G16
			H = *(*int32)(unsafe.Add(a, uint32(G)))
			I = m.Env.PyErr_Format(m, H, F+64351, b)
			a = m.M
		}
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[2]))) = 0
		d = -1
	}
	m.G0 = b + 112
	return d
}
func Fn1721(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn1726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, g, b, ay, az, x, aA, aB, aC, e, N, aD, aE, aF, k, aG int32
	var aH, O, P, y, l, Q, aI, R, n, z, S, T, aJ, f, A, d int32
	var aK, U, aL, B, V, C, W, X, D, E, Y, h, F, Z, aa, aM int32
	var aN, aO, ab, j, ac, ad, o, ae, af, aP, c, ag, aQ, aR, aS, ah int32
	var G, aT, aU, aV, ai, aW, aX, p, aj, ak, q, H, al, aY, am, r int32
	var an, ao, i, ap, aq, ar, as, at, au, I, J, s, av, t, u, v int32
	var K, aZ, aw, w, L int32
	_, _ = aF, aS
	ax = m.G0
	g = ax - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ay {
	case 0:
		goto r
	case 1:
		goto s
	default:
		L = 0
	}
i:
	m.G0 = g + 32
	return L
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1548(m, l0)
	a = m.M
	L = w
	goto i
b:
	Fn1505(m, u)
	a = m.M
	Fn1505(m, t)
	a = m.M
	Fn1505(m, v)
	a = m.M
	K = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == K {
		w = K
		goto a
	}
	aw = m.G1
	Fn1719(m)
	a = m.M
	Fn1535(m, aw+25400, 379, aw+1545)
	a = m.M
	w = K
	goto a
c:
	av = 0
	t = s
	u = av
	v = av
	goto b
e:
	t = I
	u = J
	v = 0
	goto b
j:
	I = 0
	J = au
	goto e
d:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		w = ar
		goto a
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	w = at
	goto a
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	if o == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if c != 0 {
		goto u
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag + 45245
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, ag+54049, g+16)
	a = m.M
	au = j
	goto j
m:
	Z = m.T0[F].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if Z != 0 {
		ab = Y
		j = h
		ac = Z
		ad = F
		goto l
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		i = h
		goto d
	}
	aM = m.G27
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = Fn1560(m, aa, aN)
	a = m.M
	if aO != 0 {
		goto t
	}
	au = h
	goto j
g:
	aK = m.G31
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != aK {
		goto v
	}
	if U <= f {
		i = d
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aL+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V < 1073741824 {
		X = V
		D = B
		goto n
	}
	E = B
o:
	ab = f + 1
	j = d
	ac = E
	ad = 0
	goto l
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if l2 == z {
		I = z
		J = n
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T != 0 {
		Y = S
		h = n
		F = T
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = S
	A = aJ
	d = n
	goto g
r:
	az = m.G5
	if l2 == az {
		goto w
	}
	x = 0
	if l2 == x {
		s = x
		goto c
	}
	aA = m.G1
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+25810)
	a = m.M
	s = x
	goto c
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = N + 93017
		aD = m.G39
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aF = m.Env.PyErr_Format(m, aE, N+7102, g)
		a = m.M
		s = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G31
	if k == aG {
		goto x
	}
	aH = m.G32
	if k != aH {
		goto y
	}
x:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		f = O
		A = k
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	f = O
	A = k
	d = e
	goto g
y:
	y = 0
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == y {
		s = y
		goto c
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if R == Q {
		t = y
		u = l
		v = Q
		goto b
	}
	Y = -1
	h = l
	F = R
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
	E = D
	goto o
v:
	if U <= f {
		i = d
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		E = C
		goto o
	}
	X = W
	D = C
	goto n
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&16 == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ai == 0 {
		goto p
	}
	aW = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	p = aW
A:
	if p == 0 {
		I = c
		J = j
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto B
	}
	t = 0
	u = j
	v = p
	goto b
p:
	aX = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	p = aX
	goto A
B:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		am = H
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = aY
C:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = q
	goto i
}
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, Z, b, aa, r, s, x, t, ab, ac, c, k, ad, ae, af, l int32
	var y, f, z, n, A, ag, B, C, d, ah, o, ai, aj, ak, D, E int32
	var al, F, G, H, I, J, e, K, am, g, an, ao, ap, aq, ar, h int32
	var L, N, O, as, at, P, Q, R, i, S, T, U, V, u, W, p int32
	var q, X, Y, j int32
	var au, v int64
	_, _, _ = af, ah, ak
	w = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aa = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86597
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 100125
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, o+99579, b)
	a = m.M
a:
	J = m.G1
	Fn1535(m, J+86230, 467, J+1545)
	a = m.M
	j = 0
b:
	m.G0 = b + 64
	return j
h:
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		j = q
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto b
c:
	V = m.G1
	Fn1535(m, V+86230, 468, V+1545)
	a = m.M
	u = 0
	W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W == u {
		j = u
		goto b
	}
	p = W
	q = u
	goto h
d:
	S = m.G1
	Fn1535(m, S+25363, 468, S+1545)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
o:
	am = m.G2
	g = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	h = Fn1718(m, an, am+803, ao, e, ap, aq, ar)
	a = m.M
	if h == 0 {
		i = e
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	P = Fn1528(m, at, b+60, -2147483647, O)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if P == 0 {
		goto c
	}
	p = f
	q = P
	goto h
l:
	al = *(*int32)(unsafe.Add(a, uint32(n)+152))
	F = m.T0[al].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if F != 0 {
		e = F
		goto i
	}
	G = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		i = G
		goto d
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	i = I
	goto d
p:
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
	z = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[27])))
	if A < 1 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if ag != 28 {
		goto l
	}
	B = m.G1
	C = A + -1
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27]))) = C
	d = *(*int32)(unsafe.Add(a, uint32(B+846420+C<<2)+2940))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = v
	ah = m.Env.PyObject_Init(m, d, n)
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
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	f = l
	goto e
g:
	t = 0
	ab = m.G1
	ac = Fn1673(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ab+86597, t)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < t {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 86597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+99579, b+32)
	a = m.M
	goto a
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
}
func Fn1774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, z, Y, h, A, o, B, p, C, q, Z, aa, r, D, s int32
	var E, i, ab, ac, ad, t, ae, af, F, u, v, G, ag, H, I, w int32
	var c, d, ah, ai, aj, ak, J, e, x, al, am, f, y, K, L, N int32
	var j, O, P, Q, R, g, k, an, ao, ap, l, S, T, n, U, V int32
	var W int32
	var aq int64
	_, _ = ad, ap
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aq = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto c
	}
	if h == 0 {
		goto i
	}
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 29878
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 20997
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+99579, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	W = m.G1
	Fn1535(m, W+29860, 740, W+1545)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 29878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 20997
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+99579, b+32)
	a = m.M
	goto c
o:
	g = c + 2
	goto a
p:
	g = c + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	f = Fn1528(m, am, b+60, -2147483647, x)
	a = m.M
	if f == x {
		goto g
	}
	y = 0
	Fn1571(m, f, y, y, y)
	a = m.M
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
	N = m.G1
	Fn1535(m, N+29860, 747, N+1545)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto h
	}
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
	if e == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
k:
	F = (2 - l2) & 3
	if F == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	G = F
r:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		g = u
		goto a
	}
	H = u + 1
	I = G + -1
	if I != 0 {
		u = H
		v = v + 4
		G = I
		goto r
	}
	w = H
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
s:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		g = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto t
	}
	g = c + 1
	goto a
l:
	t = 0
	ae = m.G1
	af = Fn1673(m, l3, A, b+56, t, b+72, l2, h, ae+29878, t)
	a = m.M
	if af < t {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	Z = m.G1
	aa = Fn1673(m, l3, A, b+56, q, b+72, l2, h, Z+29878, q)
	a = m.M
	if aa < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ak == 0 {
		goto p
	}
	J = c + 4
	if J != 2 {
		c = J
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn2030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, S, b, T, n, o, t, U, V, e, j, W, X, Y, k, u int32
	var d, Z, f, v, aa, ab, ac, l, ad, ae, af, w, x, y, ag, ah int32
	var c, z, A, p, B, q, ai, aj, g, C, ak, al, D, E, F, G int32
	var H, I, J, r, K, L, N, O, h, P, Q, R, i int32
	var am int64
	_, _, _ = Y, ac, af
	s = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	T = m.G1
	am = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	if l3 == s {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 26368
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 100125
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+99579, b+16)
	a = m.M
b:
	R = m.G1
	Fn1806(m, R+26320, 632, R+1136)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
g:
	if d == 0 {
		i = h
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		i = h
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = h
	goto c
a:
	O = m.G1
	Fn1806(m, O+26320, 633, O+1136)
	a = m.M
	h = 0
	goto g
n:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ah, b+72, int32(-2147483646), int32(0))
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto h
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if c == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		q = p
		goto p
	}
	B = p + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	q = B
p:
	ai = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aj = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[37])))
	if g == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
r:
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[38])))
	D = m.Env.PyObject_VectorcallMethod(m, al, b+72, int32(-2147483647), g)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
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
	if D == 0 {
		goto a
	}
	h = D
	goto g
s:
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if f != 0 {
		goto n
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 41575
	aa = m.G16
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, v+54049, b)
	a = m.M
	goto a
e:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
	d = k
	goto d
f:
	U = m.G1
	V = Fn1933(m, l3, l1+l2<<2, b+72, b+68, l2, n, U+26368)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V < 0 {
		goto s
	}
	if l2 != 0 {
		d = e
		goto d
	}
	if e != 0 {
		d = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 26368
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 100125
	W = m.G15
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, j+99579, b+48)
	a = m.M
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = t + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	goto f
q:
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		L = r
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto a
	}
	L = K
u:
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2260(m *base.Module) int32 {
	a := m.M
	var w, b, d, x, y, l, e, z, A, n, f, B, C, o, g, D int32
	var E, p, h, F, G, q, i, H, I, r, j, J, K, s, k, L int32
	var N, t, c, O, P, Q, R, S, T, U, V, W, X, u, v int32
	var Y int64
	w = m.G0
	b = w - 48
	m.G0 = b
	d = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = n
	if n == 0 {
		goto a
	}
	f = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	o = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))) = o
	if o == 0 {
		goto a
	}
	g = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47]))) = p
	if p == 0 {
		goto a
	}
	h = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = q
	if q == 0 {
		goto a
	}
	i = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53]))) = s
	if s == 0 {
		goto a
	}
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(Y, int64(32))
	u = m.Env.PyTuple_FromArray(m, b, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = u
	if u != 0 {
		v = 0
		goto b
	}
a:
	v = -1
b:
	m.G0 = b + 48
	return v
}
func Fn2261(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, d, G, H, I, J, K, L, N, O, P, r, l int32
	var Q, R, S, T, U, V, s, e, W, X, Y, Z, aa, ab, ac, t int32
	var f, ad, ae, af, ag, ah, ai, aj, u, g, ak, al, am, an, ao, ap int32
	var aq, v, h, ar, as, at, au, av, aw, ax, w, i, ay, az, aA, aB int32
	var aC, aD, aE, x, j, aF, aG, aH, aI, aJ, aK, aL, y, k, aM, aN int32
	var aO, aP, aQ, aR, aS, z, A, B, o, C, p, D, E, n int32
	F = m.G0
	b = F - 80
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	r = Fn2273(m, b+44, b+48, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))) = r
	if r == 0 {
		goto a
	}
	l = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	s = Fn2273(m, b+40, b+48, T, U, V, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
	t = Fn2273(m, b+36, b+48, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	u = Fn2273(m, b+32, b+48, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	v = Fn2273(m, b+28, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	w = Fn2273(m, b+24, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	x = Fn2273(m, b+20, b+48, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	y = Fn2273(m, b+16, b+48, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	z = Fn2273(m, b+12, b+48, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 80
	return n
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
func Fn2691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, W, b, X, q, r, u, Y, Z, f, i, aa, ab, ac, j, v int32
	var c, ad, w, ae, x, af, k, ag, ah, ai, y, z, aj, e, l, ak int32
	var al, A, n, B, am, C, an, D, ao, ap, d, E, F, G, aq, ar int32
	var o, H, s, I, J, K, L, N, O, P, Q, R, g, S, h, T int32
	var U, V, p int32
	var as int64
	_, _ = ac, ai
	t = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	X = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == t {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 100125
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+99579, b)
	a = m.M
a:
	V = m.G1
	Fn2633(m, V+51156, 90, V+1275)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
i:
	l = 94
	if e == 0 {
		g = l
		goto b
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[100])))
	A = m.Env.PyObject_HasAttrWithError(m, e, al)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == -1 {
		goto n
	}
	if 1073741823 < n {
		goto j
	}
	B = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if A == 0 {
		goto e
	}
	am = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if D == 0 {
		goto o
	}
	ao = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = ao
p:
	E = 95
	if d == 0 {
		g = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
q:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto f
	}
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		J = s
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto f
	}
	J = I
r:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if o == 0 {
		g = E
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		h = O
		goto k
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	h = Q
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		p = h
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		p = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = h
	goto d
s:
	aj = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	e = aj
	goto i
t:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	ad = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if x == 0 {
		goto s
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	e = af
	goto i
g:
	if l2 != 1 {
		goto m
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
	Y = m.G1
	Z = Fn2679(m, l3, l1+l2<<2, b+56, b+52, l2, q, Y+51614)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z < 0 {
		goto t
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 100125
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+99579, b+32)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
b:
	S = m.G1
	Fn2633(m, S+51156, g, S+1275)
	a = m.M
	h = 0
	goto k
n:
	if 1073741823 < n {
		g = l
		goto b
	}
	R = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = l
	goto b
o:
	ap = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ap
	goto p
}
func Fn2698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, W, b, X, q, r, u, Y, Z, f, i, aa, ab, ac, j, v int32
	var c, ad, w, ae, x, af, k, ag, ah, ai, y, z, aj, e, l, ak int32
	var al, A, n, B, am, C, an, D, ao, ap, d, E, F, G, aq, ar int32
	var o, H, s, I, J, K, L, N, O, P, Q, R, g, S, h, T int32
	var U, V, p int32
	var as int64
	_, _ = ac, ai
	t = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	X = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	if l3 == t {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 100125
	ag = m.G15
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+99579, b)
	a = m.M
a:
	V = m.G1
	Fn2633(m, V+51101, 159, V+1275)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
i:
	l = 163
	if e == 0 {
		g = l
		goto b
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[100])))
	A = m.Env.PyObject_HasAttrWithError(m, e, al)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if A == -1 {
		goto n
	}
	if 1073741823 < n {
		goto j
	}
	B = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if A == 0 {
		goto e
	}
	am = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if D == 0 {
		goto o
	}
	ao = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	d = ao
p:
	E = 164
	if d == 0 {
		g = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
q:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	o = m.Env.PyObject_VectorcallMethod(m, ar, b+56, int32(-2147483647), G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto f
	}
	s = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		J = s
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto f
	}
	J = I
r:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	if o == 0 {
		g = E
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		h = O
		goto k
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	h = Q
k:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		p = h
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		p = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = h
	goto d
s:
	aj = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	e = aj
	goto i
t:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	ad = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[99])))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if x == 0 {
		goto s
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	e = af
	goto i
g:
	if l2 != 1 {
		goto m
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
	Y = m.G1
	Z = Fn2679(m, l3, l1+l2<<2, b+56, b+52, l2, q, Y+51614)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z < 0 {
		goto t
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 100125
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+99579, b+32)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
b:
	S = m.G1
	Fn2633(m, S+51101, g, S+1275)
	a = m.M
	h = 0
	goto k
n:
	if 1073741823 < n {
		g = l
		goto b
	}
	R = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = l
	goto b
o:
	ap = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	d = ap
	goto p
}
func Fn3158(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn3290(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn3537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, b, af, u, v, c, d, j, w, x, k, ag, ah, y, z, A int32
	var l, n, o, B, C, p, D, q, ai, E, F, aj, ak, r, G, s int32
	var H, I, al, am, J, K, L, N, O, P, Q, R, S, t, T, e int32
	var an, ao, ap, aq, U, ar, f, V, W, X, as, Y, at, au, g, av int32
	var aw, ax, h, Z, aa, ab, ac, ad, i int32
	var ay int64
	_, _ = ap, ax
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	u = 1
	if u < l2 {
		goto j
	}
	v = u
k:
	c = m.Env.PyTuple_FromArray(m, l1+4, v+-1)
	a = m.M
	ay = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto b
	}
	if d == 0 {
		goto f
	}
	if l2 == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
l:
	x = 1
	if l2 < x {
		goto n
	}
	k = x
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if ah&4 == 0 {
		goto p
	}
	y = 2
	z = l1 + l2<<(uint(y)%32)
	A = k << (uint(y) % 32)
	l = b + 64 + A
	n = 0
q:
	o = n << 2
	B = *(*int32)(unsafe.Add(a, uint32(l3+16+o)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if C == 0 {
		goto r
	}
	p = l + 4
	D = C
	q = b + 72 + A
s:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if ai == B {
		goto t
	}
	E = 4
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F != 0 {
		p = p + E
		D = F
		q = q + E
		goto s
	}
r:
	aj = m.G1
	ak = Fn3420(m, B, b+64, l, b+76, aj+64695)
	a = m.M
	switch ak + 1 {
	case 0:
		goto b
	default:
	case 2:
		goto u
	}
g:
	I = n + 1
	if I != d {
		n = I
		goto q
	}
v:
	if 0 < l2 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = (1 - l2) & 7
	if K == 0 {
		Q = l2
		goto w
	}
	L = K
	N = l2
x:
	if J == 0 {
		goto h
	}
	O = N + 1
	P = L + -1
	if P != 0 {
		L = P
		N = O
		goto x
	}
	Q = O
w:
	if uint32(l2+6) < 7 {
		goto c
	}
	R = Q + -1
y:
	if J == 0 {
		goto h
	}
	S = R + 8
	if S != 0 {
		R = S
		goto y
	}
c:
	aq = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < U {
		goto z
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = U + 1
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	as = m.G5
	if 1073741823 < X {
		i = as
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	at = m.G5
	if Y != 0 {
		i = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = m.G5
	i = au
e:
	m.G0 = b + 80
	return i
j:
	v = l2
	goto k
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ad = m.G1
	Fn3334(m, ad+64656, 924, ad+2103)
	a = m.M
	i = 0
	goto e
b:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 64695
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 100125
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, g+99579, b+32)
	a = m.M
	goto b
f:
	if l2 < 1 {
		goto A
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = T + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	goto c
n:
	k = l2
	goto o
p:
	al = m.G1
	am = Fn3421(m, l3, b+64, b+72, k, d, al+64695, 1)
	a = m.M
	if am < 0 {
		goto b
	}
	goto v
u:
	s = *(*int32)(unsafe.Add(a, uint32(z+o)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	goto g
t:
	r = *(*int32)(unsafe.Add(a, uint32(z+o)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 64695
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 100125
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, e+99579, b)
	a = m.M
	goto a
}
func Fn3665(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn4022(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn4349(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+89847)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+77076)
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
	m.Env.PyErr_SetString(m, at, ar+89803)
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
	aJ = m.G25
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
	aG = m.G11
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[102])))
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
func Fn4448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Z, b, aa, s, t, y, ab, ac, e, k, ad, ae, af, l, z int32
	var c, f, ag, u, g, ah, A, v, n, ai, aj, ak, B, C, D, w int32
	var E, al, o, h, i, am, an, F, G, H, ao, I, ap, aq, ar, as int32
	var at, p, J, K, L, N, O, j, P, q, Q, R, S, T, U, V int32
	var d, W, X, Y, r int32
	var au int64
	_, _ = af, ak
	x = 0
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	aa = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == x {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 6911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 100125
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+99579, b)
	a = m.M
a:
	Y = m.G1
	Fn4354(m, Y+6904, 36, Y+2151)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
j:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = m.G12
	if am != an {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		j = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
	j = c
k:
	P = *(*int32)(unsafe.Add(a, uint32(f)+92))
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	if q == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	if h == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if i == 0 {
		d = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = j
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		d = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = j
b:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		r = d
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		r = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = d
	goto d
o:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
p:
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
q:
	al = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	o = g
	h = w
	i = al
	goto j
r:
	if e == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)+92))
	u = ag
s:
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if g == 0 {
		goto t
	}
	ah = m.G5
	if g != ah {
		goto o
	}
t:
	A = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if A != 0 {
		u = A
		goto s
	}
	v = 0
	o = v
	h = v
	i = v
	goto j
h:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	c = l
	goto c
i:
	ab = m.G1
	ac = Fn4438(m, l3, l1+l2<<2, b+64, b+76, l2, s, ab+6911)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac < 0 {
		goto r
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 6911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+99579, b+32)
	a = m.M
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto i
n:
	G = m.Env.PyNumber_Long(m, c)
	a = m.M
	if G != 0 {
		j = G
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if H != 0 {
		goto v
	}
	I = 0
w:
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.G26
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = Fn4387(m, I, as, aq)
	a = m.M
	if at == 0 {
		goto x
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+88))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = J
	if p == J {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
y:
	Fn4447(m, f, h, o, i)
	a = m.M
	d = c
	goto b
v:
	ao = *(*int32)(unsafe.Add(a, uint32(H)+4))
	I = ao
	goto w
x:
	Fn4447(m, f, h, o, i)
	a = m.M
	O = m.G1
	Fn4354(m, O+6904, 41, O+2151)
	a = m.M
	d = 0
	goto b
}
func Fn4470(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+89847)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+77076)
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
	m.Env.PyErr_SetString(m, at, ar+89803)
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
	aJ = m.G25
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
	aG = m.G11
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[104])))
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
func Fn4552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, N, b, O, o, p, r, P, Q, g, j, R, S, T, k, s int32
	var d, t, u, U, V, c, v, w, W, X, Y, Z, l, aa, ab, ac int32
	var x, y, z, A, h, B, C, D, ad, ae, f, E, F, i, G, H int32
	var I, e, J, K, L, n int32
	var af int64
	_, _ = T, ac
	q = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 70003
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 100125
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+99579, b)
	a = m.M
b:
	L = m.G1
	Fn4474(m, L+69982, 82, L+858)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
a:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		n = e
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = e
	goto e
c:
	I = m.G1
	Fn4474(m, I+69982, 82, I+858)
	a = m.M
	e = 0
	goto a
o:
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
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto p
	}
	if 1073741823 < h {
		goto i
	}
	B = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
q:
	D = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	if i == 1073741823 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto a
r:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto o
	}
	A = z
	goto h
s:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
t:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, V, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	W = m.G9
	if c == W {
		goto l
	}
	X = m.G10
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G9
	A = base.B2i32(c == Z)
	goto h
f:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	d = k
	goto d
g:
	P = m.G1
	Q = Fn4553(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+70003)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q < 0 {
		goto s
	}
	if l2 != 0 {
		d = g
		goto d
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 70003
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 100125
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+99579, b+32)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
p:
	if 1073741823 < h {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
}
func Fn4558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, N, b, O, o, p, r, P, Q, g, j, R, S, T, k, s int32
	var d, t, u, U, V, c, v, w, W, X, Y, Z, l, aa, ab, ac int32
	var x, y, z, A, h, B, C, D, ad, ae, f, E, F, i, G, H int32
	var I, e, J, K, L, n int32
	var af int64
	_, _ = T, ac
	q = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 100125
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+99579, b)
	a = m.M
b:
	L = m.G1
	Fn4474(m, L+92938, 87, L+858)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
a:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		n = e
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = e
	goto e
c:
	I = m.G1
	Fn4474(m, I+92938, 87, I+858)
	a = m.M
	e = 0
	goto a
o:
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
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto p
	}
	if 1073741823 < h {
		goto i
	}
	B = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
q:
	D = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	if i == 1073741823 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto a
r:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto o
	}
	A = z
	goto h
s:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
t:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, V, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	W = m.G9
	if c == W {
		goto l
	}
	X = m.G10
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G9
	A = base.B2i32(c == Z)
	goto h
f:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	d = k
	goto d
g:
	P = m.G1
	Q = Fn4553(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+93001)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q < 0 {
		goto s
	}
	if l2 != 0 {
		d = g
		goto d
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 93001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 100125
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+99579, b+32)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
p:
	if 1073741823 < h {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
}
func Fn4559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, N, b, O, o, p, r, P, Q, g, j, R, S, T, k, s int32
	var d, t, u, U, V, c, v, w, W, X, Y, Z, l, aa, ab, ac int32
	var x, y, z, A, h, B, C, D, ad, ae, f, E, F, i, G, H int32
	var I, e, J, K, L, n int32
	var af int64
	_, _ = T, ac
	q = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 92508
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 100125
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+99579, b)
	a = m.M
b:
	L = m.G1
	Fn4474(m, L+92457, 92, L+858)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
a:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		n = e
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = e
	goto e
c:
	I = m.G1
	Fn4474(m, I+92457, 92, I+858)
	a = m.M
	e = 0
	goto a
o:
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
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto p
	}
	if 1073741823 < h {
		goto i
	}
	B = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
q:
	D = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	if i == 1073741823 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto a
r:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto o
	}
	A = z
	goto h
s:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
t:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, V, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	W = m.G9
	if c == W {
		goto l
	}
	X = m.G10
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G9
	A = base.B2i32(c == Z)
	goto h
f:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	d = k
	goto d
g:
	P = m.G1
	Q = Fn4553(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+92508)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q < 0 {
		goto s
	}
	if l2 != 0 {
		d = g
		goto d
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 92508
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 100125
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+99579, b+32)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
p:
	if 1073741823 < h {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
}
func Fn4560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, N, b, O, o, p, r, P, Q, g, j, R, S, T, k, s int32
	var d, t, u, U, V, c, v, w, W, X, Y, Z, l, aa, ab, ac int32
	var x, y, z, A, h, B, C, D, ad, ae, f, E, F, i, G, H int32
	var I, e, J, K, L, n int32
	var af int64
	_, _ = T, ac
	q = 0
	N = m.G0
	b = N - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	O = m.G1
	af = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	if l3 == q {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 92405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 100125
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+99579, b)
	a = m.M
b:
	L = m.G1
	Fn4474(m, L+92367, 97, L+858)
	a = m.M
	n = 0
e:
	m.G0 = b + 64
	return n
a:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		n = e
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		n = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = e
	goto e
c:
	I = m.G1
	Fn4474(m, I+92367, 97, I+858)
	a = m.M
	e = 0
	goto a
o:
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
	goto c
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto p
	}
	if 1073741823 < h {
		goto i
	}
	B = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
q:
	D = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	f = m.Env.PyObject_VectorcallMethod(m, ae, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	if i == 1073741823 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = f
	goto a
r:
	z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if z < 0 {
		goto o
	}
	A = z
	goto h
s:
	if g == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
t:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, V, b+56, int32(-2147483647), u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto k
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto c
	}
	W = m.G9
	if c == W {
		goto l
	}
	X = m.G10
	if c == X {
		goto l
	}
	Y = m.G5
	if c != Y {
		goto r
	}
l:
	Z = m.G9
	A = base.B2i32(c == Z)
	goto h
f:
	if l2 != 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		d = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	d = k
	goto d
g:
	P = m.G1
	Q = Fn4553(m, l3, l1+l2<<2, b+56, b+52, l2, o, P+92405)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q < 0 {
		goto s
	}
	if l2 != 0 {
		d = g
		goto d
	}
	if g != 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 92405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 100125
	R = m.G15
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_Format(m, S, j+99579, b+32)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = r + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	goto g
p:
	if 1073741823 < h {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	goto a
}
func Fn4606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, U, b, V, o, p, t, W, X, e, g, Y, Z, aa, h, u int32
	var d, ab, v, ac, w, ad, ae, i, af, ag, ah, x, y, ai, aj, z int32
	var f, ak, al, am, A, B, C, j, q, an, ao, ap, D, E, aq, ar int32
	var c, F, G, H, I, J, as, at, K, L, r, N, O, P, k, Q int32
	var l, R, S, T, n int32
	var au int64
	_, _ = aa, ah
	s = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	V = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 43982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 100125
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, i+99579, b)
	a = m.M
a:
	T = m.G1
	Fn4474(m, T+43907, 522, T+858)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
h:
	if 0 <= z {
		goto m
	}
	k = 529
d:
	Q = m.G1
	Fn4474(m, Q+43907, k, Q+858)
	a = m.M
	l = 0
n:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		n = l
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = l
	goto c
o:
	ai = m.G9
	aj = m.Env.PyObject_SetAttr(m, d, v, ai)
	a = m.M
	z = aj
	goto h
p:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	ab = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[113])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(ac)+76))
	if w == 0 {
		goto o
	}
	ad = m.G9
	ae = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, d, v, ad)
	a = m.M
	z = ae
	goto h
f:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		d = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1
	d = h
	goto b
g:
	W = m.G1
	X = Fn4553(m, l3, l1+l2<<2, b+64, b+60, l2, o, W+43982)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X < 0 {
		goto p
	}
	if l2 != 0 {
		d = e
		goto b
	}
	if e != 0 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 43982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 100125
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, g+99579, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < t {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto g
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		ak = m.G1
		al = m.G6
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		m.Env.PyErr_SetString(m, am, ak+41105)
		a = m.M
		k = 530
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	B = b + 68
	C = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[114])))
	q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[115])))
	if q != an {
		goto s
	}
	D = 24
t:
	E = *(*int32)(unsafe.Add(a, uint32(j+D)))
	if E == 0 {
		goto i
	}
	aq = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, B, -2147483646, 0)
	a = m.M
	c = aq
u:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	H = 530
	if c == 0 {
		k = H
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
v:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, at, b+64, int32(-2147483647), J)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto e
	}
	r = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		O = r
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto e
	}
	O = N
w:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if K != 0 {
		l = K
		goto n
	}
	k = H
	goto d
i:
	ar = m.Env.PyObject_VectorcallDict(m, j, B, int32(-2147483646), int32(0))
	a = m.M
	c = ar
	goto u
s:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+85)))
	if ao&8 == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+28))
	D = ap
	goto t
}
func Fn5367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, v, U, g, w, o, x, p, y, V, W, q, z, r, A int32
	var h, X, Y, Z, aa, ab, B, s, t, C, ac, D, E, u, c, d int32
	var ad, ae, af, ag, F, ah, ai, e, G, H, I, i, J, K, j, L int32
	var N, f, k, aj, ak, al, l, O, P, n, Q, R, S int32
	var am int64
	_, _ = Z, al
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 20997
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+99579, b)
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
	Fn5323(m, S+6084, 13, S+1085)
	a = m.M
e:
	m.G0 = b + 80
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 6190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 20997
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+99579, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G59
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = Fn5316(m, ai, b+60, -2147483648)
	a = m.M
	if e == 0 {
		goto g
	}
	Fn5369(m, e, 0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	I = m.G1
	Fn5323(m, I+6084, 14, I+1085)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac == 0 {
		f = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		f = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	aa = m.G1
	ab = Fn5368(m, l3, w, b+56, b+72, l2, g, aa+6190)
	a = m.M
	if ab < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	V = m.G1
	W = Fn5368(m, l3, w, b+56, b+72, l2, g, V+6190)
	a = m.M
	if W < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto p
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, b, v, U, g, w, o, x, p, y, V, W, q, z, r, A int32
	var h, X, Y, Z, aa, ab, B, s, t, C, ac, D, E, u, c, d int32
	var ad, ae, af, ag, F, ah, ai, e, G, H, I, i, J, K, j, L int32
	var N, f, k, aj, ak, al, l, O, P, n, Q, R, S int32
	var am int64
	_, _ = Z, al
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	am = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 44518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 20997
	X = m.G15
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, h+99579, b)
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
	Fn5323(m, S+44487, 16, S+1085)
	a = m.M
e:
	m.G0 = b + 80
	return 0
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 44518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 20997
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+99579, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G59
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	e = Fn5316(m, ai, b+60, -2147483648)
	a = m.M
	if e == 0 {
		goto g
	}
	Fn5369(m, e, 0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	I = m.G1
	Fn5323(m, I+44487, 17, I+1085)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	B = (2 - l2) & 3
	if B == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	C = B
r:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if ac == 0 {
		f = s
		goto a
	}
	D = s + 1
	E = C + -1
	if E != 0 {
		s = D
		t = t + 4
		C = E
		goto r
	}
	u = D
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if ad == 0 {
		f = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ae != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	aa = m.G1
	ab = Fn5368(m, l3, w, b+56, b+72, l2, g, aa+44518)
	a = m.M
	if ab < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	V = m.G1
	W = Fn5368(m, l3, w, b+56, b+72, l2, g, V+44518)
	a = m.M
	if W < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if af == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ag == 0 {
		goto p
	}
	F = c + 4
	if F != 2 {
		c = F
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn5440(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 44080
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
	ak = Fn5455(m, e)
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
	al = m.G28
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn5444(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[119])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 7935
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 44108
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
	ao = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G27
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
	at = m.G21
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
	au = m.G21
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
	av = m.G21
	c = base.B2i32(d == av)
	goto a
s:
	ad = 7967
	goto t
}
func Fn5455(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	if h != x {
		z = m.G1
		A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
		if h != A {
			C = m.G1
			D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[121])))
			if h != D {
				F = m.G1
				G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
				H = m.Env.PyObject_GetOptionalAttr(m, l0, G, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = 0
					o = Fn5418(m, d, b+8|4, -2147483648, n)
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
				e = Fn5440(m, E, b+8)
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
			B = Fn5440(m, l0, b+4)
			a = m.M
			c = B
		}
	} else {
		y = Fn5440(m, l0, b+4)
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
func Fn5608(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn5895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, W, b, X, p, q, s, Y, Z, d, i, aa, ab, ac, j, t int32
	var c, u, v, w, ad, x, ae, k, af, ag, ah, y, z, ai, A, B int32
	var aj, e, ak, C, al, D, am, an, E, F, G, ao, f, ap, H, aq int32
	var I, ar, as, J, K, L, N, O, P, l, n, Q, R, g, S, h int32
	var T, U, V, o int32
	var at int64
	_, _ = ac, ah
	r = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	X = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	if l3 == r {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 6349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 100125
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+99579, b)
	a = m.M
a:
	V = m.G1
	Fn5784(m, V+6254, 92, V+1243)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
g:
	B = 0
	if B <= A {
		goto m
	}
	g = 93
b:
	S = m.G1
	Fn5784(m, S+6254, g, S+1243)
	a = m.M
	h = B
h:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		o = h
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = h
	goto d
n:
	ai = m.Env.PyObject_SetAttr(m, c, w, v)
	a = m.M
	A = ai
	goto g
o:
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
c:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ad)+76))
	if x == 0 {
		goto n
	}
	ae = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, w, v)
	a = m.M
	A = ae
	goto g
e:
	if l2 != 1 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto c
f:
	Y = m.G1
	Z = Fn5888(m, l3, l1+l2<<2, b+56, b+52, l2, p, Y+6349)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 6349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 100125
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+99579, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto f
m:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G36
	e = Fn5791(m, aj, b+60, -2147483648)
	a = m.M
	if e == 0 {
		g = 94
		goto b
	}
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[126])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(al)+76))
	if D == 0 {
		goto q
	}
	am = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, C, e)
	a = m.M
	E = am
r:
	if 0 <= E {
		goto s
	}
	l = e
	n = 94
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		g = n
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
	goto b
q:
	an = m.Env.PyObject_SetAttr(m, c, C, e)
	a = m.M
	E = an
	goto r
s:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ao = m.G36
	f = Fn5791(m, ao, b+60, -2147483648)
	a = m.M
	if f == 0 {
		g = 95
		goto b
	}
	ap = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[127])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aq)+76))
	if I == 0 {
		goto u
	}
	ar = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, f)
	a = m.M
	J = ar
v:
	if 0 <= J {
		goto w
	}
	l = f
	n = 95
	goto t
u:
	as = m.Env.PyObject_SetAttr(m, c, H, f)
	a = m.M
	J = as
	goto v
w:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	N = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		h = N
		goto h
	}
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(P))) = O + 1
	h = P
	goto h
}
func Fn5898(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn6353(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 44080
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
	ak = Fn6370(m, e)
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
	al = m.G28
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn6357(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[128])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 7935
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 44108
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
	ao = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G27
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
	at = m.G21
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
	au = m.G21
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
	av = m.G21
	c = base.B2i32(d == av)
	goto a
s:
	ad = 7967
	goto t
}
func Fn6370(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[128])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[130])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[131])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn6366(m, d, b+8|4, -2147483648)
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
				e = Fn6353(m, D, b+8)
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
			A = Fn6353(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn6353(m, l0, b+4)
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
func Fn6664(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G26
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 44080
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
	ak = Fn6680(m, e)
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
	al = m.G28
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetNone(m, am)
	a = m.M
o:
	H = 0
	I = 1
	an = Fn6668(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[132])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 7935
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 44108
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
	ao = m.G28
	f = *(*int32)(unsafe.Add(a, uint32(ao)))
	b = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ap = m.G27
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
	at = m.G21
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
	au = m.G21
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
	av = m.G21
	c = base.B2i32(d == av)
	goto a
s:
	ad = 7967
	goto t
}
func Fn6680(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	if h != w {
		y = m.G1
		z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[132])))
		if h != z {
			B = m.G1
			C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[134])))
			if h != C {
				E = m.G1
				F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[135])))
				G = m.Env.PyObject_GetOptionalAttr(m, l0, F, b+8)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if d != 0 {
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
					n = Fn6647(m, d, b+8|4, -2147483648)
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
				e = Fn6664(m, D, b+8)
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
			A = Fn6664(m, l0, b+4)
			a = m.M
			c = A
		}
	} else {
		x = Fn6664(m, l0, b+4)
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
func Fn6822(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn7636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, af, b, l, ag, ah, t, ai, aj, ak, n, u, al, d, am, an int32
	var o, p, v, w, x, y, f, g, z, A, B, h, C, D, E, F int32
	var G, H, I, J, q, K, L, i, N, O, ao, j, P, ap, aq, ar int32
	var as, Q, at, R, au, av, c, S, T, U, aw, ax, k, V, r, W int32
	var X, Y, Z, aa, ab, ac, ay, e, az, ad, aA, ae int32
	_ = ar
	s = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto m
	case 1:
		goto n
	default:
		ae = s
	}
o:
	m.G0 = b + 16
	return ae
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ae = aA
	goto o
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7387(m, l0)
	a = m.M
	goto f
a:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if az == 0 {
		goto b
	}
	Fn7614(m, 0)
	a = m.M
	ad = m.G1
	Fn7374(m, ad+34056, e, ad+1651)
	a = m.M
	goto b
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	j = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	if j != 0 {
		goto p
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 32651
	ap = m.G16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, P+54049, b)
	a = m.M
	e = 284
	goto a
n:
	if l2 != 0 {
		goto g
	}
	e = 283
	goto a
m:
	ah = m.G5
	if l2 == ah {
		goto q
	}
	t = 282
	if l2 == 0 {
		e = t
		goto a
	}
	ai = m.G1
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+54604)
	a = m.M
	e = t
	goto a
q:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		d = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = al
r:
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = m.G23
	if am == an {
		goto s
	}
	f = 0
	g = d
	z = -2147483648
	A = b + 8
t:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	h = Fn7365(m, g, A, z)
	a = m.M
	if f == B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	G = 283
	if h == 0 {
		e = G
		goto a
	}
	H = Fn7613(m, l0, h, b+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if H == 1 {
		goto u
	}
	if H != 0 {
		e = G
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto g
s:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
v:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
w:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto k
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	f = p
	g = o
	z = 1
	A = b + 4
	goto t
u:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
p:
	as = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[136])))
	at = *(*int32)(unsafe.Add(a, uint32(j)+4))
	R = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if R == 0 {
		goto x
	}
	au = m.T0[R].(func(*base.Module, int32, int32) int32)(m, j, Q)
	a = m.M
	c = au
y:
	S = 284
	if c == 0 {
		e = S
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
z:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = m.Env.PyObject_VectorcallMethod(m, ax, b+4, int32(-2147483647), U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto e
	}
	r = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		X = r
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto e
	}
	X = W
A:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	if k == 0 {
		e = S
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		goto b
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ac + 1
	goto b
x:
	av = m.Env.PyObject_GetAttr(m, j, Q)
	a = m.M
	c = av
	goto y
}
func Fn7711(m *base.Module) int32 {
	a := m.M
	var S, b, e, T, U, q, f, V, W, r, s, X, t, u, Y, v int32
	var g, Z, aa, w, h, ab, ac, x, y, ad, z, i, ae, af, A, B int32
	var ag, C, D, ah, E, j, ai, aj, F, d, ak, al, am, G, k, an int32
	var H, I, ao, J, l, ap, aq, K, c, ar, as, at, au, L, n, av int32
	var aw, N, ax, ay, O, o, P, p, az, Q, R int32
	var aA, aB, aC, aD int64
	S = m.G0
	b = S - 16
	m.G0 = b
	e = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[147]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[158]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160]))) = E
	if E == 0 {
		goto a
	}
	j = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	G = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))) = G
	if G == 0 {
		goto a
	}
	k = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	aA = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[168]))) = J
	if J == 0 {
		goto a
	}
	l = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171]))) = K
	if K == 0 {
		goto a
	}
	c = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	L = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = L
	if L == 0 {
		goto a
	}
	n = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176]))) = N
	if N == 0 {
		goto a
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = m.G1
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[177]))) = O
	if O == 0 {
		goto a
	}
	o = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	P = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180]))) = P
	if P == 0 {
		goto a
	}
	p = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	aD = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	Q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183]))) = Q
	if Q != 0 {
		R = 0
		goto b
	}
a:
	R = -1
b:
	m.G0 = b + 16
	return R
}
func Fn7981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, b, x, Y, g, y, o, z, p, A, q, Z, aa, r, B, s int32
	var C, h, ab, ac, ad, t, ae, af, D, u, v, E, ag, F, G, w int32
	var c, d, ah, ai, aj, ak, H, al, am, I, e, J, K, L, N, i int32
	var O, P, j, Q, R, f, k, an, ao, ap, l, S, T, n, U, V int32
	var W int32
	var aq int64
	_, _ = ad, ap
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto i
	}
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 19685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 20997
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, h+99579, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	W = m.G1
	Fn7746(m, W+19625, 191, W+2212)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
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
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 19685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 20997
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+99579, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	al = m.G59
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	I = 0
	e = Fn7744(m, am, b+60, -2147483648, I)
	a = m.M
	if e == I {
		goto g
	}
	J = 0
	Fn7781(m, e, J, J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	N = m.G1
	Fn7746(m, N+19625, 192, N+2212)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto q
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
r:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if ag == 0 {
		f = u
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
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah == 0 {
		f = c
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	t = 0
	ae = m.G1
	af = Fn7943(m, l3, y, b+56, t, b+72, l2, g, ae+19685, t)
	a = m.M
	if af < t {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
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
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	q = 0
	Z = m.G1
	aa = Fn7943(m, l3, y, b+56, q, b+72, l2, g, Z+19685, q)
	a = m.M
	if aa < q {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	aj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aj == 0 {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ak == 0 {
		goto p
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
func Fn8620(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn8741(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+89847)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+77076)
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
	m.Env.PyErr_SetString(m, at, ar+89803)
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
	aJ = m.G25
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
	aG = m.G11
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[186])))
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
func Fn8888(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn9066(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn9081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, c, u, ak, o, al, h, v, w, am, an, ao, x, d, ap, y int32
	var aq, z, ar, as, b, n, A, B, at, p, au, i, C, D, av, aw int32
	var ax, E, e, ay, az, q, r, F, G, H, I, j, f, J, K, L int32
	var k, N, O, P, Q, aA, aB, s, t, R, S, T, U, V, l, g int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	aj = m.G0
	c = aj - 16
	m.G0 = c
	u = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[187])))
	o = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[188])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ak, o, al)
	a = m.M
	if h == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	d = h
e:
	ap = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[189])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if z == 0 {
		goto n
	}
	ar = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = ar
o:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto p
	}
	if 1073741823 < n {
		goto f
	}
	A = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[187])))
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[190])))
	au = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, at, p, au)
	a = m.M
	if i == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		e = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	e = i
g:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = m.G23
	if ay == az {
		goto r
	}
	j = e
	f = 0
	J = c + 12
	K = -2147483648
s:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	k = Fn8911(m, j, J, K)
	a = m.M
	if f == L {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if k == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = m.G23
	if aA == aB {
		goto t
	}
	V = c + 12
	l = b
	g = 0
	W = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	X = Fn8911(m, l, V, W)
	a = m.M
	if g == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto i
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if X == 0 {
		goto a
	}
	ai = X
v:
	m.G0 = c + 16
	return ai
a:
	ah = m.G1
	Fn8917(m, ah+65668, 370, ah+2374)
	a = m.M
	ai = 0
	goto v
m:
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w == 0 {
		goto w
	}
	am = m.G18
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, w, an)
	a = m.M
	if ao == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	x = Fn8930(m, o)
	a = m.M
	if x == 0 {
		goto a
	}
	d = x
	goto e
n:
	as = m.Env.PyObject_GetAttr(m, d, y)
	a = m.M
	b = as
	goto o
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
p:
	if 1073741823 < n {
		goto a
	}
	ae = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
q:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto x
	}
	av = m.G18
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_GivenExceptionMatches(m, D, aw)
	a = m.M
	if ax == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
x:
	E = Fn8930(m, p)
	a = m.M
	if E == 0 {
		goto c
	}
	e = E
	goto g
r:
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	j = q
	f = r
	J = c + 8
	K = 1
	goto s
t:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
A:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = S + 1
B:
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
	V = c + 8
	l = s
	g = t
	W = 2
	goto u
}
func Fn9117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, Z, b, aa, s, t, B, ab, ac, f, i, ad, ae, af, j, C int32
	var d, ag, D, ah, E, ai, k, aj, ak, al, F, G, am, e, u, H int32
	var an, I, ao, J, ap, aq, c, K, L, ar, as, at, au, N, O, P int32
	var Q, R, v, av, aw, ax, ay, g, h, S, T, l, U, V, n, o int32
	var p, W, w, az, x, y, q, X, r, Y, z int32
	var aA int64
	_, _ = af, al
	A = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	aa = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == A {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 84951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 100125
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+99579, b)
	a = m.M
a:
	Y = m.G1
	Fn8917(m, Y+84895, 813, Y+2374)
	a = m.M
	z = 0
h:
	m.G0 = b + 64
	return z
i:
	u = 814
	if e != 0 {
		goto o
	}
	H = 0
	n = H
	o = H
	p = u
b:
	Fn8892(m, n)
	a = m.M
	Fn8892(m, o)
	a = m.M
	W = m.G1
	Fn8917(m, W+84895, p, W+2374)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w == 0 {
		z = 0
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	x = w
	y = az
	q = 0
p:
	if 1073741823 < y {
		r = q
		goto c
	}
	X = y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	if X != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = q
c:
	z = r
	goto h
q:
	am = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = am
	goto i
r:
	if f == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
d:
	ag = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[192])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if E == 0 {
		goto q
	}
	ai = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ai
	goto i
f:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	d = j
	goto d
g:
	ab = m.G1
	ac = Fn9042(m, l3, l1+l2<<2, b+56, b+52, l2, s, ab+84951)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < 0 {
		goto r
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 84951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 100125
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, i+99579, b+32)
	a = m.M
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto g
o:
	an = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[193])))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if J == 0 {
		goto u
	}
	ap = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	c = ap
v:
	if c != 0 {
		goto w
	}
	n = e
	o = 0
	p = u
	goto b
u:
	aq = m.Env.PyObject_GetAttr(m, e, I)
	a = m.M
	c = aq
	goto v
w:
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
	ar = m.G9
	if c == ar {
		goto k
	}
	as = m.G10
	if c == as {
		goto k
	}
	at = m.G5
	if c != at {
		goto x
	}
k:
	au = m.G9
	P = base.B2i32(c == au)
y:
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
	if P == 0 {
		goto z
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	ax = m.G26
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = Fn8911(m, ay, b+60, -2147483647)
	a = m.M
	if g == v {
		l = v
		goto e
	}
	h = 0
	Fn8961(m, g, h, h)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		l = h
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = h
e:
	n = 0
	o = l
	p = 815
	goto b
x:
	N = 0
	O = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if O < N {
		n = N
		o = c
		p = u
		goto b
	}
	P = O
	goto y
z:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		r = d
		goto c
	}
	V = U + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	x = d
	y = V
	q = d
	goto p
}
func Fn9302(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn9446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, b, y, am, o, an, h, z, ao, A, B, ap, aq, ar, p, as int32
	var i, q, C, at, au, D, av, r, aw, j, E, F, ax, ay, az, G int32
	var c, aA, aB, s, t, H, I, J, K, k, L, N, e, O, P, Q int32
	var R, S, T, U, aC, u, aD, l, V, W, aE, aF, aG, X, d, aH int32
	var aI, v, w, Y, Z, aa, ab, n, ac, ad, f, ae, af, ag, ah, ai int32
	var aj, g, ak, x int32
	al = m.G0
	b = al - 16
	m.G0 = b
	y = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[195])))
	o = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[196])))
	an = *(*int32)(unsafe.Add(a, uint32(o)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, am, o, an)
	a = m.M
	if h == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z < 1073741824 {
		goto s
	}
	ao = m.G5
	if h == ao {
		goto b
	}
e:
	U = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[195])))
	u = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[196])))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aC, u, aD)
	a = m.M
	if l == 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		d = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
	d = l
f:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = m.G23
	if aH == aI {
		goto u
	}
	n = d
	ac = b + 12
	ad = -2147483648
	f = 0
v:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	af = Fn9355(m, n, ac, ad)
	a = m.M
	if f == ae {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if af != 0 {
		x = af
		goto h
	}
i:
	g = 138
a:
	ak = m.G1
	Fn9343(m, ak+42545, g, ak+2269)
	a = m.M
	x = 0
h:
	m.G0 = b + 16
	return x
b:
	D = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[195])))
	r = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[197])))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, av, r, aw)
	a = m.M
	if j == 0 {
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	c = j
j:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = m.G23
	if aA == aB {
		goto x
	}
	k = c
	L = b + 12
	N = -2147483648
	e = 0
y:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	P = Fn9355(m, k, L, N)
	a = m.M
	if e == O {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if P != 0 {
		x = P
		goto h
	}
	g = 137
	goto a
l:
	if 1073741823 < q {
		goto m
	}
	C = q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	at = m.G5
	if i != at {
		goto e
	}
	goto b
r:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto n
	}
	ap = m.G18
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, B, aq)
	a = m.M
	if ar != 0 {
		goto z
	}
	g = 136
	goto a
s:
	A = z + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	i = h
	q = A
	goto l
n:
	p = Fn9362(m, o)
	a = m.M
	if p != 0 {
		goto A
	}
	g = 136
	goto a
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
A:
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	i = p
	q = as
	goto l
m:
	au = m.G5
	if i != au {
		goto e
	}
	goto b
w:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto o
	}
	ax = m.G18
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, F, ay)
	a = m.M
	if az != 0 {
		goto B
	}
	g = 137
	goto a
o:
	G = Fn9362(m, r)
	a = m.M
	if G != 0 {
		c = G
		goto j
	}
	g = 137
	goto a
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
x:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
C:
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
D:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto p
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	k = s
	L = b + 8
	N = 1
	e = t
	goto y
t:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto E
	}
	aE = m.G18
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, W, aF)
	a = m.M
	if aG == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	X = Fn9362(m, u)
	a = m.M
	if X == 0 {
		goto i
	}
	d = X
	goto f
u:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
F:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
G:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	n = v
	ac = b + 8
	ad = 1
	f = w
	goto v
}
func Fn9459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, X, b, Y, n, o, s, p, Z, aa, e, g, ab, ac, ad, h int32
	var t, c, ae, u, af, v, ag, i, ah, ai, aj, w, x, ak, d, y int32
	var z, A, al, am, j, B, q, C, D, E, F, G, an, H, ao, I int32
	var ap, aq, ar, as, J, K, L, N, at, O, au, av, P, Q, R, S int32
	var k, T, f, U, V, W, l int32
	var aw int64
	_, _ = ad, aj
	r = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	Y = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	if l3 == r {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 8084
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 100125
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, i+99579, b)
	a = m.M
a:
	W = m.G1
	Fn9343(m, W+8067, 170, W+2269)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
h:
	y = 171
	if d == 0 {
		k = y
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
m:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	j = m.Env.PyObject_VectorcallMethod(m, am, b+56, int32(-2147483647), A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto e
	}
	q = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		D = q
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto e
	}
	D = C
n:
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if j == 0 {
		k = y
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	an = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[201])))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ao)+76))
	if I == 0 {
		goto o
	}
	ap = m.G5
	aq = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, ap)
	a = m.M
	J = aq
p:
	if 0 <= J {
		goto q
	}
	k = 172
d:
	T = m.G1
	Fn9343(m, T+8067, k, T+2269)
	a = m.M
	f = 0
j:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		l = f
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto c
r:
	ak = m.Env.PyObject_GetAttr(m, c, u)
	a = m.M
	d = ak
	goto h
s:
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
b:
	ae = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[199])))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(af)+72))
	if v == 0 {
		goto r
	}
	ag = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	d = ag
	goto h
f:
	if l2 != 1 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
	c = h
	goto b
g:
	p = 0
	Z = m.G1
	aa = Fn9435(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, Z+8084, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < p {
		goto s
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 8084
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 100125
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, g+99579, b+32)
	a = m.M
	goto a
k:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
o:
	ar = m.G5
	as = m.Env.PyObject_SetAttr(m, c, H, ar)
	a = m.M
	J = as
	goto p
q:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[202])))
	N = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[203])))
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(at)+76))
	if O == 0 {
		goto u
	}
	au = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, L)
	a = m.M
	P = au
v:
	if 0 <= P {
		goto w
	}
	k = 173
	goto d
u:
	av = m.Env.PyObject_SetAttr(m, c, N, L)
	a = m.M
	P = av
	goto v
w:
	Q = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		f = Q
		goto j
	}
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(S))) = R + 1
	f = S
	goto j
}
func Fn9558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, Z, b, aa, r, s, z, t, ab, ac, d, k, ad, ae, af, l int32
	var A, u, B, ag, v, ah, h, C, n, ai, aj, ak, D, E, F, al int32
	var am, an, G, c, ao, ap, w, x, H, I, J, K, L, g, i, N int32
	var O, e, P, Q, R, S, o, p, T, U, V, f, q, W, X, Y int32
	var j int32
	var aq int64
	_, _ = af, ak
	y = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	aa = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == y {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 55047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 100125
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+99579, b)
	a = m.M
a:
	Y = m.G1
	Fn9343(m, Y+55037, 991, Y+2269)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		j = f
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		j = f
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = f
	goto c
b:
	V = m.G1
	Fn9343(m, V+55037, 992, V+2269)
	a = m.M
	f = 0
	goto d
e:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = m.G23
	if ao == ap {
		goto n
	}
	L = b + 60
	g = 0
	i = c
	N = -2147483648
o:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = Fn9355(m, i, L, N)
	a = m.M
	if g == O {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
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
	if e == 0 {
		goto b
	}
	o = m.Env.PyNumber_Remainder(m, u, e)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto p
	}
	if 1073741823 < p {
		f = o
		goto d
	}
	T = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		f = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = o
	goto d
q:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto r
	}
	al = m.G18
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, F, am)
	a = m.M
	if an == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
r:
	G = Fn9362(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
s:
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	B = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[195])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[205])))
	ah = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ag, v, ah)
	a = m.M
	if h == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		c = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	c = h
	goto e
h:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	u = l
	goto g
i:
	t = 0
	ab = m.G1
	ac = Fn9435(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ab+55047, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < t {
		goto s
	}
	if l2 != 0 {
		u = d
		goto g
	}
	if d != 0 {
		u = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 55047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+99579, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
v:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
w:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	L = b + 56
	g = x
	i = w
	N = 1
	goto o
p:
	if 1073741823 < p {
		goto b
	}
	U = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
}
func Fn9580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, W, b, X, p, q, z, r, Y, Z, e, j, aa, ab, ac, k int32
	var A, d, s, ad, ae, c, B, l, af, ag, ah, C, D, t, E, u int32
	var ai, aj, v, ak, al, f, F, am, an, n, G, H, I, J, K, L int32
	var ao, N, ap, O, aq, ar, w, x, P, h, Q, o, R, S, g, T int32
	var U, V, i int32
	var as int64
	_, _ = ac, ah
	y = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	X = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == y {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 35761
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 100125
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+99579, b)
	a = m.M
a:
	V = m.G1
	Fn9343(m, V+35744, 1350, V+2269)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	if d == 0 {
		i = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		i = g
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		u = t
		goto n
	}
	E = t + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	u = E
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ai = m.G48
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	v = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[209])))
	if f == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
p:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[210])))
	n = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483645), f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if n != 0 {
		goto q
	}
	h = 1357
d:
	Q = m.G1
	Fn9343(m, Q+35744, h, Q+2269)
	a = m.M
	o = 0
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		g = o
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		g = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = o
	goto c
s:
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
	s = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[206])))
	c = Fn9339(m, ae, s, s)
	a = m.M
	if c != 0 {
		goto m
	}
	B = m.G1
	Fn9343(m, B+35744, 1356, B+2269)
	a = m.M
	g = s
	goto c
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	d = k
	goto e
g:
	r = 0
	Y = m.G1
	Z = Fn9435(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, Y+35761, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z < r {
		goto s
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 35761
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 100125
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+99579, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto g
o:
	x = 1357
	if 1073741823 < u {
		h = x
		goto d
	}
	P = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		h = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = x
	goto d
q:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	ao = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[211])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if O == 0 {
		goto u
	}
	aq = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	w = aq
v:
	if w != 0 {
		o = w
		goto r
	}
	h = 1359
	goto d
u:
	ar = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	w = ar
	goto v
}
func Fn9582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, W, b, X, p, q, z, r, Y, Z, e, j, aa, ab, ac, k int32
	var A, d, s, ad, ae, c, B, l, af, ag, ah, C, D, t, E, u int32
	var ai, aj, v, ak, al, f, F, am, an, n, G, H, I, J, K, L int32
	var ao, N, ap, O, aq, ar, w, x, P, h, Q, o, R, S, g, T int32
	var U, V, i int32
	var as int64
	_, _ = ac, ah
	y = 0
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	X = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == y {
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 56285
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 100125
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+99579, b)
	a = m.M
a:
	V = m.G1
	Fn9343(m, V+56268, 1372, V+2269)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	if d == 0 {
		i = g
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		i = g
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = g
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		u = t
		goto n
	}
	E = t + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	u = E
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ai = m.G48
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	v = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[209])))
	if f == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
p:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[210])))
	n = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483645), f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if n != 0 {
		goto q
	}
	h = 1379
d:
	Q = m.G1
	Fn9343(m, Q+56268, h, Q+2269)
	a = m.M
	o = 0
r:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		g = o
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		g = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = o
	goto c
s:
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
	s = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[206])))
	c = Fn9339(m, ae, s, s)
	a = m.M
	if c != 0 {
		goto m
	}
	B = m.G1
	Fn9343(m, B+56268, 1378, B+2269)
	a = m.M
	g = s
	goto c
f:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	d = k
	goto e
g:
	r = 0
	Y = m.G1
	Z = Fn9435(m, l3, l1+l2<<2, b+64, r, b+60, l2, p, Y+56285, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z < r {
		goto s
	}
	if l2 != 0 {
		d = e
		goto e
	}
	if e != 0 {
		d = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 56285
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 100125
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+99579, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	goto g
o:
	x = 1379
	if 1073741823 < u {
		h = x
		goto d
	}
	P = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		h = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = x
	goto d
q:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	ao = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[213])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if O == 0 {
		goto u
	}
	aq = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	w = aq
v:
	if w != 0 {
		o = w
		goto r
	}
	h = 1381
	goto d
u:
	ar = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	w = ar
	goto v
}
func Fn10134(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn10184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G34
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G34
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
	af = m.G12
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G12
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
	Y = m.G12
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
	aa = m.G9
	if c == aa {
		goto e
	}
	ab = m.G10
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G9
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
	aq = m.G14
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G14
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G34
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
	al = m.G9
	if d == al {
		goto f
	}
	am = m.G10
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G9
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
	au = m.G13
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G13
	if S != av {
		goto F
	}
	aw = Fn10190(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G36
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G36
	if T != aA {
		goto G
	}
	aB = Fn10192(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G36
	if S != ax {
		goto c
	}
	ay = Fn10191(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G13
	if T != aC {
		goto c
	}
	aD = Fn10193(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G9
	if e == aE {
		goto g
	}
	aF = m.G10
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G9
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
func Fn10385(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn10479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var as, l, c, at, au, u, av, aw, ax, g, G, ay, az, aA, H, n int32
	var aB, aC, I, J, v, o, aD, K, p, w, L, N, aE, h, x, f int32
	var aF, O, aG, y, P, z, Q, R, A, B, S, j, C, T, U, aH int32
	var aI, aJ, V, W, i, X, q, Y, Z, aK, aa, D, aL, ab, aM, aN int32
	var b, aO, ac, aP, ad, aQ, aR, ae, aS, aT, aU, aV, af, ag, ah, ai int32
	var aj, r, ak, al, k, am, an, ao, ap, aq, E, d, e, s, aW, ar int32
	var t, F int32
	_ = aA
	as = m.G0
	l = as - 16
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch at {
	case 0:
		goto p
	case 1:
		goto q
	default:
		F = 0
	}
h:
	m.G0 = l + 16
	return F
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10294(m, l0)
	a = m.M
	F = t
	goto h
a:
	Fn10253(m, e)
	a = m.M
	Fn10253(m, d)
	a = m.M
	s = 0
	Fn10253(m, s)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aW == s {
		t = s
		goto b
	}
	ar = m.G1
	Fn10480(m)
	a = m.M
	Fn10278(m, ar+25400, 526, ar+2424)
	a = m.M
	t = s
	goto b
d:
	d = E
	e = 0
	goto a
c:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		t = ao
		goto b
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	t = aq
	goto b
r:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = j
	goto c
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	if q == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	aK = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[214])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if ab == 0 {
		goto s
	}
	aM = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, D, aa)
	a = m.M
	b = aM
t:
	if b != 0 {
		goto u
	}
	d = 0
	e = i
	goto a
k:
	T = m.T0[C].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if T != 0 {
		V = S
		W = T
		i = j
		X = C
		goto j
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		k = j
		goto c
	}
	aH = m.G27
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = Fn10305(m, U, aI)
	a = m.M
	if aJ != 0 {
		goto r
	}
	d = 0
	e = j
	goto a
f:
	aF = m.G31
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if x != aF {
		goto v
	}
	if O <= h {
		k = f
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = *(*int32)(unsafe.Add(a, uint32(aG+h<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if P < 1073741824 {
		R = P
		A = y
		goto l
	}
	B = y
m:
	V = h + 1
	W = B
	i = f
	X = 0
	goto j
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	if l2 == w {
		d = w
		e = p
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if N != 0 {
		S = L
		j = p
		C = N
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = L
	x = aE
	f = p
	goto f
p:
	au = m.G5
	if l2 == au {
		goto w
	}
	u = 0
	if l2 == u {
		E = u
		goto d
	}
	av = m.G1
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+25810)
	a = m.M
	E = u
	goto d
w:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 0 {
		G = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = G + 93017
		ay = m.G39
		az = *(*int32)(unsafe.Add(a, uint32(ay)))
		aA = m.Env.PyErr_Format(m, az, G+7102, l)
		a = m.M
		H = 0
		d = H
		e = H
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = m.G31
	if n == aB {
		goto x
	}
	aC = m.G32
	if n != aC {
		goto y
	}
x:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		h = I
		x = n
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	h = I
	x = n
	f = g
	goto f
y:
	v = 0
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if o == v {
		E = v
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aD)+112))
	if K == 0 {
		d = v
		e = o
		goto a
	}
	S = -1
	j = o
	C = K
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
	B = A
	goto m
v:
	if O <= h {
		k = f
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+h<<2+16)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		B = z
		goto m
	}
	R = Q
	A = z
	goto l
s:
	aN = m.Env.PyObject_GetAttr(m, D, aa)
	a = m.M
	b = aN
	goto t
u:
	aO = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[215])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aP)+64))
	if ad == 0 {
		goto z
	}
	aQ = m.G1
	aR = m.Env.Py_EnterRecursiveCall(m, aQ+10430)
	a = m.M
	if aR != 0 {
		d = b
		e = i
		goto a
	}
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, b, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		ah = ae
		goto n
	}
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS != 0 {
		d = b
		e = i
		goto a
	}
	aT = m.G1
	aU = m.G19
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+41256)
	a = m.M
	d = b
	e = i
	goto a
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	F = ah
	goto h
z:
	af = 0
	ag = m.Env.PyObject_Call(m, b, ac, af)
	a = m.M
	if ag == af {
		d = b
		e = i
		goto a
	}
	ah = ag
	goto n
}
func Fn11392(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
func Fn11700(m *base.Module) int32 {
	a := m.M
	var D, b, p, d, i, E, F, G, H, I, q, j, J, K, L, N int32
	var O, r, h, P, Q, R, S, T, U, s, e, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, t, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, u, aq, ar, as, at, l, au, av, aw, ax, v, g, ay, az int32
	var aA, aB, aC, aD, aE, aF, w, f, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, x, y, z, n, A, o, B, C, k int32
	var aP, aQ int64
	D = m.G0
	b = D - 128
	m.G0 = b
	p = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		k = p
		goto b
	}
	i = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	q = Fn11714(m, b+28, b+32, G, H, I, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221]))) = q
	if q == 0 {
		goto a
	}
	j = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	r = Fn11714(m, b+24, b+32, L, N, O, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225]))) = r
	if r == 0 {
		goto a
	}
	h = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[229])))
	s = Fn11714(m, b+20, b+32, S, T, U, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[230]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	t = Fn11714(m, b+16, b+32, ac, ad, ae, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))) = t
	if t == 0 {
		goto a
	}
	c = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	aP = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aP
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = base.I64_rotl(aQ, int64(32))
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	v = Fn11714(m, b+12, b+32, au, av, aw, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	w = Fn11714(m, b+8, b+32, aD, aE, aF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
	x = Fn11714(m, b+4, b+32, aM, aN, aO, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[277]))) = x
	if x == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		k = 0
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	n = 0
	if z == n {
		C = n
		goto c
	}
	k = n
b:
	m.G0 = b + 128
	return k
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = C
	goto b
a:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		k = p
		goto b
	}
	o = -1
	B = A + o
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		k = o
		goto b
	}
	C = o
	goto c
}
func Fn11817(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = m.G34
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G34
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
	ak = m.G12
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G12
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
	R = m.G12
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
	W = m.G34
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
	Y = m.G35
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G35
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G35
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G35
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
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+99970, c)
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
	aw = m.G35
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G35
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G35
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G35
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
	aF = m.G15
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+99970, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G34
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
	aq = m.G12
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
