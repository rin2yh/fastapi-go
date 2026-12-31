//go:build !arm64 && !amd64

package p122

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p121"
	"unsafe"
)

func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 10263
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106951
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106331, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+10223, 250, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+10223, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 253
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 252
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+10263, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 10263
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106951
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106331, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 252
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 254
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 252
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 60629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106951
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106331, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+60489, 266, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+60489, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 269
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 268
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+60629, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 60629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106951
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106331, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 268
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 270
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 268
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aF, b, aG, B, C, Q, D, aH, aI, o, u, aJ, aK, aL, v int32
	var R, l, E, e, S, aM, aN, T, w, aO, aP, aQ, U, V, W, X int32
	var x, aR, Y, F, d, y, h, f, aS, aT, Z, aU, G, aa, H, ab int32
	var I, ac, J, ad, ae, aV, aW, aX, af, ag, ah, ai, aj, z, c, ak int32
	var al, aY, am, aZ, an, a0, a1, g, K, a2, r, a3, a4, L, a5, a6 int32
	var a7, i, a8, a9, ba, bb, bc, N, ao, ap, bd, s, aq, ar, be, O int32
	var as, bf, bg, p, q, at, au, j, k, av, aw, ax, ay, az, aA, aB int32
	var n, A, aC, aD, aE, t int32
	var bh int64
	_, _ = aL, aQ
	P = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	aG = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == P {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 23834
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106951
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+106331, b)
	a = m.M
a:
	aE = m.G1
	Fn780(m, aE+23611, 359, aE+2244)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = n
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		t = n
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		t = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = n
	goto f
d:
	aB = m.G1
	Fn780(m, aB+23611, 361, aB+2244)
	a = m.M
	n = E
	goto c
b:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if j == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
k:
	h = F
	f = 0
l:
	if y != 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G11
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS != aT {
		goto B
	}
	if Z <= h {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aU+h<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if aa < 1073741824 {
		I = G
		ac = aa
		goto r
	}
	J = G
s:
	z = h + 1
	c = J
C:
	if f == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aY = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[1])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if an == 0 {
		goto D
	}
	a0 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = a0
E:
	K = 0
	if g == K {
		p = c
		q = K
		goto e
	}
	a2 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	a3 = m.G5
	if r != a3 {
		goto F
	}
	a4 = m.G5
	if g != a4 {
		goto h
	}
	s = 1
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if s == 0 {
		h = z
		f = c
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be <= O {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O + 1
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bf+O<<2))) = c
	h = z
	f = c
	goto l
I:
	X = 0
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto J
	}
	j = 0
	k = X
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	W = 0
	F = W
	d = l
	y = W
	goto k
L:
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
n:
	E = 0
	e = m.Env.PyList_New(m, E)
	a = m.M
	if e == E {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = m.G11
	if S == aM {
		goto M
	}
	aN = m.G13
	if S != aN {
		goto I
	}
M:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T <= 1073741823 {
		goto K
	}
	F = 0
	d = l
	y = 0
	goto k
o:
	if l2 != 1 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	l = v
	goto n
p:
	D = 0
	aH = m.G1
	aI = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+23834, D)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI < D {
		goto L
	}
	if l2 != 0 {
		l = o
		goto n
	}
	if o != 0 {
		l = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 23834
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106951
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+106331, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto p
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if Y == 0 {
		j = x
		k = X
		goto b
	}
	F = -1
	d = x
	y = Y
	goto k
e:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		j = d
		k = q
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		j = d
		k = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = d
	k = q
	goto b
u:
	p = c
	q = K
	goto e
P:
	aj = 0
	if f != 0 {
		p = f
		q = aj
		goto e
	}
	j = d
	k = aj
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if f != 0 {
		goto Q
	}
	n = e
	goto c
A:
	ad = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ad != 0 {
		z = h
		c = ad
		goto C
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto g
	}
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn804(m, ae, aW)
	a = m.M
	if aX == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	J = I
	goto s
B:
	if Z <= h {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		J = H
		goto s
	}
	I = H
	ac = ab
	goto r
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ah <= 1073741823) {
		n = e
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = e
	goto c
D:
	a1 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = a1
	goto E
R:
	bd = m.Env.PyUnicode_Equal(m, g, r)
	a = m.M
	s = base.B2i32(bd != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, g, r, int32(2))
	a = m.M
	if i != 0 {
		goto S
	}
	p = c
	q = g
	goto e
F:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G25
	if L == a5 {
		goto h
	}
	a6 = m.G27
	if L != a6 {
		goto T
	}
	if g != r {
		goto h
	}
	s = 1
	goto i
T:
	a7 = m.G33
	if L != a7 {
		goto h
	}
	if g != r {
		goto R
	}
	s = 1
	goto i
S:
	a8 = m.G26
	if i == a8 {
		goto w
	}
	a9 = m.G14
	if i == a9 {
		goto w
	}
	ba = m.G5
	if i != ba {
		goto U
	}
w:
	bb = m.G26
	N = base.B2i32(i == bb)
V:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if 0 <= N {
		s = N
		goto i
	}
	p = c
	q = g
	goto e
U:
	bc = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	N = bc
	goto V
G:
	bg = m.Env.PyList_Append(m, e, c)
	a = m.M
	if bg == 0 {
		h = z
		f = c
		goto l
	}
	goto u
	goto u
}
func Fn996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 8958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106951
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106331, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+8874, 439, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+8874, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 442
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 441
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+8958, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 8958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106951
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106331, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 441
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[5])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 443
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 441
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 50344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106951
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106331, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+50175, 445, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+50175, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 448
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 447
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+50344, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 50344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106951
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106331, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 447
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[7])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 449
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 447
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[6])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 62448
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106951
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106331, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+62411, 451, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+62411, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 454
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 453
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+62448, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 62448
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106951
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106331, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 453
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[8])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 455
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 453
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[9])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aM, b, aN, B, C, P, D, aO, aP, h, w, aQ, aR, aS, x int32
	var Q, i, R, aT, aU, S, T, y, aV, aW, aX, U, V, z, aY, W int32
	var X, Y, Z, c, E, j, k, aZ, a0, aa, a1, F, ab, G, ac, H int32
	var ad, I, ae, af, a2, a3, a4, ag, ah, ai, aj, ak, al, am, d, an int32
	var ao, a5, ap, a6, aq, a7, a8, e, ar, as, a9, q, ba, bb, J, bc int32
	var bd, be, f, bf, bg, bh, bi, bj, K, at, au, bk, r, av, aw, bl int32
	var ax, bm, ay, bn, bo, s, az, aA, l, t, u, g, aB, aC, aD, aE int32
	var aF, aG, aH, L, N, o, p, aI, aJ, n, A, aK, aL, v int32
	var bp int64
	_, _ = aS, aX
	O = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aN = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == O {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 46353
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 106951
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, y+106331, b)
	a = m.M
a:
	Y = m.G1
	Fn780(m, Y+46258, 672, Y+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		v = n
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		v = n
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = n
	goto c
e:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		n = p
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		n = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	n = p
	goto d
n:
	if L == 0 {
		n = N
		goto d
	}
	o = L
	p = N
	goto e
o:
	aH = m.G1
	Fn780(m, aH+46258, aG, aH+2244)
	a = m.M
	L = aF
	N = 0
	goto n
b:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto i
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aF = t
	aG = u
	goto o
q:
	j = Z
	k = 0
A:
	if E != 0 {
		goto B
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aZ != a0 {
		goto C
	}
	if aa <= j {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(a1+j<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab < 1073741824 {
		H = F
		ad = ab
		goto r
	}
	I = F
s:
	am = j + 1
	d = I
D:
	if k == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	a5 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[1])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if aq == 0 {
		goto E
	}
	a7 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	e = a7
F:
	ar = 0
	as = 675
	if e != 0 {
		goto G
	}
	l = c
	t = d
	u = as
	g = ar
	goto b
H:
	z = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if z != 0 {
		goto I
	}
	aF = 0
	aG = 674
	goto o
J:
	if h == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aT = m.G11
	if R == aT {
		goto K
	}
	aU = m.G13
	if R != aU {
		goto H
	}
K:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		T = 0
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	T = 0
L:
	Z = 0
	c = i
	E = T
	goto q
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	i = x
	goto k
m:
	D = 0
	aO = m.G1
	aP = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aO+46353, D)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aP < D {
		goto J
	}
	if l2 != 0 {
		i = h
		goto k
	}
	if h != 0 {
		i = h
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 46353
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106951
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+106331, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
I:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	if W != 0 {
		Z = -1
		c = z
		E = W
		goto q
	}
	X = 0
	l = z
	t = X
	u = 674
	g = X
	goto b
t:
	l = c
	t = d
	u = as
	g = e
	goto b
O:
	bl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[2])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ay == 0 {
		goto P
	}
	bn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	s = bn
Q:
	if s != 0 {
		goto R
	}
	l = c
	t = d
	u = 676
	g = ar
	goto b
f:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		al = ai
		goto S
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	al = ak
S:
	L = k
	N = al
	goto n
B:
	ae = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ae != 0 {
		am = j
		d = ae
		goto D
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto f
	}
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = Fn804(m, af, a3)
	a = m.M
	if a4 != 0 {
		goto T
	}
	l = c
	t = k
	u = 674
	g = 0
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
	I = H
	goto s
C:
	if aa <= j {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		I = G
		goto s
	}
	H = G
	ad = ac
	goto r
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
E:
	a8 = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	e = a8
	goto F
G:
	a9 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[10])))
	ba = m.G5
	if q != ba {
		goto U
	}
	bb = m.G5
	if e != bb {
		goto g
	}
	r = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if r == 0 {
		j = am
		k = d
		goto A
	}
	goto O
V:
	bk = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(bk != 0)
	goto h
g:
	f = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if f == 0 {
		goto t
	}
	bf = m.G26
	if f == bf {
		goto w
	}
	bg = m.G14
	if f == bg {
		goto w
	}
	bh = m.G5
	if f != bh {
		goto W
	}
w:
	bi = m.G26
	K = base.B2i32(f == bi)
X:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if K < 0 {
		goto t
	}
	r = K
	goto h
U:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bc = m.G25
	if J == bc {
		goto g
	}
	bd = m.G27
	if J != bd {
		goto Y
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
Y:
	be = m.G33
	if J != be {
		goto g
	}
	if e != q {
		goto V
	}
	r = 1
	goto h
W:
	bj = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	K = bj
	goto X
P:
	bo = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	s = bo
	goto Q
R:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		o = d
		p = s
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		o = d
		p = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = d
	p = s
	goto e
}
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, aQ, z, A, O, B, aR, aS, i, u, aT, aU, aV, v int32
	var P, j, Q, aW, aX, R, S, w, aY, aZ, a0, T, U, x, a1, V int32
	var W, X, Y, c, C, k, l, a2, a3, Z, a4, D, aa, E, ab, F int32
	var ac, G, ad, ae, a5, a6, a7, af, ag, ah, ai, aj, ak, d, al, am int32
	var an, a8, ao, a9, ap, ba, bb, e, H, I, aq, ar, bc, bd, f, as int32
	var J, at, au, av, be, bf, bg, bh, aw, ax, ay, az, bi, aA, bj, aB int32
	var bk, bl, s, aC, aD, o, h, p, g, aE, aF, aG, aH, aI, aJ, aK int32
	var K, L, q, r, aL, aM, n, y, aN, aO, t int32
	var bm int64
	_, _ = aV, a0
	N = 0
	aP = m.G0
	b = aP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aQ = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == N {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto a
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 60629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106951
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, w+106331, b)
	a = m.M
a:
	X = m.G1
	Fn780(m, X+60592, 723, X+2244)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if y == 0 {
		t = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		t = n
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		t = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = n
	goto c
e:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		n = r
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		n = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	n = r
	goto d
m:
	if K == 0 {
		n = L
		goto d
	}
	q = K
	r = L
	goto e
n:
	aK = m.G1
	Fn780(m, aK+60592, aJ, aK+2244)
	a = m.M
	K = aI
	L = 0
	goto m
b:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto o
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	aI = o
	aJ = p
	goto n
p:
	k = 0
	l = Y
x:
	if C != 0 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G11
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a2 != a3 {
		goto z
	}
	if Z <= l {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(a4+l<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if aa < 1073741824 {
		F = D
		ac = aa
		goto q
	}
	G = D
r:
	d = G
	al = l + 1
A:
	if k == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	a8 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[1])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ap == 0 {
		goto B
	}
	ba = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, d, ao)
	a = m.M
	e = ba
C:
	H = 0
	I = 726
	if e != 0 {
		goto D
	}
	o = d
	h = c
	p = I
	g = H
	goto b
E:
	x = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if x != 0 {
		goto F
	}
	aI = 0
	aJ = 725
	goto n
G:
	if i == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
i:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aW = m.G11
	if Q == aW {
		goto H
	}
	aX = m.G13
	if Q != aX {
		goto E
	}
H:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		S = 0
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	S = 0
I:
	Y = 0
	c = j
	C = S
	goto p
k:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	j = v
	goto i
l:
	B = 0
	aR = m.G1
	aS = Fn927(m, l3, l1+l2<<2, b+56, B, b+52, l2, z, aR+60629, B)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aS < B {
		goto G
	}
	if l2 != 0 {
		j = i
		goto i
	}
	if i != 0 {
		j = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106951
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+106331, b+32)
	a = m.M
	goto a
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	goto l
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	V = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	if V != 0 {
		Y = -1
		c = x
		C = V
		goto p
	}
	W = 0
	o = W
	h = x
	p = 725
	g = W
	goto b
L:
	bi = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[2])))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if aB == 0 {
		goto M
	}
	bk = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	s = bk
N:
	if s != 0 {
		goto O
	}
	o = d
	h = c
	p = 727
	g = H
	goto b
f:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		ak = ah
		goto P
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai + 1
	ak = aj
P:
	K = k
	L = ak
	goto m
y:
	ad = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if ad != 0 {
		d = ad
		al = l
		goto A
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto f
	}
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = Fn804(m, ae, a6)
	a = m.M
	if a7 != 0 {
		goto Q
	}
	o = k
	h = c
	p = 725
	g = 0
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
	G = F
	goto r
z:
	if Z <= l {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		G = E
		goto r
	}
	F = E
	ac = ab
	goto q
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
B:
	bb = m.Env.PyObject_GetAttr(m, d, ao)
	a = m.M
	e = bb
	goto C
D:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
R:
	ar = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, bd, b+56, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto j
	}
	J = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		au = J
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto j
	}
	au = at
S:
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if f == 0 {
		o = d
		h = c
		p = I
		g = H
		goto b
	}
	be = m.G26
	if f == be {
		goto t
	}
	bf = m.G14
	if f == bf {
		goto t
	}
	bg = m.G5
	if f != bg {
		goto T
	}
t:
	bh = m.G26
	ax = base.B2i32(f == bh)
U:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if ax == 0 {
		k = d
		l = al
		goto x
	}
	goto L
T:
	aw = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto U
	}
	o = d
	h = c
	p = I
	g = f
	goto b
M:
	bl = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	s = bl
	goto N
O:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = d
		r = s
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = d
		r = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = d
	r = s
	goto e
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aB, b, aC, C, D, O, E, aD, aE, i, w, aF, aG, aH, x int32
	var P, j, y, e, aI, Q, aJ, R, aK, z, aL, aM, aN, S, T, aO int32
	var d, aP, o, aQ, aR, F, aS, aT, aU, U, h, aV, aW, aX, aY, aZ int32
	var G, V, W, a0, p, X, Y, A, Z, aa, c, a1, ab, a2, ac, a3 int32
	var a4, f, ad, ae, af, a5, a6, g, ag, H, ah, ai, aj, a7, a8, a9 int32
	var ba, ak, q, r, s, al, am, an, ao, ap, aq, bb, ar, bc, as, bd int32
	var be, I, bf, at, bg, au, bh, bi, J, k, l, K, L, av, t, u int32
	var aw, ax, n, B, ay, az, aA, v int32
	var bj int64
	_, _ = aH, aN
	N = 0
	aB = m.G0
	b = aB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aC = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == N {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 60629
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, z+106331, b)
	a = m.M
b:
	aA = m.G1
	Fn780(m, aA+60544, 739, aA+2244)
	a = m.M
	v = 0
c:
	m.G0 = b + 64
	return v
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		v = n
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		v = n
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		v = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = n
	goto c
g:
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		n = u
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		n = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = u
	goto d
h:
	av = m.G1
	Fn780(m, av+60544, L, av+2244)
	a = m.M
	t = K
	u = 0
	goto g
a:
	K = k
	L = l
	goto h
o:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ao == 0 {
		goto x
	}
	bb = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[14])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if as == 0 {
		goto y
	}
	bd = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	I = bd
z:
	if I == 0 {
		goto A
	}
	t = c
	u = I
	goto g
B:
	an = m.G1
	Fn780(m, an+60544, 741, an+2244)
	a = m.M
	n = y
	goto d
q:
	if d != 0 {
		goto C
	}
	K = e
	L = 742
	goto h
D:
	aO = m.Env.PyObject_GetAttr(m, e, Q)
	a = m.M
	d = aO
	goto q
E:
	if i == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
i:
	y = 0
	e = Fn948(m, j, y, y)
	a = m.M
	if e == y {
		goto B
	}
	aI = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[1])))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if R == 0 {
		goto D
	}
	aK = m.T0[R].(func(*base.Module, int32, int32) int32)(m, e, Q)
	a = m.M
	d = aK
	goto q
m:
	if l2 != 1 {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	j = x
	goto i
n:
	E = 0
	aD = m.G1
	aE = Fn927(m, l3, l1+l2<<2, b+56, E, b+52, l2, C, aD+60629, E)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aE < E {
		goto E
	}
	if l2 != 0 {
		j = i
		goto i
	}
	if i != 0 {
		j = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 60629
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 106951
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, w+106331, b+32)
	a = m.M
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto n
C:
	aP = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[13])))
	aQ = m.G5
	if o != aQ {
		goto H
	}
	aR = m.G5
	if d != aR {
		goto e
	}
	p = 1
f:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto r
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if p != 0 {
		goto I
	}
	c = e
j:
	a1 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[1])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ac == 0 {
		goto J
	}
	a3 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = a3
K:
	ad = 744
	if f == 0 {
		k = c
		l = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
L:
	af = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	g = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto k
	}
	H = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		ai = H
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah
M:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		k = c
		l = ad
		goto a
	}
	a7 = m.G26
	if g == a7 {
		goto s
	}
	a8 = m.G14
	if g == a8 {
		goto s
	}
	a9 = m.G5
	if g != a9 {
		goto N
	}
s:
	ba = m.G26
	ao = base.B2i32(g == ba)
	goto o
l:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		k = r
		l = s
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		k = r
		l = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = r
	l = s
	goto a
O:
	a0 = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	p = base.B2i32(a0 != 0)
	goto f
e:
	U = 742
	h = m.Env.PyObject_RichCompare(m, d, o, int32(2))
	a = m.M
	if h != 0 {
		goto P
	}
	q = d
	r = e
	s = U
	goto l
H:
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = m.G25
	if F == aS {
		goto e
	}
	aT = m.G27
	if F != aT {
		goto Q
	}
	if d != o {
		goto e
	}
	p = 1
	goto f
Q:
	aU = m.G33
	if F != aU {
		goto e
	}
	if d != o {
		goto O
	}
	p = 1
	goto f
P:
	aV = m.G26
	if h == aV {
		goto t
	}
	aW = m.G14
	if h == aW {
		goto t
	}
	aX = m.G5
	if h != aX {
		goto R
	}
t:
	aY = m.G26
	G = base.B2i32(h == aY)
S:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto u
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if 0 <= G {
		p = G
		goto f
	}
	q = d
	r = e
	s = U
	goto l
R:
	aZ = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	G = aZ
	goto S
I:
	A = Fn948(m, j, 1, 0)
	a = m.M
	if A == 0 {
		K = e
		L = 743
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		c = A
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		c = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = A
	goto j
J:
	a4 = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = a4
	goto K
N:
	ak = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ak {
		ao = ak
		goto o
	}
	q = g
	r = c
	s = 744
	goto l
A:
	k = c
	l = 746
	goto a
x:
	bf = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[2])))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if au == 0 {
		goto T
	}
	bh = m.T0[au].(func(*base.Module, int32, int32) int32)(m, j, at)
	a = m.M
	J = bh
U:
	if J == 0 {
		goto V
	}
	t = c
	u = J
	goto g
y:
	be = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	I = be
	goto z
T:
	bi = m.Env.PyObject_GetAttr(m, j, at)
	a = m.M
	J = bi
	goto U
V:
	k = c
	l = 747
	goto a
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aF, b, aG, B, C, Q, D, aH, aI, o, u, aJ, aK, aL, v int32
	var R, l, E, e, S, aM, aN, T, w, aO, aP, aQ, U, V, W, X int32
	var x, aR, Y, F, d, y, h, f, aS, aT, Z, aU, G, aa, H, ab int32
	var I, ac, J, ad, ae, aV, aW, aX, af, ag, ah, ai, aj, z, c, ak int32
	var al, aY, am, aZ, an, a0, a1, g, K, a2, r, a3, a4, L, a5, a6 int32
	var a7, i, a8, a9, ba, bb, bc, N, ao, ap, bd, s, aq, ar, be, O int32
	var as, bf, bg, p, q, at, au, j, k, av, aw, ax, ay, az, aA, aB int32
	var n, A, aC, aD, aE, t int32
	var bh int64
	_, _ = aL, aQ
	P = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	aG = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == P {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto a
	}
	if B == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 28244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106951
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+106331, b)
	a = m.M
a:
	aE = m.G1
	Fn780(m, aE+28203, 893, aE+2244)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = n
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		t = n
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		t = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = n
	goto f
d:
	aB = m.G1
	Fn780(m, aB+28203, 895, aB+2244)
	a = m.M
	n = E
	goto c
b:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if j == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if k == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto d
k:
	h = F
	f = 0
l:
	if y != 0 {
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = m.G11
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aS != aT {
		goto B
	}
	if Z <= h {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aU+h<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if aa < 1073741824 {
		I = G
		ac = aa
		goto r
	}
	J = G
s:
	z = h + 1
	c = J
C:
	if f == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aY = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[1])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if an == 0 {
		goto D
	}
	a0 = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	g = a0
E:
	K = 0
	if g == K {
		p = c
		q = K
		goto e
	}
	a2 = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[16])))
	a3 = m.G5
	if r != a3 {
		goto F
	}
	a4 = m.G5
	if g != a4 {
		goto h
	}
	s = 1
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if s == 0 {
		h = z
		f = c
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if be <= O {
		goto G
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
H:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O + 1
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(bf+O<<2))) = c
	h = z
	f = c
	goto l
I:
	X = 0
	x = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if x != 0 {
		goto J
	}
	j = 0
	k = X
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(l))) = T + 1
	W = 0
	F = W
	d = l
	y = W
	goto k
L:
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
n:
	E = 0
	e = m.Env.PyList_New(m, E)
	a = m.M
	if e == E {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = m.G11
	if S == aM {
		goto M
	}
	aN = m.G13
	if S != aN {
		goto I
	}
M:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if T <= 1073741823 {
		goto K
	}
	F = 0
	d = l
	y = 0
	goto k
o:
	if l2 != 1 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	l = v
	goto n
p:
	D = 0
	aH = m.G1
	aI = Fn927(m, l3, l1+l2<<2, b+64, D, b+76, l2, B, aH+28244, D)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI < D {
		goto L
	}
	if l2 != 0 {
		l = o
		goto n
	}
	if o != 0 {
		l = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 28244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106951
	aJ = m.G16
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+106331, b+32)
	a = m.M
	goto a
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto p
J:
	aR = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aR)+112))
	if Y == 0 {
		j = x
		k = X
		goto b
	}
	F = -1
	d = x
	y = Y
	goto k
e:
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		j = d
		k = q
		goto b
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		j = d
		k = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = d
	k = q
	goto b
u:
	p = c
	q = K
	goto e
P:
	aj = 0
	if f != 0 {
		p = f
		q = aj
		goto e
	}
	j = d
	k = aj
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if f != 0 {
		goto Q
	}
	n = e
	goto c
A:
	ad = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ad != 0 {
		z = h
		c = ad
		goto C
	}
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto g
	}
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = Fn804(m, ae, aW)
	a = m.M
	if aX == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	J = I
	goto s
B:
	if Z <= h {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		J = H
		goto s
	}
	I = H
	ac = ab
	goto r
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ah <= 1073741823) {
		n = e
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		n = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = e
	goto c
D:
	a1 = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	g = a1
	goto E
R:
	bd = m.Env.PyUnicode_Equal(m, g, r)
	a = m.M
	s = base.B2i32(bd != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, g, r, int32(2))
	a = m.M
	if i != 0 {
		goto S
	}
	p = c
	q = g
	goto e
F:
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a5 = m.G25
	if L == a5 {
		goto h
	}
	a6 = m.G27
	if L != a6 {
		goto T
	}
	if g != r {
		goto h
	}
	s = 1
	goto i
T:
	a7 = m.G33
	if L != a7 {
		goto h
	}
	if g != r {
		goto R
	}
	s = 1
	goto i
S:
	a8 = m.G26
	if i == a8 {
		goto w
	}
	a9 = m.G14
	if i == a9 {
		goto w
	}
	ba = m.G5
	if i != ba {
		goto U
	}
w:
	bb = m.G26
	N = base.B2i32(i == bb)
V:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if 0 <= N {
		s = N
		goto i
	}
	p = c
	q = g
	goto e
U:
	bc = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	N = bc
	goto V
G:
	bg = m.Env.PyList_Append(m, e, c)
	a = m.M
	if bg == 0 {
		h = z
		f = c
		goto l
	}
	goto u
	goto u
}
func Fn1050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, v, w, D, x, aC, aD, g, r, aE, aF, aG, s int32
	var E, f, aH, d, F, aI, G, aJ, H, aK, t, aL, aM, aN, I, J int32
	var aO, e, K, aP, L, aQ, N, aR, aS, h, O, P, i, aT, aU, aV int32
	var Q, R, S, u, y, aW, aX, aY, T, U, aZ, a0, c, V, W, X int32
	var z, a1, a2, n, Y, A, Z, aa, ab, a3, a4, j, ac, ad, ae, af int32
	var ag, ah, ai, a5, aj, ak, a6, a7, a8, a9, al, am, an, k, l, ao int32
	var ap, aq, ar, as, at, au, av, B, aw, o, p, ax, ay, az, q int32
	var ba int64
	_, _, _ = aG, aN, a9
	C = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	aB = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	if l3 == C {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, t+106331, b+16)
	a = m.M
a:
	az = m.G1
	Fn780(m, az+89950, 917, az+2244)
	a = m.M
	q = 0
c:
	m.G0 = b + 96
	return q
i:
	K = 0
	if e != 0 {
		goto u
	}
	k = K
	l = 0
j:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if l == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	if k == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto b
	}
	au = k
v:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
b:
	av = m.G1
	Fn780(m, av+89950, 918, av+2244)
	a = m.M
	B = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == B {
		q = B
		goto c
	}
	o = aw
	p = B
l:
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ax {
		q = p
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ay
	if ay != 0 {
		q = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = p
	goto c
w:
	aO = m.Env.PyObject_GetAttr(m, f, G)
	a = m.M
	e = aO
	goto i
x:
	if g == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	aH = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
y:
	aI = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[18])))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if H == 0 {
		goto w
	}
	aK = m.T0[H].(func(*base.Module, int32, int32) int32)(m, f, G)
	a = m.M
	e = aK
	goto i
g:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	f = s
	goto e
h:
	x = 0
	aC = m.G1
	aD = Fn927(m, l3, l1+l2<<2, b+80, x, b+76, l2, v, aC+90286, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD < x {
		goto x
	}
	if l2 != 0 {
		f = g
		goto e
	}
	if g != 0 {
		f = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 90286
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 106951
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, r+106331, b+48)
	a = m.M
	goto a
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto h
u:
	aP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[19])))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if N == 0 {
		goto B
	}
	aR = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	h = aR
C:
	if h == 0 {
		k = K
		l = e
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto D
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+52997)
	a = m.M
E:
	an = 0
F:
	k = h
	l = an
	goto j
B:
	aS = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	h = aS
	goto C
G:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
H:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	n = m.Env.PyObject_VectorcallMethod(m, a2, b+80, int32(-2147483647), z)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto f
	}
	A = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		aa = A
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z
I:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if n == 0 {
		an = z
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, a4, b+80, int32(-2147483645), int32(0))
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
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto p
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if j == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = m.G33
	if ai != a5 {
		goto J
	}
	o = f
	p = j
	goto l
D:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	R = b + 84
	S = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[20])))
	y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	if y != aW {
		goto L
	}
	T = 24
M:
	U = *(*int32)(unsafe.Add(a, uint32(u+T)))
	if U == 0 {
		goto q
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, R, -2147483646, 0)
	a = m.M
	c = aZ
N:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto r
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	if W != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto G
	}
	goto E
q:
	a0 = m.Env.PyObject_VectorcallDict(m, u, R, int32(-2147483646), int32(0))
	a = m.M
	c = a0
	goto N
L:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(y)+85)))
	if aX&8 == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)+28))
	T = aY
	goto M
J:
	aj = m.G5
	if j == aj {
		o = f
		p = aj
		goto l
	}
	ak = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 29314
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, ak+28805, b)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto b
	}
	au = j
	goto v
}
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aD, b, aE, x, y, F, z, aF, aG, g, s, aH, aI, aJ, t int32
	var G, d, H, I, aK, aL, e, J, K, L, aM, A, aN, j, N, u int32
	var aO, aP, aQ, O, P, Q, aR, aS, aT, R, c, S, T, U, B, aU int32
	var k, V, l, W, X, aV, n, Y, Z, aW, aX, C, D, aa, ab, ac int32
	var ad, o, ae, h, af, aY, aZ, i, ag, ah, ai, aj, ak, al, v, am int32
	var an, a0, a1, a2, a3, a4, ao, ap, aq, ar, as, at, au, av, p, q int32
	var aw, ax, ay, az, f, w, aA, aB, aC, r int32
	var a5 int64
	_, _, _ = aJ, aQ, a4
	E = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	aE = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	if l3 == E {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 14788
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 106951
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, u+106331, b+16)
	a = m.M
a:
	aC = m.G1
	Fn780(m, aC+14761, 1068, aC+2244)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		r = f
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		r = f
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		r = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = f
	goto d
k:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto l
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q == 0 {
		f = p
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		f = p
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		f = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	f = p
	goto c
m:
	p = 0
	q = av
	goto k
n:
	au = m.G1
	Fn780(m, au+14761, as, au+2244)
	a = m.M
	av = at
	goto m
e:
	as = 1077
	at = 0
	goto n
y:
	ar = m.G1
	Fn780(m, ar+14761, 1076, ar+2244)
	a = m.M
	f = 0
	goto c
f:
	S = m.Env.PyObject_Size(m, d)
	a = m.M
	if S == -1 {
		goto b
	}
	T = m.Env.PyObject_Size(m, e)
	a = m.M
	if T == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if B == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aU == 0 {
		goto o
	}
	k = m.Env.PyLong_FromSsize_t(m, S-T)
	a = m.M
	if k == 0 {
		goto b
	}
	V = m.G5
	l = m.Env.PySlice_New(m, V, k, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, l)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if n == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G32
	if aW == aX {
		goto z
	}
	o = c
	ae = b + 84
	h = 0
	af = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aZ
	i = Fn772(m, o, ae, af)
	a = m.M
	if h == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if i == 0 {
		goto e
	}
	v = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if v != 0 {
		goto B
	}
	as = 1078
	at = i
	goto n
C:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto D
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Q, aS)
	a = m.M
	if aT == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	R = Fn783(m, A)
	a = m.M
	if R == 0 {
		goto e
	}
	c = R
	goto f
E:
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
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
F:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, aL, b+80, int32(-2147483647), I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto t
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto y
	}
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	A = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	aN = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aM, A, aN)
	a = m.M
	if j == 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		c = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	c = j
	goto f
i:
	if l2 != 1 {
		goto x
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto h
j:
	z = 0
	aF = m.G1
	aG = Fn927(m, l3, l1+l2<<2, b+80, z, b+76, l2, x, aF+14788, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG < z {
		goto E
	}
	if l2 != 0 {
		d = g
		goto h
	}
	if g != 0 {
		d = g
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s + 14788
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s + 106951
	aH = m.G16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, s+106331, b+48)
	a = m.M
	goto a
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
b:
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
	Fn780(m, aq+14761, 1077, aq+2244)
	a = m.M
	av = 0
	goto m
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a0
	a1 = m.G1
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, a1+71358, b)
	a = m.M
	goto b
z:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
I:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto v
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	o = C
	ae = b + 80
	h = D
	af = 3
	goto A
B:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
K:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = e
	p = v
	q = i
	goto k
}
func Fn1523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aA, b, aB, v, w, D, aC, aD, h, q, aE, aF, aG, r, E int32
	var c, aH, aI, aJ, aK, s, aL, aM, aN, F, G, H, I, J, aO, K int32
	var aP, aQ, L, aR, t, aS, f, N, O, aT, aU, aV, P, Q, R, aW int32
	var aX, aY, S, g, aZ, a0, x, y, T, U, V, W, j, l, X, Y int32
	var Z, aa, ab, ac, ad, d, ae, af, a1, a2, n, ag, ah, a3, a4, z int32
	var A, ai, aj, ak, al, o, am, k, an, ao, ap, aq, ar, as, at, au int32
	var B, av, aw, e, ax, i, u, ay, az, p int32
	var a5 int64
	_, _ = aG, aN
	C = 0
	aA = m.G0
	b = aA - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aB = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 73187
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+106331, b)
	a = m.M
b:
	I = m.G1
	Fn1463(m, I+73170, 97, I+2859)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = i
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		p = i
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		p = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = i
	goto c
a:
	ax = m.G1
	Fn1463(m, ax+73170, e, ax+2859)
	a = m.M
	i = 0
	goto d
j:
	if J != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aO = m.G42
	K = Fn1490(m, aO, b+60, -2147483648)
	a = m.M
	if K != 0 {
		i = K
		goto d
	}
	e = 105
	goto a
y:
	H = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= H {
		J = H
		goto j
	}
	e = 104
	goto a
z:
	if h == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
e:
	aH = m.G26
	if c == aH {
		goto k
	}
	aI = m.G14
	if c == aI {
		goto k
	}
	aJ = m.G5
	if c != aJ {
		goto y
	}
k:
	aK = m.G26
	J = base.B2i32(c == aK)
	goto j
h:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto e
i:
	aC = m.G1
	aD = Fn1510(m, l3, l1+l2<<2, b+56, b+52, l2, v, aC+73187)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aD < 0 {
		goto z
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 73187
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+106331, b+32)
	a = m.M
	goto b
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto i
x:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+84))
	L = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aR, t, aS)
	a = m.M
	if aQ&268435456 == 0 {
		goto C
	}
	if f == 0 {
		goto D
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		d = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	d = f
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
E:
	af = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	n = m.Env.PyObject_VectorcallMethod(m, a2, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if n == 0 {
		goto F
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G32
	if a3 == a4 {
		goto G
	}
	o = d
	am = b + 60
	k = 0
	an = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ao = Fn1490(m, o, am, an)
	a = m.M
	if k == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
f:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if ao != 0 {
		i = ao
		goto d
	}
	e = 107
	goto a
C:
	if f == 0 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		g = f
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	g = f
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = m.G32
	if aZ == a0 {
		goto J
	}
	j = 0
	l = g
	X = b + 60
	Y = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	Z = Fn1490(m, l, X, Y)
	a = m.M
	if j == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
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
		i = Z
		goto d
	}
	e = 109
	goto a
D:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto r
	}
	aT = m.G20
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, O, aU)
	a = m.M
	if aV != 0 {
		goto L
	}
	e = 107
	goto a
r:
	P = Fn1469(m, t)
	a = m.M
	if P != 0 {
		d = P
		goto l
	}
	e = 107
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
I:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto s
	}
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, R, aX)
	a = m.M
	if aY != 0 {
		goto M
	}
	e = 109
	goto a
s:
	S = Fn1469(m, t)
	a = m.M
	if S != 0 {
		g = S
		goto p
	}
	e = 109
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
J:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = T + 1
N:
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
O:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto t
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	j = y
	l = x
	X = b + 56
	Y = 2
	goto K
F:
	B = 107
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		e = B
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		e = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = B
	goto a
G:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ai + 1
P:
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	o = z
	am = b + 56
	k = A
	an = 2
	goto H
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aH, b, aI, D, E, P, aJ, aK, l, u, aL, aM, aN, v, Q int32
	var c, aO, aP, aQ, R, aR, S, aS, w, aT, aU, aV, T, U, aW, k int32
	var F, x, aX, aY, p, V, W, X, Y, Z, aZ, a0, a1, aa, a2, ab int32
	var a3, a4, i, G, y, ac, a5, H, a6, q, ad, ae, a7, a8, a9, af int32
	var n, ag, ah, ai, aj, ak, ba, I, al, bb, bc, bd, am, be, an, bf int32
	var bg, j, z, A, ao, bh, J, bi, r, ap, aq, bj, bk, bl, ar, o int32
	var as, at, au, av, aw, bm, K, ax, bn, bo, ay, bp, L, bq, s, az int32
	var aA, br, bs, bt, aB, B, C, d, e, f, aC, N, aD, g, h, aE int32
	var aF, aG, t int32
	var bu int64
	_, _ = aN, aV
	O = 0
	aH = m.G0
	b = aH - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aI = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == O {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 58952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 106951
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, w+106331, b)
	a = m.M
c:
	aG = m.G1
	Fn1541(m, aG+58930, 289, aG+1088)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
b:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		t = g
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = g
	goto d
a:
	Fn1526(m, e)
	a = m.M
	Fn1526(m, d)
	a = m.M
	aC = m.G1
	Fn1541(m, aC+58930, f, aC+1088)
	a = m.M
	N = 0
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aD == N {
		t = N
		goto d
	}
	g = N
	h = aD
	goto b
e:
	d = B
	e = 0
	f = C
	goto a
i:
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[36])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if ab == 0 {
		goto u
	}
	a3 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	i = a3
v:
	G = 0
	y = 303
	if i != 0 {
		goto w
	}
	d = 0
	e = G
	f = y
	goto a
j:
	F = 0
	x = 302
	if k == F {
		B = F
		C = x
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[39])))
	p = Fn1536(m, aY)
	a = m.M
	if p == 0 {
		d = F
		e = k
		f = x
		goto a
	}
	V = Fn1617(m, k, p)
	a = m.M
	if 0 <= V {
		goto x
	}
	d = p
	e = k
	f = x
	goto a
y:
	aW = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	k = aW
	goto j
z:
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
f:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[35])))
	if aP == 0 {
		goto i
	}
	aQ = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[36])))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if S == 0 {
		goto y
	}
	aS = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	k = aS
	goto j
g:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	c = v
	goto f
h:
	aJ = m.G1
	aK = Fn1588(m, l3, l1+l2<<2, b+64, b+76, l2, D, aJ+58952)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK < 0 {
		goto z
	}
	if l2 != 0 {
		c = l
		goto f
	}
	if l != 0 {
		c = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 58952
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 106951
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, u+106331, b+32)
	a = m.M
	goto c
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto h
x:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if V != 0 {
		goto i
	}
	aZ = m.G12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Fn1590(m, a0)
	a = m.M
	B = 0
	C = x
	goto e
u:
	a4 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	i = a4
	goto v
w:
	ac = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[37])))
	H = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a5, H, a6)
	a = m.M
	if q == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		n = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
	n = q
m:
	ag = Fn1589(m, i, n)
	a = m.M
	if 0 <= ag {
		goto D
	}
	d = i
	e = n
	f = y
	goto a
C:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto E
	}
	a7 = m.G20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ae, a8)
	a = m.M
	if a9 == 0 {
		d = i
		e = G
		f = y
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	af = Fn1543(m, H)
	a = m.M
	if af == 0 {
		d = i
		e = G
		f = y
		goto a
	}
	n = af
	goto m
D:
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
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if ag == 0 {
		goto F
	}
	ba = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[40])))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < al {
		g = I
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = al + 1
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[40])))
	g = bc
	h = c
	goto b
F:
	bd = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[36])))
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if an == 0 {
		goto G
	}
	bf = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	j = bf
H:
	z = 0
	A = 305
	if j == z {
		B = z
		C = A
		goto e
	}
	ao = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[37])))
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[41])))
	bi = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bh, J, bi)
	a = m.M
	if r == 0 {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		o = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	o = r
p:
	as = Fn1589(m, j, o)
	a = m.M
	if 0 <= as {
		goto J
	}
	d = o
	e = j
	f = A
	goto a
G:
	bg = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	j = bg
	goto H
I:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto K
	}
	bj = m.G20
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, aq, bk)
	a = m.M
	if bl == 0 {
		d = z
		e = j
		f = A
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ar = Fn1543(m, J)
	a = m.M
	if ar == 0 {
		d = z
		e = j
		f = A
		goto a
	}
	o = ar
	goto p
J:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if as == 0 {
		goto L
	}
	bm = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[42])))
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ax {
		g = K
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ax + 1
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[42])))
	g = bo
	h = c
	goto b
L:
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[37])))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[43])))
	bq = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bp, L, bq)
	a = m.M
	if s == 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		g = s
		h = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	g = s
	h = c
	goto b
M:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto N
	}
	br = m.G20
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, aA, bs)
	a = m.M
	if bt == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	aB = Fn1543(m, L)
	a = m.M
	if aB != 0 {
		g = aB
		h = c
		goto b
	}
O:
	B = 0
	C = 308
	goto e
}
func Fn2381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aJ, b, I, w, x, J, y, K, z, L, A, aK, aL, N, aM int32
	var O, aN, P, B, Q, aO, R, aP, S, C, aQ, l, aR, aS, aT, n int32
	var T, U, o, V, W, p, X, D, E, F, Y, aU, Z, aV, aa, G int32
	var aW, ab, aX, ac, i, c, aY, ad, f, aZ, ae, a0, g, a1, af, ag int32
	var ah, a2, a3, a4, q, ai, aj, r, ak, al, am, a5, an, ao, a6, a7 int32
	var a8, a9, ap, aq, ba, bb, ar, as, bc, at, d, bd, au, be, av, bf int32
	var bg, aw, s, ax, ay, az, aA, H, aB, e, aC, h, t, aD, aE, u int32
	var aF, aG, v, aH, aI, j int32
	var bh, bi int64
	_, _, _ = aT, a1, a4
	k = 0
	aJ = m.G0
	b = aJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	bh = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bi
	if l3 == k {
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
		goto m
	case 2:
		goto n
	case 3:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 86808
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	af = g + 7696
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 1 {
		goto y
	}
	ag = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	if l2 < 1 {
		goto A
	}
	ah = g + 29040
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, g+106331, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto g
	}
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
	am = m.G1
	Fn2266(m, am+84697, 104, am+777)
	a = m.M
	j = 0
c:
	m.G0 = b + 96
	return j
o:
	ao = 0
	if ao <= an {
		goto C
	}
	e = 119
a:
	aC = m.G1
	Fn2266(m, aC+84697, e, aC+777)
	a = m.M
	h = ao
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = h
	goto c
D:
	a5 = m.Env.PyObject_SetAttr(m, f, ad, i)
	a = m.M
	an = a5
	goto o
d:
	aY = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[46])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ae == 0 {
		goto D
	}
	a0 = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, f, ad, i)
	a = m.M
	an = a0
	goto o
k:
	switch l2 + -1 {
	case 0:
		D = 0
		E = k
		goto q
	case 1:
		W = k
		goto r
	case 2:
		goto E
	default:
		goto v
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
l:
	A = 0
	aK = m.G1
	aL = Fn2356(m, l3, l1+l2<<2, b+64, A, b+80, l2, w, aK+86808, A)
	a = m.M
	if aL < A {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N != 0 {
		B = N
		goto F
	}
	aM = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < O {
		goto G
	}
	aN = m.G5
	*(*int32)(unsafe.Add(a, uint32(aN))) = O + 1
G:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	B = P
F:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		C = Q
		goto H
	}
	aO = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < R {
		goto I
	}
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(aP))) = R + 1
I:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	C = S
H:
	if l2 != 0 {
		i = B
		c = C
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aQ != 0 {
		i = B
		c = C
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 106951
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, l+106331, b+32)
	a = m.M
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto l
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if D != 0 {
		G = D
		goto N
	}
	aU = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Z {
		goto O
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z + 1
O:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	G = aa
N:
	if E != 0 {
		i = G
		c = E
		goto d
	}
	aW = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ab {
		goto P
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ab + 1
P:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	i = G
	c = ac
	goto d
r:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	D = p
	E = W
	goto q
E:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	W = o
	goto r
w:
	af = g + 8377
	goto x
y:
	ag = 1
	goto z
A:
	ah = g + 106951
	goto B
C:
	a6 = m.G26
	if c == a6 {
		goto s
	}
	a7 = m.G14
	if c == a7 {
		goto s
	}
	a8 = m.G5
	if c != a8 {
		goto S
	}
s:
	a9 = m.G26
	aq = base.B2i32(c == a9)
T:
	if aq == 0 {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G13
	if ba != bb {
		goto V
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		d = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ar + 1
	d = c
j:
	bd = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[47])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(be)+76))
	if av == 0 {
		goto W
	}
	bf = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, f, au, d)
	a = m.M
	aw = bf
X:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw < 0 {
		goto Y
	}
	if 1073741823 < s {
		goto t
	}
	ax = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		h = ay
		goto p
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	h = aA
	goto p
S:
	ap = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ap {
		aq = ap
		goto T
	}
	e = 120
	goto a
U:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = m.G13
	at = Fn2257(m, bc, b+68, -2147483648, 0)
	a = m.M
	if at != 0 {
		d = at
		goto j
	}
	e = 120
	goto a
V:
	as = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if as != 0 {
		d = as
		goto j
	}
	e = 120
	goto a
W:
	bg = m.Env.PyObject_SetAttr(m, f, au, d)
	a = m.M
	aw = bg
	goto X
Y:
	H = 120
	if 1073741823 < s {
		e = H
		goto a
	}
	aB = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		e = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = H
	goto a
}
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aA, b, K, n, L, v, N, w, O, x, P, y, aB, aC, z int32
	var Q, A, R, B, S, o, aD, aE, aF, C, aG, aH, T, U, D, E int32
	var aI, F, G, g, h, aJ, aK, aL, aM, V, aN, W, e, f, i, aO int32
	var X, aP, aQ, c, H, Y, d, Z, aa, aR, aS, ab, p, ac, aT, aU int32
	var aV, aW, q, I, ad, ae, af, ag, ah, ai, aj, ak, al, am, j, an int32
	var ao, ap, aq, ar, as, k, r, aX, aY, aZ, s, at, au, t, av, aw int32
	var u, ax, ay, az, l int32
	var a0, a1 int64
	_, _ = aF, aZ
	J = 0
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	if l3 == J {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 5573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+106331, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	az = m.G1
	Fn2591(m, az+5551, 523, az+2886)
	a = m.M
	l = 0
e:
	m.G0 = b + 96
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 5573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+106331, b+32)
	a = m.M
	goto c
x:
	k = h + 2
	goto a
y:
	k = h + 3
	goto a
z:
	k = l2 + E
	goto a
f:
	aN = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[50])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if X == 0 {
		goto A
	}
	aP = m.T0[X].(func(*base.Module, int32, int32) int32)(m, i, W)
	a = m.M
	c = aP
B:
	H = 0
	if c == H {
		I = H
		goto i
	}
	Y = 0
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == Y {
		I = Y
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G11
	if aR != aS {
		goto E
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab <= p {
		goto n
	}
	if p <= ab>>1 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aT+p<<2))) = d
b:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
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
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		j = ak
		goto q
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	j = am
q:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if f == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		l = j
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		l = j
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = j
	goto e
s:
	T = 3
	U = l2 & T
	if U == T {
		G = l2
		goto G
	}
	D = b + 80 + l2<<2
	E = 0
H:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		goto z
	}
	F = E + 1
	if U^F != 3 {
		D = D + 4
		E = F
		goto H
	}
	G = l2 + F
G:
	if uint32(l2) < 3 {
		goto f
	}
	g = b + 80 + G<<2
	h = G
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aJ == 0 {
		k = h
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aK != 0 {
		goto J
	}
	k = h + 1
	goto a
u:
	C = 0
	aG = m.G1
	aH = Fn2694(m, l3, L, b+64, C, b+80, l2, n, aG+5573, C)
	a = m.M
	if aH < C {
		goto c
	}
	goto s
k:
	if l2 != 3 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto f
l:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = 0
	aB = m.G1
	aC = Fn2694(m, l3, L, b+64, y, b+80, l2, n, aB+5573, y)
	a = m.M
	if aC < y {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto l
v:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto m
J:
	aL = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aL == 0 {
		goto x
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aM == 0 {
		goto y
	}
	V = h + 4
	if V != 3 {
		g = g + 16
		h = V
		goto I
	}
	goto f
A:
	aQ = m.Env.PyObject_GetAttr(m, i, W)
	a = m.M
	c = aQ
	goto B
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	Fn2567(m, c)
	a = m.M
	Fn2567(m, I)
	a = m.M
	ad = m.G1
	Fn2591(m, ad+5551, 528, ad+2886)
	a = m.M
	j = H
	goto q
t:
	I = d
	goto i
E:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483646), int32(0))
	a = m.M
	if q != 0 {
		goto Q
	}
	goto t
n:
	aU = m.Env.PyList_Append(m, c, d)
	a = m.M
	if aU < 0 {
		goto t
	}
	goto b
	goto b
}
func Fn2896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aB, b, G, t, u, H, v, I, w, J, x, aC, aD, aE, aF int32
	var K, aG, aH, aI, y, aJ, z, L, N, A, O, B, P, aK, Q, aL int32
	var aM, f, aN, R, S, aO, aP, aQ, T, aR, aS, aT, C, aU, g, U int32
	var V, aV, aW, aX, W, c, aY, X, aZ, Y, a0, a1, d, k, Z, a2 int32
	var a3, D, E, aa, ab, ac, ad, h, ae, e, af, a4, ag, ah, ai, aj int32
	var ak, al, am, i, l, an, ao, n, ap, aq, o, ar, as, at, p, a5 int32
	var a6, a7, q, au, av, r, aw, ax, s, ay, az, aA, j int32
	var a8, a9 int64
	_, _, _ = aN, aQ, a7
	F = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	G = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	if l3 == F {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 64695
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 29040
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	R = f + 7696
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto y
	}
	S = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, f+106331, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aA = m.G1
	Fn2841(m, aA+64278, 68, aA+2281)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 64695
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, p+106331, b+32)
	a = m.M
	goto e
b:
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[54])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[55])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if g == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		c = g
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	c = g
p:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[56])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto B
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = a0
C:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto D
	}
	if 1073741823 < k {
		goto q
	}
	Z = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	h = d
	ae = b + 80 | 4
	e = 0
	af = -2147483645
F:
	a4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ag = Fn2848(m, h, ae, af)
	a = m.M
	if e == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ag == 0 {
		goto a
	}
	i = ag
G:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if n == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		j = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		j = i
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto d
k:
	switch l2 + -2 {
	case 0:
		N = 1
		goto s
	case 1:
		goto H
	default:
		goto v
	}
l:
	x = 0
	aC = m.G1
	aD = Fn2888(m, l3, l1+l2<<2, b+80, x, b+64, l2, t, aC+64695, x)
	a = m.M
	if aD < x {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE != 0 {
		goto I
	}
	aF = m.G26
	K = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < K {
		goto J
	}
	aG = m.G26
	*(*int32)(unsafe.Add(a, uint32(aG))) = K + 1
J:
	aH = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
I:
	if 1 < uint32(l2) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aI == 0 {
		at = l2
		goto o
	}
	y = l2 + 1
	if y == 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+64+y<<2)))
	if aJ == 0 {
		at = y
		goto o
	}
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	goto m
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto n
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if N == 0 {
		goto b
	}
	aK = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Q {
		goto P
	}
	aL = m.G26
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q + 1
P:
	aM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	goto b
H:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	N = 0
	goto s
w:
	R = f + 8377
	goto x
y:
	S = 2
	goto z
a:
	am = m.G1
	Fn2841(m, am+64278, 69, am+2281)
	a = m.M
	i = 0
	goto G
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto R
	}
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	W = Fn2847(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto p
B:
	a1 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a1
	goto C
D:
	if 1073741823 < k {
		goto a
	}
	al = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	h = D
	ae = b + 80
	e = E
	af = 4
	goto F
}
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aB, b, G, t, u, H, v, I, w, J, x, aC, aD, aE, aF int32
	var K, aG, aH, aI, y, aJ, z, L, N, A, O, B, P, aK, Q, aL int32
	var aM, f, aN, R, S, aO, aP, aQ, T, aR, aS, aT, C, aU, g, U int32
	var V, aV, aW, aX, W, c, aY, X, aZ, Y, a0, a1, d, k, Z, a2 int32
	var a3, D, E, aa, ab, ac, ad, h, ae, e, af, a4, ag, ah, ai, aj int32
	var ak, al, am, i, l, an, ao, n, ap, aq, o, ar, as, at, p, a5 int32
	var a6, a7, q, au, av, r, aw, ax, s, ay, az, aA, j int32
	var a8, a9 int64
	_, _, _ = aN, aQ, a7
	F = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	G = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	if l3 == F {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 29207
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 29040
	aN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	R = f + 7696
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	if l2 < 2 {
		goto y
	}
	S = 3
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, f+106331, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aA = m.G1
	Fn2841(m, aA+29152, 71, aA+2281)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 29207
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 29040
	a5 = m.G16
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, p+106331, b+32)
	a = m.M
	goto e
b:
	T = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[54])))
	C = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[55])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aT, C, aU)
	a = m.M
	if g == 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		c = g
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
	c = g
p:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[59])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto B
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	d = a0
C:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto D
	}
	if 1073741823 < k {
		goto q
	}
	Z = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G32
	if a2 == a3 {
		goto E
	}
	h = d
	ae = b + 80 | 4
	e = 0
	af = -2147483645
F:
	a4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	ag = Fn2848(m, h, ae, af)
	a = m.M
	if e == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if ag == 0 {
		goto a
	}
	i = ag
G:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if n == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		j = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		j = i
		goto d
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		j = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto d
k:
	switch l2 + -2 {
	case 0:
		N = 1
		goto s
	case 1:
		goto H
	default:
		goto v
	}
l:
	x = 0
	aC = m.G1
	aD = Fn2888(m, l3, l1+l2<<2, b+80, x, b+64, l2, t, aC+29207, x)
	a = m.M
	if aD < x {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aE != 0 {
		goto I
	}
	aF = m.G26
	K = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < K {
		goto J
	}
	aG = m.G26
	*(*int32)(unsafe.Add(a, uint32(aG))) = K + 1
J:
	aH = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
I:
	if 1 < uint32(l2) {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if aI == 0 {
		at = l2
		goto o
	}
	y = l2 + 1
	if y == 2 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+64+y<<2)))
	if aJ == 0 {
		at = y
		goto o
	}
	goto b
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	goto m
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto n
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	if N == 0 {
		goto b
	}
	aK = m.G26
	Q = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Q {
		goto P
	}
	aL = m.G26
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q + 1
P:
	aM = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	goto b
H:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	N = 0
	goto s
w:
	R = f + 8377
	goto x
y:
	S = 2
	goto z
a:
	am = m.G1
	Fn2841(m, am+29152, 72, am+2281)
	a = m.M
	i = 0
	goto G
A:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto R
	}
	aV = m.G20
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	W = Fn2847(m, C)
	a = m.M
	if W == 0 {
		goto a
	}
	c = W
	goto p
B:
	a1 = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	d = a1
	goto C
D:
	if 1073741823 < k {
		goto a
	}
	al = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
S:
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
T:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	h = D
	ae = b + 80
	e = E
	af = 4
	goto F
}
func Fn4316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, p, J, y, K, z, L, aI, aJ, A, N, B, O int32
	var q, aK, aL, aM, aN, aO, P, C, D, Q, aP, R, S, E, f, g int32
	var aQ, aR, aS, aT, T, aU, U, V, h, aV, W, aW, aX, X, Y, Z int32
	var aY, F, aZ, k, aa, ab, a0, a1, a2, ac, c, a3, a4, G, H, ad int32
	var ae, af, ag, i, l, ah, ai, aj, d, ak, al, am, an, r, a5, ao int32
	var a6, ap, a7, a8, aq, s, ar, as, at, au, av, e, aw, j, t, ax int32
	var ay, u, az, aA, n, v, a9, ba, bb, w, aB, aC, x, aD, aE, aF int32
	var o int32
	var bc int64
	_, _ = aM, bb
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	bc = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto j
	}
	J = l1 + l2<<2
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 29040
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, q+106331, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aF = m.G1
	Fn4167(m, aF+82698, 86, aF+843)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29040
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, v+106331, b+32)
	a = m.M
	goto c
v:
	n = f + 2
	goto b
w:
	n = f + 3
	goto b
f:
	aU = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[62])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if W == 0 {
		goto x
	}
	aW = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, h, U, V)
	a = m.M
	X = aW
y:
	Y = 0
	if Y <= X {
		goto z
	}
	e = 87
a:
	aw = m.G1
	Fn4167(m, aw+82698, e, aw+843)
	a = m.M
	j = Y
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = j
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		o = j
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = j
	goto e
m:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
B:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		n = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto B
	}
	E = R
A:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aQ == 0 {
		n = f
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aR != 0 {
		goto D
	}
	n = f + 1
	goto b
s:
	aN = m.G1
	aO = Fn4296(m, l3, J, b+56, b+72, l2, p, aN+86808)
	a = m.M
	if aO < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto f
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aI = m.G1
	aJ = Fn4296(m, l3, J, b+56, b+72, l2, p, aI+86808)
	a = m.M
	if aJ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto k
D:
	aS = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aS == 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aT == 0 {
		goto w
	}
	T = f + 4
	if T != 2 {
		f = T
		g = g + 16
		goto C
	}
	goto f
x:
	aX = m.Env.PyObject_SetAttr(m, h, U, V)
	a = m.M
	X = aX
	goto y
z:
	Z = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[63])))
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64])))
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aY, F, aZ)
	a = m.M
	if k == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		c = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
	c = k
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G32
	if a3 == a4 {
		goto J
	}
	i = 0
	l = c
	ah = b + 60
	ai = -2147483648
K:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	d = Fn4163(m, l, ah, ai)
	a = m.M
	if i == aj {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	r = 88
	if d == 0 {
		e = r
		goto a
	}
	a5 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[65])))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a6)+76))
	if ap == 0 {
		goto L
	}
	a7 = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, h, ao, d)
	a = m.M
	aq = a7
M:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq < 0 {
		goto N
	}
	if 1073741823 < s {
		goto p
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		j = as
		goto l
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	j = au
	goto l
I:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto q
	}
	a0 = m.G20
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ab, a1)
	a = m.M
	if a2 != 0 {
		goto O
	}
	e = 88
	goto a
q:
	ac = Fn4170(m, F)
	a = m.M
	if ac != 0 {
		c = ac
		goto n
	}
	e = 88
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
J:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	i = H
	l = G
	ah = b + 56
	ai = 1
	goto K
L:
	a8 = m.Env.PyObject_SetAttr(m, h, ao, d)
	a = m.M
	aq = a8
	goto M
N:
	if 1073741823 < s {
		e = r
		goto a
	}
	av = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	goto a
}
func Fn4583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, b, aF, y, z, H, aG, aH, h, s, aI, aJ, aK, t, I int32
	var u, aL, J, K, L, v, aM, aN, aO, N, O, P, aP, A, aQ, k int32
	var Q, R, aR, aS, aT, S, d, aU, T, aV, U, aW, aX, c, w, V int32
	var W, aY, B, aZ, l, X, Y, a0, a1, a2, Z, f, a3, a4, C, D int32
	var aa, ab, ac, ad, n, i, ae, af, o, ag, ah, ai, aj, a5, a6, E int32
	var F, ak, al, am, an, p, j, ao, ap, g, aq, ar, as, at, au, av int32
	var q, aw, ax, ay, az, aA, e, x, aB, aC, aD, r int32
	var a7 int64
	_, _ = aK, aO
	G = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aF = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == G {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 53055
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 106951
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, v+106331, b)
	a = m.M
c:
	aD = m.G1
	Fn4497(m, aD+53027, 22, aD+1938)
	a = m.M
	r = 0
d:
	m.G0 = b + 64
	return r
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		r = e
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		r = e
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		r = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = e
	goto d
v:
	P = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[67])))
	A = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[68])))
	aQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aP, A, aQ)
	a = m.M
	if k == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		d = k
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	d = k
k:
	aU = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[69])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if U == 0 {
		goto x
	}
	aW = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	c = aW
y:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto z
	}
	if 1073741823 < w {
		goto l
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	W = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[67])))
	B = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[70])))
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aY, B, aZ)
	a = m.M
	if l == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		f = l
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
	f = l
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = m.G32
	if a3 == a4 {
		goto B
	}
	n = f
	i = 0
	ae = b + 60
	af = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	o = Fn4495(m, n, ae, af)
	a = m.M
	if i == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if o == 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G32
	if a5 == a6 {
		goto D
	}
	p = c
	j = 0
	ao = b + 60
	ap = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	g = Fn4495(m, p, ao, ap)
	a = m.M
	if j == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto p
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if g == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= q {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	if q == 1073741823 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = g
	goto b
F:
	if h == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
h:
	aL = m.G5
	if u != aL {
		goto v
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		e = J
		goto b
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	e = L
	goto b
i:
	if l2 != 1 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	u = t
	goto h
j:
	aG = m.G1
	aH = Fn4584(m, l3, l1+l2<<2, b+56, b+52, l2, y, aG+53055)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto F
	}
	if l2 != 0 {
		u = h
		goto h
	}
	if h != 0 {
		u = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 53055
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 106951
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, s+106331, b+32)
	a = m.M
	goto c
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
a:
	aA = m.G1
	Fn4497(m, aA+53027, 25, aA+1938)
	a = m.M
	e = 0
	goto b
w:
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R == 0 {
		goto I
	}
	aR = m.G20
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, R, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	S = Fn4500(m, A)
	a = m.M
	if S == 0 {
		goto a
	}
	d = S
	goto k
x:
	aX = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	c = aX
	goto y
q:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
f:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto a
	}
	az = c
	goto q
z:
	if 1073741823 < w {
		goto a
	}
	aw = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw == 0 {
		az = d
		goto q
	}
	goto a
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto J
	}
	a0 = m.G20
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, Y, a1)
	a = m.M
	if a2 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
J:
	Z = Fn4500(m, B)
	a = m.M
	if Z == 0 {
		goto f
	}
	f = Z
	goto m
B:
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
K:
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
L:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = C
	i = D
	ae = b + 56
	af = 2
	goto C
D:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
M:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
N:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = E
	j = F
	ao = b + 56
	ap = 2
	goto E
}
func Fn5363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, aB, b, E, t, u, F, v, G, aC, aD, H, aE, I, aF, J int32
	var j, aG, w, aH, x, K, y, L, aI, N, aJ, O, k, aK, aL, aM int32
	var d, g, h, e, aN, aO, aP, P, Q, R, l, z, aQ, aR, aS, S int32
	var T, aT, aU, c, U, V, A, W, B, aV, f, X, aW, aX, n, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, C, aj, ak, al, am, i int32
	var an, ao, ap, aq, ar, as, at, o, aY, aZ, a0, p, au, av, q, aw int32
	var ax, r, ay, az, aA, s int32
	var a1, a2 int64
	_, _ = aM, a0
	D = 0
	aB = m.G0
	b = aB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == D {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 29040
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, k+106331, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if q == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	aA = m.G1
	Fn5307(m, aA+83718, 225, aA+1509)
	a = m.M
	s = 0
g:
	m.G0 = b + 96
	return s
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 29040
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, o+106331, b+32)
	a = m.M
	goto d
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto w
	}
	aN = m.G1
	aO = m.G6
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+52997)
	a = m.M
a:
	am = m.G1
	Fn5307(m, am+83718, 231, am+1509)
	a = m.M
	i = 0
n:
	if h == 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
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
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		s = i
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		s = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = i
	goto g
j:
	if l2 != 2 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	aI = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < N {
		goto z
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = N + 1
z:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	d = O
	goto c
k:
	aC = m.G1
	aD = Fn5347(m, l3, l1+l2<<2, b+64, b+80, l2, t, aC+86808)
	a = m.M
	if aD < 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != 0 {
		j = H
		goto A
	}
	aE = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < I {
		goto B
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = I + 1
B:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	j = J
A:
	if 1 < uint32(l2) {
		d = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aG == 0 {
		at = l2
		goto m
	}
	w = l2 + 1
	if w == 2 {
		d = j
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+80+w<<2)))
	if aH == 0 {
		at = w
		goto m
	}
	d = j
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	goto k
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto l
w:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = b + 68
	R = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[73])))
	z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[74])))
	if z != aQ {
		goto F
	}
	S = 24
G:
	T = *(*int32)(unsafe.Add(a, uint32(l+S)))
	if T == 0 {
		goto o
	}
	aT = m.T0[T].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, Q, -2147483646, 0)
	a = m.M
	c = aT
H:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto p
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if c == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto I
	}
	W = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	B = W
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aV = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[75])))
	if f == 0 {
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
K:
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[76])))
	n = m.Env.PyObject_VectorcallMethod(m, aX, b+64, int32(-2147483646), f)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if n == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto n
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto n
o:
	aU = m.Env.PyObject_VectorcallDict(m, l, Q, int32(-2147483646), int32(0))
	a = m.M
	c = aU
	goto H
F:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+85)))
	if aR&8 == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)+28))
	S = aS
	goto G
J:
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		ak = C
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj
L:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn6586(m *base.Module, l0 int32) {
	a := m.M
	var u, v, w, x, y, z, A, b, h, i, c, j, k, d, l, n int32
	var e, o, p, f, q, r, B, s, g, C, t, D int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+196))
	if v == 0 {
		goto a
	}
	w = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if w != 0 {
		goto a
	}
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if z != x+3482 {
		goto a
	}
	A = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if A != 0 {
		goto g
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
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
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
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
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	B = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	if 7 < g {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if C != 44 {
		goto h
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77]))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(t+958820+g<<2)+uint32(_consts[78]))) = l0
	return
g:
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto g
}
func Fn6699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, Q, l, R, y, S, z, T, A, U, B, aJ, aK, C int32
	var V, D, W, E, X, n, aL, aM, aN, F, aO, aP, Y, Z, G, H int32
	var aQ, I, J, f, g, aR, aS, aT, aU, aa, ab, o, K, L, N, ac int32
	var aV, ad, ae, e, aW, aX, af, ag, ah, ai, c, O, aj, ak, al, am int32
	var aY, h, aZ, a0, a1, a2, a3, p, an, ao, i, ap, aq, ar, as, at int32
	var au, d, q, av, aw, r, ax, ay, s, az, aA, j, t, a4, a5, a6 int32
	var u, aB, aC, v, aD, aE, w, aF, aG, aH, k int32
	var a7, a8, x int64
	_, _, _ = aN, aW, a6
	P = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == P {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45924
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+106331, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aH = m.G1
	Fn6255(m, aH+45891, 174, aH+2714)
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
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+106331, b+32)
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
	ab = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[81])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[82])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 32 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[82]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+958820+ae<<2)+uint32(_consts[83])))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aW = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = K
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
B:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	p = Fn6695(m, aZ, aY+3508, a0, c, a1, a2, a3)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = p
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		at = c
		au = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		k = d
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		J = l2
		goto C
	}
	G = b + 80 + l2<<2
	H = 0
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aQ == 0 {
		goto w
	}
	I = H + 1
	if Z^I != 3 {
		G = G + 4
		H = I
		goto D
	}
	J = l2 + I
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR == 0 {
		j = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aS != 0 {
		goto F
	}
	j = g + 1
	goto a
r:
	F = 0
	aO = m.G1
	aP = Fn6687(m, l3, R, b+64, F, b+80, l2, l, aO+45924, F)
	a = m.M
	if aP < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aJ = m.G1
	aK = Fn6687(m, l3, R, b+64, B, b+80, l2, l, aJ+45924, B)
	a = m.M
	if aK < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
F:
	aT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aT == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aU == 0 {
		goto v
	}
	aa = g + 4
	if aa != 3 {
		f = f + 16
		g = aa
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = au
	goto f
i:
	ap = m.G1
	Fn6255(m, ap+45891, 174, ap+2714)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = 0
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 0
	if ar != 0 {
		d = as
		goto f
	}
	at = i
	au = as
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+152))
	af = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if af != 0 {
		c = af
		goto x
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto i
}
func Fn6709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aI, b, Q, l, R, y, S, z, T, A, U, B, aJ, aK, C int32
	var V, D, W, E, X, n, aL, aM, aN, F, aO, aP, Y, Z, G, H int32
	var aQ, I, J, f, g, aR, aS, aT, aU, aa, ab, o, K, L, N, ac int32
	var aV, ad, ae, e, aW, aX, af, ag, ah, ai, c, O, aj, ak, al, am int32
	var aY, h, aZ, a0, a1, a2, a3, p, an, ao, i, ap, aq, ar, as, at int32
	var au, d, q, av, aw, r, ax, ay, s, az, aA, j, t, a4, a5, a6 int32
	var u, aB, aC, v, aD, aE, w, aF, aG, aH, k int32
	var a7, a8, x int64
	_, _, _ = aN, aW, a6
	P = 0
	aI = m.G0
	b = aI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Q = m.G1
	a7 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == P {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	R = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45924
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29040
	aL = m.G16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, n+106331, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aH = m.G1
	Fn6255(m, aH+45853, 216, aH+2714)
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
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, t+106331, b+32)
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
	ab = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[89])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[90])))
	if ac < 1 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aV != 32 {
		goto o
	}
	ad = m.G1
	ae = ac + -1
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[90]))) = ae
	e = *(*int32)(unsafe.Add(a, uint32(ad+958820+ae<<2)+uint32(_consts[91])))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	aW = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
x:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
B:
	aY = m.G2
	h = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	p = Fn6695(m, aZ, aY+3510, a0, c, a1, a2, a3)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		d = p
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao == 0 {
		at = c
		au = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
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
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		k = d
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	Y = 3
	Z = l2 & Y
	if Z == Y {
		J = l2
		goto C
	}
	G = b + 80 + l2<<2
	H = 0
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if aQ == 0 {
		goto w
	}
	I = H + 1
	if Z^I != 3 {
		G = G + 4
		H = I
		goto D
	}
	J = l2 + I
C:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
E:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR == 0 {
		j = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aS != 0 {
		goto F
	}
	j = g + 1
	goto a
r:
	F = 0
	aO = m.G1
	aP = Fn6687(m, l3, R, b+64, F, b+80, l2, l, aO+45924, F)
	a = m.M
	if aP < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aJ = m.G1
	aK = Fn6687(m, l3, R, b+64, B, b+80, l2, l, aJ+45924, B)
	a = m.M
	if aK < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
F:
	aT = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aT == 0 {
		goto u
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aU == 0 {
		goto v
	}
	aa = g + 4
	if aa != 3 {
		f = f + 16
		g = aa
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	d = au
	goto f
i:
	ap = m.G1
	Fn6255(m, ap+45853, 216, ap+2714)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		d = 0
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	as = 0
	if ar != 0 {
		d = as
		goto f
	}
	at = i
	au = as
	goto p
o:
	aX = *(*int32)(unsafe.Add(a, uint32(o)+152))
	af = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if af != 0 {
		c = af
		goto x
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto i
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto i
}
func Fn6886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, aE, b, aF, v, w, F, x, aG, aH, g, q, aI, aJ, aK, r int32
	var G, y, H, aL, z, aM, i, I, s, aN, aO, aP, J, K, L, aQ int32
	var aR, aS, N, d, aT, O, aU, P, aV, aW, c, t, Q, R, S, aX int32
	var A, aY, j, T, U, aZ, a0, a1, V, e, a2, W, a3, X, a4, a5 int32
	var f, Y, Z, a6, a7, B, C, aa, ab, ac, ad, k, h, ae, af, ag int32
	var l, ah, ai, aj, ak, a8, a9, al, am, an, ao, ap, aq, ar, as, n int32
	var at, D, au, av, aw, ax, ay, az, aA, o, u, aB, aC, aD, p int32
	var ba int64
	_, _ = aK, aP
	E = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	aF = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == E {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 56714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 106951
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+106331, b)
	a = m.M
b:
	aD = m.G1
	Fn6255(m, aD+56698, 2250, aD+2714)
	a = m.M
	p = 0
c:
	m.G0 = b + 64
	return p
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if u == 0 {
		p = o
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		p = o
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = o
	goto c
a:
	aA = m.G1
	Fn6255(m, aA+56698, 2251, aA+2714)
	a = m.M
	o = 0
	goto k
d:
	aT = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[97])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if P == 0 {
		goto x
	}
	aV = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	c = aV
y:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto z
	}
	if 1073741823 < t {
		goto l
	}
	Q = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
A:
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[95])))
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[96])))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aX, A, aY)
	a = m.M
	if j == 0 {
		goto B
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	e = j
m:
	a2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[98])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if X == 0 {
		goto C
	}
	a4 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, e, W)
	a = m.M
	f = a4
D:
	if f == 0 {
		n = e
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = m.G32
	if a6 == a7 {
		goto E
	}
	k = f
	h = 0
	ae = b + 60
	af = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ag = 0
	l = Fn6235(m, k, ae, af, ag)
	a = m.M
	if h == ag {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto e
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto p
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	al = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if al == 0 {
		goto a
	}
	o = al
	goto k
G:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto H
	}
	aQ = m.G20
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, L, aR)
	a = m.M
	if aS == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	N = Fn6258(m, z)
	a = m.M
	if N == 0 {
		goto a
	}
	d = N
	goto d
I:
	if g == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
g:
	H = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	z = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aL, z, aM)
	a = m.M
	if i == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	d = i
	goto d
i:
	if l2 != 1 {
		goto w
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	y = r
	goto g
j:
	x = 0
	aG = m.G1
	aH = Fn6687(m, l3, l1+l2<<2, b+56, x, b+52, l2, v, aG+56714, x)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < x {
		goto I
	}
	if l2 != 0 {
		y = g
		goto g
	}
	if g != 0 {
		y = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 56714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 106951
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+106331, b+32)
	a = m.M
	goto b
v:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	goto j
x:
	aW = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	c = aW
	goto y
t:
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto a
n:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto h
	}
	D = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		av = D
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto h
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if n == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto a
	}
	az = n
	goto t
f:
	n = 0
	goto n
z:
	if 1073741823 < t {
		goto a
	}
	as = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto a
	}
	az = d
	goto t
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto M
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, U, a0)
	a = m.M
	if a1 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	V = Fn6258(m, A)
	a = m.M
	if V == 0 {
		goto f
	}
	e = V
	goto m
C:
	a5 = m.Env.PyObject_GetAttr(m, e, W)
	a = m.M
	f = a5
	goto D
E:
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	k = B
	h = C
	ae = b + 56
	af = 2
	goto F
}
func Fn6947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var R, aV, c, d, aW, aX, z, S, aY, aZ, a0, a1, T, A, a2, U int32
	var a3, a4, l, B, V, W, X, Y, C, Z, aa, r, ab, ac, ad, ae int32
	var D, a5, a6, a7, af, E, a8, ag, a9, ba, e, F, ah, bb, bc, ai int32
	var aj, ak, s, bd, al, be, t, G, u, v, am, o, b, j, i, bf int32
	var bg, an, bh, H, ao, I, ap, aq, J, K, ar, as, bi, bj, bk, at int32
	var au, av, aw, bl, w, ax, x, ay, az, aA, bm, L, bn, p, aB, aC int32
	var bo, bp, bq, aD, k, br, aE, aF, aG, n, aH, aI, bs, bt, q, aJ int32
	var aK, N, aL, aM, aN, aO, O, aP, aQ, y, aR, aS, P, Q, f, g int32
	var h, bu, aT, bv, aU int32
	R = 0
	aV = m.G0
	c = aV - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aW {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
		aU = R
	}
B:
	m.G0 = c + 16
	return aU
e:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = bv
	goto B
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto e
a:
	Fn6160(m, f)
	a = m.M
	Fn6160(m, g)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bu == 0 {
		goto c
	}
	Fn6696(m, 0)
	a = m.M
	aT = m.G1
	Fn6255(m, aT+24466, h, aT+2714)
	a = m.M
	goto c
f:
	f = 0
	g = P
	h = Q
	goto a
b:
	i = o
j:
	if j != 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bg = m.G11
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bf != bg {
		goto D
	}
	if an <= i {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bh+i<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(H)))
	if ao < 1073741824 {
		aq = ao
		J = H
		goto k
	}
	K = H
l:
	w = i + 1
	ax = K
E:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ax
	if x == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aA = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[95])))
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[100])))
	bn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bm, L, bn)
	a = m.M
	if p == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		k = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
	k = p
m:
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = m.Env.PyObject_IsInstance(m, br, k)
	a = m.M
	if aE != -1 {
		goto G
	}
	f = k
	g = b
	h = 3320
	goto a
n:
	a7 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[101])))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ag == 0 {
		goto H
	}
	a9 = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, E, af)
	a = m.M
	e = a9
I:
	F = 3319
	if e != 0 {
		goto J
	}
	f = 0
	g = 0
	h = F
	goto a
A:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = D
	if l2 == D {
		goto K
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	o = a6
	b = ae
	j = a5
	goto b
z:
	if l2 != 0 {
		goto n
	}
	ad = 0
	f = ad
	g = ad
	h = 3318
	goto a
y:
	aX = m.G5
	if l2 == aX {
		goto L
	}
	z = 0
	S = 3315
	if l2 == z {
		P = z
		Q = S
		goto f
	}
	aY = m.G1
	aZ = m.G16
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.Env.PyErr_SetString(m, a0, aY+38697)
	a = m.M
	P = z
	Q = S
	goto f
L:
	a1 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[102])))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	U = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if U == 0 {
		goto M
	}
	a3 = m.T0[U].(func(*base.Module, int32, int32) int32)(m, A, T)
	a = m.M
	l = a3
N:
	B = 0
	V = 3318
	if l == B {
		P = B
		Q = V
		goto f
	}
	W = Fn6866(m, l0, l, c+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if W == 1 {
		goto O
	}
	if W != 0 {
		f = 0
		g = B
		h = V
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto n
M:
	a4 = m.Env.PyObject_GetAttr(m, A, T)
	a = m.M
	l = a4
	goto N
O:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
K:
	f = D
	g = ae
	h = 3321
	goto a
H:
	ba = m.Env.PyObject_GetAttr(m, E, af)
	a = m.M
	e = ba
	goto I
J:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G11
	if ah == bb {
		goto P
	}
	bc = m.G13
	if ah != bc {
		goto Q
	}
P:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai <= 1073741823 {
		goto R
	}
	o = 0
	b = e
	j = 0
	goto b
q:
	if 1073741823 < G {
		o = t
		b = u
		j = v
		goto b
	}
	am = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		o = t
		b = u
		j = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = t
	b = u
	j = v
	goto b
Q:
	s = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if s != 0 {
		goto S
	}
	f = e
	g = 0
	h = F
	goto a
R:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	ak = 0
	t = ak
	G = aj
	u = e
	v = ak
	goto q
S:
	bd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bd)+112))
	if al == 0 {
		f = e
		g = s
		h = F
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	t = -1
	G = be
	u = s
	v = al
	goto q
r:
	f = 0
	g = b
	h = 3320
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto e
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		goto t
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
t:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		goto c
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = aw + 1
	goto c
C:
	ar = m.T0[j].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ar != 0 {
		w = i
		ax = ar
		goto E
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto d
	}
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = Fn6292(m, as, bj)
	a = m.M
	if bk != 0 {
		goto T
	}
	f = 0
	g = b
	h = 3319
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(J))) = aq + 1
	K = J
	goto l
D:
	if an <= i {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ap {
		K = I
		goto l
	}
	aq = ap
	J = I
	goto k
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
F:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto U
	}
	bo = m.G20
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, aC, bp)
	a = m.M
	if bq == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aD = Fn6258(m, L)
	a = m.M
	if aD == 0 {
		goto r
	}
	k = aD
	goto m
G:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	if aE == 0 {
		i = w
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aH + 1
V:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aI
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	q = m.Env.PyObject_VectorcallMethod(m, bt, c+4, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	N = 0
	aL = 3321
	if q == N {
		f = N
		g = b
		h = aL
		goto a
	}
	aM = Fn6866(m, l0, q, c+12)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	if aM == 1 {
		goto s
	}
	if aM != 0 {
		f = N
		g = b
		h = aL
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		goto x
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ
	if aQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = w
	goto j
	goto s
}
func Fn9153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aK, b, aL, D, E, O, F, aM, aN, j, y, aO, aP, aQ, z int32
	var P, o, Q, A, R, aR, S, T, p, aS, B, aT, aU, aV, U, V int32
	var aW, W, X, Y, Z, aa, ab, c, ac, ad, aX, G, aY, q, ae, af int32
	var aZ, a0, a1, ag, e, a2, a3, H, I, ah, ai, aj, ak, r, al, l int32
	var am, a4, d, an, ao, ap, aq, s, J, t, a5, a6, a7, a8, u, a9 int32
	var ba, K, L, ar, as, at, au, av, v, n, aw, f, ax, ay, az, aA int32
	var aB, aC, w, aD, aE, g, h, aF, i, k, aG, aH, C, aI, aJ, x int32
	var bb int64
	_, _, _ = aQ, aS, aV
	N = 0
	aK = m.G0
	b = aK - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aL = m.G1
	bb = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bb
	if l3 == N {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 22770
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 106951
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, B+106331, b)
	a = m.M
b:
	ab = m.G1
	Fn8845(m, ab+22760, 1182, ab+1770)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
c:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		x = i
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		x = i
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		x = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	x = i
	goto d
a:
	aF = m.G1
	Fn8845(m, aF+22760, h, aF+1770)
	a = m.M
	i = 0
	k = g
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ac + 1
v:
	ad = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[107])))
	G = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[108])))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aX, G, aY)
	a = m.M
	if q == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		e = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	e = q
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = m.G32
	if a2 == a3 {
		goto x
	}
	r = e
	al = b + 60
	l = 0
	am = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	d = Fn8833(m, r, al, am)
	a = m.M
	if l == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto m
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = 1183
	if d == 0 {
		g = c
		h = s
		goto a
	}
	J = 0
	t = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[109])))
	a6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[107])))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[111])))
	u = Fn8829(m, t+853608, J, a5, c, a6, a7, a8)
	a = m.M
	if u == J {
		goto z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G32
	if a9 == ba {
		goto A
	}
	av = b + 60
	v = d
	n = J
	aw = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	f = Fn8833(m, v, av, aw)
	a = m.M
	if n == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if f == 0 {
		g = c
		h = s
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= w {
		i = f
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 1
	if w == 1073741823 {
		i = f
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		i = f
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = f
	k = c
	goto c
p:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+152))
	W = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, A, 0)
	a = m.M
	if W != 0 {
		c = W
		goto k
	}
	X = 1182
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		h = X
		goto a
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	h = X
	goto a
C:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	Q = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[106])))
	if R < 1 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if aR != 12 {
		goto p
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[106]))) = T
	p = *(*int32)(unsafe.Add(a, uint32(S+982756+T<<2)+2976))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	aS = m.Env.PyObject_Init(m, p, A)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto k
h:
	if l2 != 1 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	o = z
	goto g
i:
	F = 0
	aM = m.G1
	aN = Fn9006(m, l3, l1+l2<<2, b+56, F, b+52, l2, D, aM+22770, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN < F {
		goto C
	}
	if l2 != 0 {
		o = j
		goto g
	}
	if j != 0 {
		o = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 22770
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 106951
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, y+106331, b+32)
	a = m.M
	goto b
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto i
w:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto q
	}
	aZ = m.G20
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, af, a0)
	a = m.M
	if a1 != 0 {
		goto F
	}
	g = c
	h = 1183
	goto a
q:
	ag = Fn8843(m, G)
	a = m.M
	if ag != 0 {
		e = ag
		goto l
	}
	g = c
	h = 1183
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
x:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
G:
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ai {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
H:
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
	r = H
	al = b + 56
	l = I
	am = 2
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		g = c
		h = s
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		g = c
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = c
	h = s
	goto a
A:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
I:
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
J:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	av = b + 56
	v = K
	n = L
	aw = 2
	goto B
}
func Fn9407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, b, H, aG, y, z, I, A, J, aH, aI, K, aJ, L, aK, N int32
	var B, aL, n, aM, aN, aO, o, O, P, p, Q, C, D, R, aP, S int32
	var aQ, T, q, r, c, U, d, V, aR, aS, aT, f, aU, W, X, Y int32
	var aV, aW, aX, s, Z, aa, ab, ac, ad, aY, aZ, t, ae, af, ag, ah int32
	var u, ai, a0, a1, a2, aj, a3, e, a4, a5, E, F, ak, al, am, an int32
	var g, j, ao, ap, aq, ar, as, at, au, av, a6, a7, a8, G, aw, ax int32
	var h, i, ay, v, k, az, aA, w, aB, aC, x, aD, aE, l int32
	var a9 int64
	_, _, _, _, _, _ = aO, aT, aU, aX, a2, a8
	aF = m.G0
	b = aF - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	H = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aG
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a9
	if l3 == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 54205
	aU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	W = f + 7696
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto x
	}
	X = 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto z
	}
	Y = f + 29040
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aV = m.G16
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, f+106331, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ab = m.G1
	Fn9189(m, ab+54170, 409, ab+3054)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
l:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		l = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		l = k
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aE
	if aE != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	l = k
	goto c
a:
	ay = m.G1
	Fn9189(m, ay+54170, h, ay+3054)
	a = m.M
	v = i
	k = 0
	goto l
B:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
C:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ad == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	t = m.Env.PyObject_VectorcallMethod(m, aZ, b+112, int32(-2147483645), int32(0))
	a = m.M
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
	if t != 0 {
		goto E
	}
	h = 410
	i = c
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
F:
	d = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if d != 0 {
		goto B
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 59139
	aR = m.G17
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, V+67398, b+32)
	a = m.M
	h = 410
	i = c
	goto a
i:
	switch l2 + -1 {
	case 0:
		C = 0
		goto o
	case 1:
		goto G
	default:
		goto u
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	aH = m.G1
	aI = Fn9340(m, l3, l1+l2<<2, b+112, b+104, l2, y, aH+54205)
	a = m.M
	if aI < 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K != 0 {
		B = K
		goto H
	}
	aJ = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < L {
		goto I
	}
	aK = m.G14
	*(*int32)(unsafe.Add(a, uint32(aK))) = L + 1
I:
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	B = N
H:
	if l2 != 0 {
		q = B
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aL != 0 {
		q = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n + 54205
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n + 106951
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, n+106331, b+80)
	a = m.M
	goto e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	goto j
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	goto k
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	if C != 0 {
		q = C
		goto d
	}
	aP = m.G14
	S = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < S {
		goto M
	}
	aQ = m.G14
	*(*int32)(unsafe.Add(a, uint32(aQ))) = S + 1
M:
	T = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	q = T
	goto d
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	C = p
	goto o
v:
	W = f + 8377
	goto w
x:
	X = 1
	goto y
z:
	Y = f + 106951
	goto A
p:
	h = 411
	i = t
	goto a
D:
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av + 8974
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, av+67398, b+48)
	a = m.M
	G = 410
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		h = G
		i = c
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		h = G
		i = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = G
	i = c
	goto a
E:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	u = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if u == 0 {
		ai = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + 7252
		a0 = m.G17
		a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
		a2 = m.Env.PyErr_Format(m, a1, ai+67398, b+64)
		a = m.M
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aj {
		e = u
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aj + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = a3
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a5 = m.G32
	if a4 == a5 {
		goto P
	}
	g = 0
	j = e
	ao = b + 116
	ap = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	aq = Fn9182(m, j, ao, ap)
	a = m.M
	if g == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto r
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if aq == 0 {
		goto p
	}
	v = t
	k = aq
	goto l
P:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = al + 1
S:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	g = F
	j = E
	ao = b + 112
	ap = 3
	goto Q
}
func Fn10233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, S, aJ, t, T, B, U, C, V, D, aK, aL, E, W, F int32
	var X, u, aM, aN, aO, G, aP, aQ, Y, H, I, Z, aR, aa, ab, J int32
	var k, l, aS, aT, aU, aV, ac, aW, ad, p, e, aX, ae, af, n, c int32
	var aY, ag, aZ, a0, a1, a2, a3, d, a4, a5, ah, a6, a7, a8, v, K int32
	var ai, aj, ak, al, am, q, an, ao, L, N, O, a9, ba, P, ap, bb int32
	var bc, Q, bd, be, R, g, aq, ar, as, at, au, bf, bg, o, bh, bi int32
	var w, av, aw, ax, h, i, j, ay, f, x, az, aA, aB, aC, r, y int32
	var bj, bk, bl, z, aD, aE, A, aF, aG, aH, s int32
	var bm int64
	_, _ = aO, bl
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	bm = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto l
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto m
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 96889
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29040
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, u+106331, b)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aH = m.G1
	Fn10013(m, aH+96862, 1000, aH+1036)
	a = m.M
	s = 0
g:
	m.G0 = b + 80
	return s
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 96889
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29040
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, y+106331, b+32)
	a = m.M
	goto e
w:
	r = k + 2
	goto c
x:
	r = k + 3
	goto c
h:
	aW = m.G1
	ad = 0
	p = 1001
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[117])))
	ae = m.Env.PySequence_Contains(m, e, aX)
	a = m.M
	if ad <= ae {
		goto y
	}
	af = 0
	h = p
	i = af
	j = af
a:
	Fn9980(m, i)
	a = m.M
	Fn9980(m, j)
	a = m.M
	ay = m.G1
	Fn10013(m, ay+96862, h, ay+1036)
	a = m.M
	f = ad
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if e == 0 {
		s = f
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		s = f
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		s = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = f
	goto g
n:
	Y = (2 - l2) & 3
	if Y == 0 {
		J = l2
		goto z
	}
	H = l2
	I = b + 72 + l2<<2
	Z = Y
A:
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if aR == 0 {
		r = H
		goto c
	}
	aa = H + 1
	ab = Z + -1
	if ab != 0 {
		H = aa
		I = I + 4
		Z = ab
		goto A
	}
	J = aa
z:
	if uint32(l2+1) < 3 {
		goto h
	}
	k = J
	l = b + 72 + J<<2
B:
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	if aS == 0 {
		r = k
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aT != 0 {
		goto C
	}
	r = k + 1
	goto c
t:
	G = 0
	aP = m.G1
	aQ = Fn10114(m, l3, T, b+56, G, b+72, l2, t, aP+96889, G)
	a = m.M
	if aQ < G {
		goto e
	}
	goto n
l:
	if l2 != 2 {
		goto v
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto h
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = 0
	aK = m.G1
	aL = Fn10114(m, l3, T, b+56, D, b+72, l2, t, aK+96889, D)
	a = m.M
	if aL < D {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
C:
	aU = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aU == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if aV == 0 {
		goto x
	}
	ac = k + 4
	if ac != 2 {
		k = ac
		l = l + 16
		goto B
	}
	goto h
y:
	if ae != 1 {
		goto o
	}
	n = 0
	c = Fn10228(m, e, n, n)
	a = m.M
	if c != 0 {
		goto H
	}
	h = p
	i = 0
	j = n
	goto a
o:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ax + 1
	f = e
	goto d
H:
	aY = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[118])))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if aZ == 0 {
		a0 = m.G1
		a1 = m.G19
		a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
		m.Env.PyErr_SetString(m, a2, a0+72101)
		a = m.M
		h = p
		i = c
		j = n
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	d = m.Env.PyLong_FromLong(m, a3)
	a = m.M
	if d == 0 {
		h = p
		i = c
		j = n
		goto a
	}
	a4 = m.G5
	if d != a4 {
		goto I
	}
	a5 = m.G5
	if c != a5 {
		goto p
	}
	g = 0
b:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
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
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if g == 0 {
		goto o
	}
	au = 1002
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[118])))
	o = m.Env.PyNumber_Add(m, bg, e)
	a = m.M
	if o != 0 {
		goto J
	}
	h = au
	i = 0
	j = n
	goto a
k:
	g = base.B2i32(R != 0)
	goto b
K:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = bd - be
	goto k
s:
	if 0 <= Q {
		g = Q
		goto b
	}
	h = p
	i = c
	j = d
	goto a
p:
	bb = m.Env.PyObject_RichCompare(m, c, d, int32(3))
	a = m.M
	bc = Fn10133(m, bb)
	a = m.M
	Q = bc
	goto s
I:
	if c == d {
		g = 0
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G25
	if ah == a6 {
		a7 = Fn10153(m, c, d)
		a = m.M
		Q = a7
		goto s
	}
	a8 = m.G27
	if ah != a8 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v != K {
		goto L
	}
	q = int32(uint32(v) >> 3)
M:
	an = 0
	if q == an {
		g = an
		goto b
	}
	if q == 1 {
		goto K
	}
	ao = q<<2 + 8
	L = c + ao
	N = q
	O = d + ao
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		R = P
		goto k
	}
	ap = -4
	if P == 0 {
		L = L + ap
		N = N + -1
		O = O + ap
		goto N
	}
	R = P
	goto k
L:
	ai = 3
	aj = v & ai
	if aj != K&ai {
		g = 1
		goto b
	}
	ak = 1
	al = 3
	am = int32(uint32(v) >> (uint(al) % 32))
	if base.B2i32(am-int32(uint32(K)>>(uint(al)%32)) != 0)&base.B2i32(aj != ak) != 0 {
		g = ak
		goto b
	}
	q = am
	goto M
J:
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[119])))
	w = m.Env.PyNumber_Add(m, o, bi)
	a = m.M
	if w == 0 {
		h = au
		i = 0
		j = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(av <= 1073741823) {
		f = w
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		f = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = w
	goto d
}
func Fn11030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, J, aH, o, K, w, L, x, N, y, aI, aJ, z, O, A int32
	var P, p, aK, aL, aM, B, aN, aO, Q, C, D, R, aP, S, T, E int32
	var e, f, aQ, aR, aS, aT, U, V, aU, F, aV, G, aW, i, W, X int32
	var aX, aY, aZ, Y, d, a0, Z, a1, aa, a2, a3, c, q, ab, a4, ac int32
	var a5, ad, a6, a7, g, a8, a9, H, I, ae, af, ag, ah, j, ai, h int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, k, r int32
	var ax, ay, s, az, aA, l, t, ba, bb, bc, u, aB, aC, v, aD, aE int32
	var aF, n int32
	var bd int64
	_, _ = aM, bc
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bd = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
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
	K = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56251
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29040
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, p+106331, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	aF = m.G1
	Fn10725(m, aF+56178, 842, aF+3421)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 56251
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29040
	ba = m.G16
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, t+106331, b+32)
	a = m.M
	goto c
v:
	l = e + 2
	goto b
w:
	l = e + 3
	goto b
f:
	V = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[122])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[123])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
	d = i
l:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[124])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto y
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	c = a2
z:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto A
	}
	if 1073741823 < q {
		goto m
	}
	ab = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	a4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[125])))
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ad == 0 {
		goto B
	}
	a6 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, F, ac)
	a = m.M
	g = a6
C:
	if g == 0 {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G32
	if a8 == a9 {
		goto E
	}
	j = c
	ai = b + 68
	h = 0
	aj = -2147483646
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	ak = 0
	al = Fn10717(m, j, ai, aj, ak)
	a = m.M
	if h == ak {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if al == 0 {
		goto a
	}
	k = al
G:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = k
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		n = k
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		n = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = k
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		E = l2
		goto H
	}
	C = l2
	D = b + 56 + l2<<2
	R = Q
I:
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if aP == 0 {
		l = C
		goto b
	}
	S = C + 1
	T = R + -1
	if T != 0 {
		C = S
		D = D + 4
		R = T
		goto I
	}
	E = S
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ == 0 {
		l = e
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 0 {
		goto K
	}
	l = e + 1
	goto b
s:
	B = 0
	aN = m.G1
	aO = Fn10914(m, l3, K, b+64, B, b+56, l2, o, aN+56251, B)
	a = m.M
	if aO < B {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = 0
	aI = m.G1
	aJ = Fn10914(m, l3, K, b+64, y, b+56, l2, o, aI+56251, y)
	a = m.M
	if aJ < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aS == 0 {
		goto v
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aT == 0 {
		goto w
	}
	U = e + 4
	if U != 2 {
		e = U
		f = f + 16
		goto J
	}
	goto f
a:
	aw = m.G1
	Fn10725(m, aw+56178, 843, aw+3421)
	a = m.M
	k = 0
	goto G
x:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aX = m.G20
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn10732(m, G)
	a = m.M
	if Y == 0 {
		goto a
	}
	d = Y
	goto l
y:
	a3 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	c = a3
	goto z
q:
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto a
D:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto a
	}
	av = c
	goto q
A:
	if 1073741823 < q {
		goto a
	}
	as = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as == 0 {
		av = d
		goto q
	}
	goto a
B:
	a7 = m.Env.PyObject_GetAttr(m, F, ac)
	a = m.M
	g = a7
	goto C
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
Q:
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
R:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	j = H
	ai = b + 64
	h = I
	aj = 3
	goto F
}
func Fn11044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, D, aC, n, E, u, F, v, G, w, aD, aE, x, H, y int32
	var I, o, aF, aG, aH, z, aI, aJ, J, A, B, K, aK, L, N, C int32
	var h, i, aL, aM, aN, aO, O, aP, P, d, c, aQ, Q, aR, aS, R int32
	var S, aT, T, U, V, W, aU, aV, f, X, Y, aW, Z, aX, aa, aY int32
	var aZ, ab, ac, ad, ae, a0, a1, g, af, ag, a2, ah, a3, ai, a4, a5 int32
	var aj, ak, al, am, an, ao, p, q, ap, aq, j, ar, e, as, at, au int32
	var av, k, r, a6, a7, a8, s, aw, ax, t, ay, az, aA, l int32
	var a9 int64
	_, _ = aH, a8
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	D = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a9 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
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
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 29040
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+106331, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	aA = m.G1
	Fn10725(m, aA+86574, 950, aA+3421)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 86808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 29040
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, r+106331, b+32)
	a = m.M
	goto c
t:
	k = h + 2
	goto a
u:
	k = h + 3
	goto a
f:
	aP = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[128])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aQ)+76))
	if Q == 0 {
		goto v
	}
	aR = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, d)
	a = m.M
	R = aR
w:
	S = 0
	if S <= R {
		goto x
	}
	j = 951
b:
	ar = m.G1
	Fn10725(m, ar+86574, j, ar+3421)
	a = m.M
	e = S
g:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		l = e
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		l = e
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = e
	goto e
l:
	J = (2 - l2) & 3
	if J == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 72 + l2<<2
	K = J
z:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if aK == 0 {
		k = A
		goto a
	}
	L = A + 1
	N = K + -1
	if N != 0 {
		A = L
		B = B + 4
		K = N
		goto z
	}
	C = L
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = C
	i = b + 72 + C<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		k = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto B
	}
	k = h + 1
	goto a
q:
	z = 0
	aI = m.G1
	aJ = Fn10914(m, l3, E, b+56, z, b+72, l2, n, aI+86808, z)
	a = m.M
	if aJ < z {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto s
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = 0
	aD = m.G1
	aE = Fn10914(m, l3, E, b+56, w, b+72, l2, n, aD+86808, w)
	a = m.M
	if aE < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto j
B:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto u
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto A
	}
	goto f
v:
	aS = m.Env.PyObject_SetAttr(m, c, P, d)
	a = m.M
	R = aS
	goto w
x:
	aT = m.G5
	if d != aT {
		goto G
	}
	T = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		e = T
		goto g
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = U + 1
	e = V
	goto g
G:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), int32(0))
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
	if f == 0 {
		j = 954
		goto b
	}
	aW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[130])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if aa == 0 {
		goto I
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, f)
	a = m.M
	ab = aY
J:
	if 0 <= ab {
		goto K
	}
	p = f
	q = 954
L:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		j = q
		goto b
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto b
I:
	aZ = m.Env.PyObject_SetAttr(m, c, Z, f)
	a = m.M
	ab = aZ
	goto J
K:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if g == 0 {
		j = 955
		goto b
	}
	a2 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[132])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if ai == 0 {
		goto N
	}
	a4 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, g)
	a = m.M
	aj = a4
O:
	if 0 <= aj {
		goto P
	}
	p = g
	q = 955
	goto L
N:
	a5 = m.Env.PyObject_SetAttr(m, c, ah, g)
	a = m.M
	aj = a5
	goto O
P:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		e = am
		goto g
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	e = ao
	goto g
}
func Fn12106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, O, aN, t, P, C, Q, D, R, aO, aP, E, S, F, T int32
	var u, aQ, aR, aS, aT, aU, U, G, H, V, aV, W, X, I, l, n int32
	var aW, aX, aY, aZ, Y, a0, Z, d, c, a1, aa, a2, a3, g, ab, J int32
	var ac, ad, ae, K, af, a4, ag, a5, ah, a6, a7, h, ai, aj, ak, al int32
	var L, am, a8, an, a9, ao, ba, bb, i, ap, aq, ar, as, N, at, bc int32
	var au, bd, av, be, bf, j, aw, ax, ay, az, bg, bh, v, aA, w, o int32
	var x, p, q, aB, aC, e, f, aD, aE, k, y, aF, aG, r, z, bi int32
	var bj, bk, A, aH, aI, B, aJ, aK, aL, s int32
	var bl int64
	_, _ = aS, bk
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bl = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto m
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 20359
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 29040
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+106331, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	aL = m.G1
	Fn11782(m, aL+20336, 743, aL+1278)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 20359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29040
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+106331, b+32)
	a = m.M
	goto d
v:
	r = l + 2
	goto a
w:
	r = l + 3
	goto a
g:
	a0 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[135])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto x
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	g = a2
y:
	ab = 745
	J = 0
	if g == J {
		x = ab
		goto h
	}
	ac = m.Env.PySequence_Contains(m, d, g)
	a = m.M
	if ac < 0 {
		p = g
		q = ab
		goto b
	}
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
	if ac != 1 {
		goto z
	}
	K = m.G26
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if af < 1073741824 {
		w = af
		o = K
		goto i
	}
	e = c
	f = K
c:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		k = f
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		k = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = f
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		s = k
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		s = k
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aG
	if aG != 0 {
		s = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = k
	goto f
o:
	U = (2 - l2) & 3
	if U == 0 {
		I = l2
		goto A
	}
	G = l2
	H = b + 72 + l2<<2
	V = U
B:
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if aV == 0 {
		r = G
		goto a
	}
	W = G + 1
	X = V + -1
	if X != 0 {
		G = W
		H = H + 4
		V = X
		goto B
	}
	I = W
A:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = I
	n = b + 72 + I<<2
C:
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if aW == 0 {
		r = l
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aX != 0 {
		goto D
	}
	r = l + 1
	goto a
s:
	aT = m.G1
	aU = Fn11968(m, l3, P, b+56, b+72, l2, t, aT+20359)
	a = m.M
	if aU < 0 {
		goto d
	}
	goto o
l:
	if l2 != 2 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	aO = m.G1
	aP = Fn11968(m, l3, P, b+56, b+72, l2, t, aO+20359)
	a = m.M
	if aP < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto o
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
D:
	aY = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aY == 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if aZ == 0 {
		goto w
	}
	Y = l + 4
	if Y != 2 {
		l = Y
		n = n + 16
		goto C
	}
	goto g
x:
	a3 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	g = a3
	goto y
b:
	Fn11741(m, p)
	a = m.M
	aB = m.G1
	Fn11782(m, aB+20336, q, aB+1278)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == 0 {
		k = J
		goto k
	}
	e = aC
	f = J
	goto c
h:
	p = 0
	q = x
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(o))) = w + 1
	e = c
	f = o
	goto c
z:
	a4 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[136])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ah == 0 {
		goto I
	}
	a6 = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	h = a6
J:
	ai = 746
	if h == 0 {
		x = ai
		goto h
	}
	aj = m.Env.PySequence_Contains(m, d, h)
	a = m.M
	if aj < 0 {
		p = h
		q = ai
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if aj != 1 {
		goto K
	}
	L = m.G26
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am < 1073741824 {
		w = am
		o = L
		goto i
	}
	e = c
	f = L
	goto c
I:
	a7 = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	h = a7
	goto J
K:
	a8 = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[135])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ao == 0 {
		goto L
	}
	ba = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	i = ba
M:
	ap = 747
	if i == 0 {
		x = ap
		goto h
	}
	aq = m.Env.PySequence_Contains(m, c, i)
	a = m.M
	if aq < 0 {
		p = i
		q = ap
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ar {
		goto q
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if aq != 1 {
		goto N
	}
	N = m.G26
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	if at < 1073741824 {
		w = at
		o = N
		goto i
	}
	e = c
	f = N
	goto c
L:
	bb = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	i = bb
	goto M
N:
	bc = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[136])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if av == 0 {
		goto O
	}
	be = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	j = be
P:
	aw = 748
	if j == 0 {
		x = aw
		goto h
	}
	ax = m.Env.PySequence_Contains(m, c, j)
	a = m.M
	if ax < 0 {
		p = j
		q = aw
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bg = m.G14
	bh = m.G26
	if ax == 1 {
		goto Q
	}
	v = bg
R:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= aA {
		e = c
		f = v
		goto c
	}
	w = aA
	o = v
	goto i
O:
	bf = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	j = bf
	goto P
Q:
	v = bh
	goto R
}
func Fn12108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, au, b, av, t, u, x, aw, ax, j, o, ay, az, aA, p, y int32
	var e, z, aB, A, aC, B, aD, q, aE, aF, aG, C, D, aH, f, E int32
	var aI, aJ, F, G, H, aK, r, v, I, c, aL, J, aM, K, aN, aO int32
	var d, aP, L, aQ, N, aR, O, P, Q, aS, R, S, aT, aU, T, aV int32
	var U, V, aW, W, X, aX, Y, aY, Z, aZ, aa, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, g, k, ab, ac, ad, ae, bb, bc, af, ag int32
	var ah, ai, aj, h, i, ak, al, am, an, ao, ap, aq, l, s, ar, as int32
	var at, n int32
	var bd int64
	_, _, _ = aA, aG, a8
	w = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	av = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	if l3 == w {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 54776
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 106951
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, q+106331, b+16)
	a = m.M
b:
	at = m.G1
	Fn11782(m, at+54687, 755, at+1278)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
m:
	if f != 0 {
		goto x
	}
	E = 0
	h = E
	i = E
d:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if i == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if h == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	aq = m.G1
	Fn11782(m, aq+54687, 757, aq+1278)
	a = m.M
	l = 0
y:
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
z:
	aH = m.Env.PyObject_GetAttr(m, e, A)
	a = m.M
	f = aH
	goto m
A:
	if j == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
B:
	aB = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[138])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if B == 0 {
		goto z
	}
	aD = m.T0[B].(func(*base.Module, int32, int32) int32)(m, e, A)
	a = m.M
	f = aD
	goto m
k:
	if l2 != 1 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	e = p
	goto h
l:
	aw = m.G1
	ax = Fn11968(m, l3, l1+l2<<2, b+72, b+68, l2, t, aw+54776)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ax < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto h
	}
	if j != 0 {
		e = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 54776
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 106951
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+106331, b+48)
	a = m.M
	goto b
v:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < x {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	goto l
x:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G27
	if aI != aJ {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F <= 1073741823 {
		goto F
	}
	c = f
i:
	aL = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[139])))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aM)+72))
	if K == 0 {
		goto G
	}
	aN = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	d = aN
H:
	if d != 0 {
		goto I
	}
	h = c
	i = 0
	goto d
o:
	if 1073741823 < v {
		c = r
		goto i
	}
	I = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		c = r
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = r
	goto i
E:
	H = m.Env.PyNumber_Long(m, f)
	a = m.M
	if H != 0 {
		goto J
	}
	h = 0
	i = f
	goto d
F:
	G = F + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	r = f
	v = G
	goto o
J:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	r = H
	v = aK
	goto o
G:
	aO = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	d = aO
	goto H
I:
	aP = m.G5
	if c == aP {
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = m.G27
	if L != aQ {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto L
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aR * (1 - N&3)
	if O != 0 {
		goto M
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		k = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	k = d
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	af = m.Env.PyObject_VectorcallMethod(m, bc, b+72, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if af != 0 {
		l = af
		goto y
	}
	goto e
a:
	if g == 0 {
		h = c
		i = d
		goto d
	}
	k = g
	goto p
K:
	a9 = m.G5
	ba = m.Env.PyNumber_Xor(m, a9, d)
	a = m.M
	g = ba
	goto a
j:
	W = *(*int32)(unsafe.Add(a, uint32(L)+48))
	if W == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+56))
	if X == 0 {
		goto f
	}
	aX = m.G39
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if aX != Y {
		g = Y
		goto a
	}
	aY = m.G39
	Z = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Z {
		goto f
	}
	aZ = m.G39
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aa
	if aa != 0 {
		goto f
	}
	a0 = m.G39
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 94
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, a5+106731, b)
	a = m.M
	h = c
	i = d
	goto d
u:
	aV = m.G27
	U = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	if U == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+56))
	if V == 0 {
		goto j
	}
	aW = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = aW
	goto a
L:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aU&1 == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	g = c
	goto a
M:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = aS * (1 - Q&3)
	if R != 0 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
	g = c
	goto a
N:
	aT = m.Env.PyLong_FromSsize_t(m, R^O)
	a = m.M
	g = aT
	goto a
}
func Fn12119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, aM, b, N, B, C, O, D, P, E, Q, aN, aO, R, aP, o int32
	var S, F, T, aQ, U, aR, V, G, aS, p, aT, aU, aV, q, W, X int32
	var r, Y, Z, s, aa, H, I, J, ab, aW, t, ac, K, aX, ad, aY int32
	var ae, f, g, af, u, L, ag, aZ, ah, ai, c, a0, h, a1, aj, ak int32
	var al, a2, a3, a4, v, am, an, w, ao, ap, aq, a5, ar, as, at, au int32
	var d, av, aw, ax, a6, j, a7, a8, a9, ba, bb, x, ay, az, k, aA int32
	var aB, aC, aD, aE, aF, e, y, aG, aH, z, aI, aJ, A, aK, aL, l int32
	var bc, bd, i int64
	_, _, _, _ = aV, a0, a1, a4
	n = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == n {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 17922
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	aj = h + 7696
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto x
	}
	ak = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto z
	}
	al = h + 29040
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	a2 = m.G16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+106331, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aq = m.G1
	Fn11782(m, aq+17899, 921, aq+1278)
	a = m.M
	l = 0
c:
	m.G0 = b + 96
	return l
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if y == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		l = e
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		l = e
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = e
	goto c
o:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	e = aF
	goto a
j:
	aA = m.G1
	Fn11782(m, aA+17899, 921, aA+1278)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		e = 0
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	aD = 0
	if aC != 0 {
		e = aD
		goto a
	}
	aE = k
	aF = aD
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
D:
	a6 = m.G2
	j = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	x = Fn11987(m, a7, a6+6740, a8, d, a9, ba, bb)
	a = m.M
	if x == 0 {
		k = d
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		e = x
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az == 0 {
		aE = d
		aF = x
		goto o
	}
	e = x
	goto a
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+152))
	ar = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if ar != 0 {
		d = ar
		goto p
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		k = as
		goto j
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	k = au
	goto j
d:
	af = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	if ag < 1 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if aZ != 52 {
		goto q
	}
	ah = m.G1
	ai = ag + -1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[145]))) = ai
	c = *(*int32)(unsafe.Add(a, uint32(ah+1024500+ai<<2)+4036))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	a0 = m.Env.PyObject_Init(m, c, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto p
k:
	switch l2 + -1 {
	case 0:
		H = 0
		I = n
		goto r
	case 1:
		Z = n
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
l:
	aN = m.G1
	aO = Fn11968(m, l3, l1+l2<<2, b+64, b+80, l2, B, aN+17922)
	a = m.M
	if aO < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R != 0 {
		F = R
		goto F
	}
	aP = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[143])))
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	F = o
F:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		G = T
		goto H
	}
	aQ = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < U {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = U + 1
I:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	G = V
H:
	if l2 != 0 {
		f = F
		g = G
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS != 0 {
		f = F
		g = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 17922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 106951
	aT = m.G16
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+106331, b+32)
	a = m.M
	goto e
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto l
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto m
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto n
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	if H != 0 {
		K = H
		goto N
	}
	aW = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[143])))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	K = t
N:
	if I != 0 {
		f = K
		g = I
		goto d
	}
	aX = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ad {
		goto P
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ad + 1
P:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = K
	g = ae
	goto d
s:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	H = s
	I = Z
	goto r
E:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	Z = r
	goto s
v:
	aj = h + 8377
	goto w
x:
	ak = 1
	goto y
z:
	al = h + 106951
	goto A
}
func Fn12418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, aU, b, G, i, H, I, X, J, Y, K, Z, L, aa, N, ab int32
	var aV, aW, ac, aX, ad, aY, ae, j, af, k, ag, l, ah, n, ai, o int32
	var aZ, O, a0, P, p, aj, ak, q, al, am, an, r, ao, Q, R, S int32
	var T, ap, U, aq, a1, ar, a2, as, V, s, at, W, t, au, d, a3 int32
	var av, aw, a4, a5, a6, e, f, g, a7, a8, u, v, ax, ay, w, az int32
	var aA, x, aB, aC, y, aD, aE, z, aF, aG, aH, A, a9, ba, bb, B int32
	var aI, aJ, C, aK, aL, D, aM, aN, E, aO, aP, F, aQ, aR, aS, h int32
	var aT, bc, bd, be int64
	_, _, _ = a3, a6, bb
	c = 0
	aU = m.G0
	b = aU - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	G = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = be
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == c {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto d
	}
	if H == 0 {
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 57970
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 29040
	a3 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto y
	}
	av = d + 7696
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	if l2 < 2 {
		goto A
	}
	aw = 5
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	a4 = m.G16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, d+106331, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	aS = m.G1
	Fn12330(m, aS+57957, 70, aS+2383)
	a = m.M
	h = 0
c:
	m.G0 = b + 128
	return h
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aI {
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ
	if aJ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 57970
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 29040
	a9 = m.G16
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, A+106331, b+32)
	a = m.M
	goto d
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	u = Fn12419(m, a7, a8, g, e, f)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		h = u
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		h = u
		goto c
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		h = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = u
	goto c
m:
	P = 0
	switch l2 + -2 {
	case 0:
		Q = P
		R = c
		S = P
		goto t
	case 1:
		am = P
		an = c
		goto u
	case 2:
		ak = c
		goto v
	case 3:
		goto C
	default:
		goto x
	}
n:
	aV = m.G1
	aW = Fn12408(m, l3, l1+l2<<2, b+64, b+96, l2, H, aV+57970)
	a = m.M
	if aW < 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		j = ac
		goto D
	}
	aX = m.G26
	ad = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ad {
		goto E
	}
	aY = m.G26
	*(*int32)(unsafe.Add(a, uint32(aY))) = ad + 1
E:
	ae = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	j = ae
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		l = af
		goto F
	}
	k = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	l = k
F:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah != 0 {
		o = ah
		goto H
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ai + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	o = n
H:
	if 1 < uint32(l2) {
		e = l
		f = o
		g = j
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aZ == 0 {
		aH = l2
		goto s
	}
	O = l2 + 1
	if O == 2 {
		e = l
		f = o
		g = j
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if a0 == 0 {
		aH = O
		goto s
	}
	e = l
	f = o
	g = j
	goto a
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto n
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto o
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto p
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto q
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	goto r
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto Q
	}
	a1 = m.G26
	ar = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ar {
		goto R
	}
	a2 = m.G26
	*(*int32)(unsafe.Add(a, uint32(a2))) = ar + 1
R:
	as = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = as
	V = as
Q:
	if Q != 0 {
		W = Q
		goto S
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+8))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	W = s
S:
	if R != 0 {
		e = W
		f = R
		g = V
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	e = W
	f = t
	g = V
	goto a
u:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	Q = am
	R = an
	S = r
	goto t
v:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	am = q
	an = ak
	goto u
C:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	ak = p
	goto v
y:
	av = d + 8377
	goto z
A:
	aw = 2
	goto B
}
func Fn12531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, b, D, ar, n, E, v, F, w, G, as, at, x, H, y, I int32
	var o, au, av, aw, ax, ay, J, z, A, K, az, L, N, B, f, g int32
	var aA, aB, aC, aD, O, h, i, C, P, Q, aE, aF, aG, p, c, R int32
	var aH, aI, aJ, S, T, aK, aL, q, U, V, W, X, j, d, Y, aM int32
	var aN, aO, Z, aa, aP, aQ, r, ab, ac, ad, ae, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, af, ag, e, ah, ai, aj, ak, k, s int32
	var a3, a4, a5, t, al, am, u, an, ao, ap, l int32
	var a6 int64
	_, _, _, _, _ = aw, aG, aJ, aO, a5
	aq = m.G0
	b = aq - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	D = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	a6 = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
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
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 73682
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 29040
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+106331, b+48)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	ap = m.G1
	Fn12453(m, ap+73653, 66, ap+2304)
	a = m.M
	l = 0
d:
	m.G0 = b + 160
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 73682
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 29040
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, s+106331, b+80)
	a = m.M
	goto b
s:
	k = f + 2
	goto a
t:
	k = f + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	P = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if P != 0 {
		goto u
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q + 73642
	aE = m.G17
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, Q+67398, b+16)
	a = m.M
v:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Fn12532(m, j, b+144, b+140, b+136)
	a = m.M
	Fn12454(m, j, b+156, b+152, b+148)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if d != 0 {
		goto w
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 46808
	aM = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, Y+67398, b)
	a = m.M
x:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12455(m, j, aX, aY, aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn12443(m, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn12443(m, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12443(m, a2)
	a = m.M
k:
	af = 70
y:
	ag = m.G1
	Fn12453(m, ag+73653, af, ag+2304)
	a = m.M
	e = 0
g:
	if i == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		l = e
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		l = e
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = e
	goto d
l:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto z
	}
	z = l2
	A = b + 128 + l2<<2
	K = J
A:
	az = *(*int32)(unsafe.Add(a, uint32(A)))
	if az == 0 {
		k = z
		goto a
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto A
	}
	B = L
z:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 128 + B<<2
B:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if aA == 0 {
		k = f
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aB != 0 {
		goto C
	}
	k = f + 1
	goto a
p:
	ax = m.G1
	ay = Fn12510(m, l3, E, b+112, b+128, l2, n, ax+73682)
	a = m.M
	if ay < 0 {
		goto b
	}
	goto l
i:
	if l2 != 2 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	as = m.G1
	at = Fn12510(m, l3, E, b+112, b+128, l2, n, as+73682)
	a = m.M
	if at < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	goto j
C:
	aC = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aC == 0 {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aD == 0 {
		goto t
	}
	O = f + 4
	if O != 2 {
		f = O
		g = g + 16
		goto B
	}
	goto e
u:
	p = Fn12516(m, P, i, h)
	a = m.M
	if p == 0 {
		goto v
	}
	c = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if c == 0 {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 46808
		aH = m.G17
		aI = *(*int32)(unsafe.Add(a, uint32(aH)))
		aJ = m.Env.PyErr_Format(m, aI, R+67398, b+32)
		a = m.M
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
H:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	q = m.Env.PyObject_VectorcallMethod(m, aL, b+112, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if q == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		e = p
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		e = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = p
	goto g
w:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
I:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	r = m.Env.PyObject_VectorcallMethod(m, aQ, b+112, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if r == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn12455(m, j, aR, aS, aT)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn12508(m, j, aU, aV, aW)
	a = m.M
	af = 68
	goto y
}
