//go:build !arm64 && !amd64

package p121

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p120"
	"unsafe"
)

func Fn353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aL, b, R, aM, S, C, D, T, E, U, aN, aO, V, q, W, F int32
	var aP, r, aQ, aR, aS, s, X, Y, t, Z, G, H, aa, u, ab, d int32
	var ac, g, ad, c, aT, ae, af, aU, j, I, h, aV, ag, ah, ai, aW int32
	var aX, aY, v, aj, ak, al, am, J, an, ao, ap, aq, k, ar, K, L int32
	var N, aZ, a0, O, as, a1, a2, a3, a4, P, a5, a6, l, at, w, n int32
	var au, av, aw, ax, Q, a7, ay, az, o, a8, i, aA, aB, a9, ba, x int32
	var y, z, aC, aD, aE, aF, bb, bc, bd, be, bf, f, aG, e, A, aH int32
	var aI, B, aJ, aK, p int32
	var bg int64
	_, _, _, _ = aS, aV, aY, bf
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	R = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	bg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bg
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto h
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 54299
	aV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto y
	}
	ag = h + 6388
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if l2 < 1 {
		goto A
	}
	ah = 2
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	if l2 < 1 {
		goto C
	}
	ai = h + 27185
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, h+122245, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	al = m.G1
	Fn256(m, al+54265, 22, al+3800)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if B == 0 {
		p = e
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		p = e
		goto e
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		p = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = e
	goto e
a:
	aG = m.G1
	Fn256(m, aG+54265, f, aG+3800)
	a = m.M
	e = 0
	goto b
o:
	bb = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	bc = m.G1
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, bc+64768, b+32)
	a = m.M
	f = 26
	goto a
E:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		e = x
		goto b
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		e = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = x
	goto b
p:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		f = y
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		f = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	f = y
	goto a
c:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if n == 0 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
	e = g
	goto b
f:
	n = base.B2i32(w < 1)
	goto c
k:
	if l != 0 {
		goto G
	}
	n = 1
	goto c
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = a5 - a6
	goto k
r:
	if 0 <= P {
		n = P
		goto c
	}
	y = 24
	z = c
	goto p
s:
	a3 = m.Env.PyObject_RichCompare(m, c, d, int32(1))
	a = m.M
	a4 = Fn356(m, a3)
	a = m.M
	P = a4
	goto r
I:
	a1 = m.G25
	if af != a1 {
		goto s
	}
	a2 = Fn355(m, c, d)
	a = m.M
	P = a2
	goto r
t:
	if k == 0 {
		n = ae
		goto c
	}
	if k == 1 {
		goto H
	}
	ar = k<<2 + 8
	K = d + ar
	L = k
	N = c + ar
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	O = aZ - a0
	if uint32(L) < 2 {
		l = O
		goto k
	}
	as = -4
	if O == 0 {
		K = K + as
		L = L + -1
		N = N + as
		goto J
	}
	l = O
	goto k
K:
	am = 3
	J = j & am
	an = I & am
	if uint32(J) <= uint32(an) {
		goto L
	}
	w = -1
	goto f
g:
	ac = 24
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ad = m.Env.PyObject_Size(m, g)
	a = m.M
	if ad == -1 {
		f = ac
		goto a
	}
	c = m.Env.PyLong_FromSsize_t(m, ad)
	a = m.M
	if c == 0 {
		f = ac
		goto a
	}
	aT = m.G5
	if c == aT {
		goto s
	}
	ae = 1
	if c == d {
		n = ae
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G24
	if af != aU {
		goto I
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j != I {
		goto K
	}
	k = int32(uint32(j) >> 3)
	goto t
l:
	switch l2 + -1 {
	case 0:
		G = 0
		goto u
	case 1:
		goto M
	default:
		goto x
	}
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
m:
	aN = m.G1
	aO = Fn354(m, l3, l1+l2<<2, b+72, b+88, l2, C, aN+54299)
	a = m.M
	if aO < 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V != 0 {
		F = V
		goto N
	}
	q = *(*int32)(unsafe.Add(a, uint32(S)+8))
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	F = q
N:
	if l2 != 0 {
		d = F
		goto g
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aP != 0 {
		d = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r + 54299
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r + 122704
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, r+122245, b+48)
	a = m.M
	goto h
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto m
w:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	goto n
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if G != 0 {
		d = G
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	d = u
	goto g
M:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	G = t
	goto u
y:
	ag = h + 6849
	goto z
A:
	ah = 1
	goto B
C:
	ai = h + 122704
	goto D
L:
	if !(uint32(an) <= uint32(J)) {
		w = 1
		goto f
	}
	ao = 3
	ap = int32(uint32(j) >> (uint(ao) % 32))
	aq = (ap - int32(uint32(I)>>(uint(ao)%32))) * (1 - J)
	if aq != 0 {
		w = aq
		goto f
	}
	k = ap
	goto t
G:
	if j&2 != 0 {
		goto U
	}
	at = l
V:
	w = at
	goto f
U:
	at = 0 - l
	goto V
F:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+56))
	if Q == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if a7 == 0 {
		goto o
	}
	ay = 26
	az = m.G5
	o = m.Env.PySlice_New(m, az, d, az)
	a = m.M
	if o == 0 {
		f = ay
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, g, o)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if i == 0 {
		f = ay
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	x = m.Env.PyNumber_Add(m, i, ba)
	a = m.M
	if x != 0 {
		goto E
	}
	y = 26
	z = i
	goto p
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, G, aE, w, x, H, y, I, aF, aG, J, aH, K, aI, L int32
	var z, aJ, o, aK, aL, aM, p, N, O, q, P, A, B, Q, aN, R int32
	var aO, aP, aQ, h, aR, S, T, U, aS, aT, aU, r, V, W, X, d int32
	var aV, Y, Z, aW, aX, aa, ab, ac, ad, ae, af, aY, C, aZ, j, ag int32
	var ah, a0, a1, a2, ai, e, a3, a4, k, l, aj, ak, D, E, al, am int32
	var g, f, s, t, an, c, ao, ap, aq, ar, as, a5, a6, at, au, F int32
	var av, aw, ax, ay, i, u, az, aA, v, aB, aC, n int32
	var a7 int64
	_, _, _ = aM, aR, aU
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	a7 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 58235
	aR = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	S = h + 6388
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto x
	}
	T = 2
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto z
	}
	U = h + 27185
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, h+122245, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = W
	if W != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	X = m.G1
	Fn412(m, X+58213, 59, X+3625)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		n = i
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		n = i
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		n = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = i
	goto c
a:
	ay = m.G1
	Fn412(m, ay+58213, 71, ay+3625)
	a = m.M
	i = 0
	goto f
o:
	af = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[6])))
	C = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aY, C, aZ)
	a = m.M
	if j == 0 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		e = j
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ag + 1
	e = j
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a4 = m.G27
	if a3 == a4 {
		goto C
	}
	g = e
	f = 0
	s = ae
	t = -2147483648
h:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = Fn409(m, g, s, t)
	a = m.M
	if f == an {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if c == 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = as + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	at = m.Env.PyObject_VectorcallMethod(m, a6, b+56, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto j
	}
	F = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aw = F
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto j
	}
	aw = av
E:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if at != 0 {
		i = at
		goto f
	}
	goto a
k:
	aV = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d != aV {
		goto F
	}
	ad = Y
	ae = b + 60
	goto o
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto r
	case 1:
		goto G
	default:
		goto u
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	aF = m.G1
	aG = Fn458(m, l3, l1+l2<<2, b+56, b+72, l2, w, aF+58235)
	a = m.M
	if aG < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		z = J
		goto H
	}
	aH = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K {
		goto I
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = K + 1
I:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	z = L
H:
	if l2 != 0 {
		d = z
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ != 0 {
		d = z
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 58235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, o+122245, b+32)
	a = m.M
	goto d
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto m
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if A != 0 {
		d = A
		goto k
	}
	aN = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < R {
		goto M
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = R + 1
M:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = aQ
	ae = b + 60
	goto o
G:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	A = q
	goto r
v:
	S = h + 6849
	goto w
x:
	T = 1
	goto y
z:
	U = h + 122704
	goto A
F:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aa = m.Env.PyObject_VectorcallMethod(m, aX, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if aa == 0 {
		goto a
	}
	i = aa
	goto f
B:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_GivenExceptionMatches(m, ah, a1)
	a = m.M
	if a2 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn414(m, C)
	a = m.M
	if ai == 0 {
		goto a
	}
	e = ai
	goto p
C:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ak + 1
R:
	D = 1
	E = b + 56
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		g = k
		f = l
		s = E
		t = D
		goto h
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		g = k
		f = l
		s = E
		t = D
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = k
	f = l
	s = E
	t = D
	goto h
}
func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aP, b, aQ, y, z, K, aR, aS, j, A, L, B, N, k, aT int32
	var O, P, aU, aV, aW, Q, R, C, S, D, v, n, T, U, aX, E int32
	var aY, o, V, W, aZ, a0, a1, X, c, Y, a2, F, a3, p, Z, aa int32
	var a4, a5, a6, ab, d, a7, a8, G, H, ac, ad, ae, af, q, l, ag int32
	var ah, ai, e, aj, ak, al, am, a9, ba, w, g, an, ao, ap, aq, bb int32
	var ar, I, bc, as, at, h, r, s, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, aG, i, f, aH, aI, aJ, aK, aL, t, x, aM, aN int32
	var aO, u int32
	var bd int64
	_ = aW
	J = 0
	aP = m.G0
	b = aP - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	aQ = m.G1
	bd = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bd
	if l3 == J {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y <= -1 {
		goto b
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 570
	aT = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	if -1 < l2 {
		goto y
	}
	O = k + 6849
z:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if -1 < l2 {
		goto A
	}
	P = k + 27185
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, k+122245, b)
	a = m.M
b:
	aO = m.G1
	Fn874(m, aO+527, 82, aO+1234)
	a = m.M
	u = 0
c:
	m.G0 = b + 32
	return u
k:
	U = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[9])))
	E = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[10])))
	aY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aX, E, aY)
	a = m.M
	if o == 0 {
		goto C
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		c = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
	c = o
l:
	Y = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[9])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[11])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a2, F, a3)
	a = m.M
	if p == 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		d = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Z + 1
	d = p
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G27
	if a7 == a8 {
		goto E
	}
	q = d
	l = 0
	ag = b + 28
	ah = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	ai = 0
	e = Fn864(m, q, ag, ah, ai)
	a = m.M
	if l == ai {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if e != 0 {
		goto G
	}
	i = c
	f = 0
d:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if f == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	aL = m.G1
	Fn874(m, aL+527, 87, aL+1234)
	a = m.M
	t = 0
H:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x == 0 {
		u = t
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		u = t
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		u = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	u = t
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	T = n
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = D + 1
	n = v
	goto e
I:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741824 <= S {
		n = C
		goto e
	}
	D = S
	v = C
	goto g
J:
	if j == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	switch l2 {
	case 0:
		goto K
	case 1:
		goto I
	default:
		goto x
	}
j:
	aR = m.G1
	aS = Fn959(m, l3, l1+l2<<2, b+24, b+20, l2, y, aR+570)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aS < 0 {
		goto J
	}
	if j != 0 {
		T = j
		goto k
	}
	A = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if L < 1073741824 {
		D = L
		v = A
		goto g
	}
	n = A
	goto e
w:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	goto j
K:
	B = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if N < 1073741824 {
		D = N
		v = B
		goto g
	}
	n = B
	goto e
y:
	O = k + 6388
	goto z
A:
	P = k + 122704
	goto B
C:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto M
	}
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, W, a0)
	a = m.M
	if a1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	X = Fn877(m, E)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto l
D:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto p
	}
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_GivenExceptionMatches(m, aa, a5)
	a = m.M
	if a6 != 0 {
		goto N
	}
	i = c
	f = 0
	goto d
p:
	ab = Fn877(m, F)
	a = m.M
	if ab != 0 {
		d = ab
		goto m
	}
	i = c
	f = 0
	goto d
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
E:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
O:
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
P:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	q = G
	l = H
	ag = b + 24
	ah = 2
	goto F
G:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G27
	if a9 != ba {
		goto Q
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
R:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ao + 1
S:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	bb = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[12])))
	if ar == 0 {
		goto T
	}
	at = b + 24
	h = ar
	r = w
	s = g
	au = 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
V:
	aw = m.Env.PyObject_Vectorcall(m, r, at, au, h)
	a = m.M
	if s == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto u
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if aw == 0 {
		goto a
	}
	t = aw
	goto H
T:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	i = w
	f = e
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	bc = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[12])))
	if as == I {
		i = c
		f = e
		goto d
	}
	at = b + 28
	h = as
	r = c
	s = I
	au = -2147483648
	goto U
}
func Fn2676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, Q, aD, o, R, C, S, D, T, E, aE, aF, F, U, G int32
	var V, p, aG, aH, aI, H, aJ, aK, W, I, J, X, aL, Y, Z, K int32
	var g, h, aM, aN, aO, aP, aa, c, ab, aQ, q, aR, aS, aT, aU, ac int32
	var L, aV, ad, aW, aX, d, ae, aY, N, aZ, af, a0, a1, a2, a3, r int32
	var ag, ah, s, a4, a5, j, k, ai, aj, t, i, ak, u, v, e, al int32
	var am, an, a6, ao, ap, aq, ar, w, O, P, as, f, x, at, au, y int32
	var av, aw, l, z, a7, a8, a9, A, ax, ay, B, az, aA, aB, n int32
	var ba int64
	_, _ = aI, a9
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Q = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	ba = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto l
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto m
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 13615
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, p+122245, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto f
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aA
	if aA != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
f:
	aB = m.G1
	Fn2452(m, aB+13606, 357, aB+2445)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 13615
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27185
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, z+122245, b+32)
	a = m.M
	goto b
u:
	l = g + 2
	goto a
v:
	l = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	q = 0
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[15])))
	aT = m.Env.PyObject_HasAttrWithError(m, c, aS)
	a = m.M
	switch aT + 1 {
	case 0:
		u = q
		v = 359
		e = q
		goto g
	case 1:
		goto x
	default:
	}
	i = Fn2603(m, c, aQ, 1)
	a = m.M
	if i != 0 {
		goto y
	}
	ak = 362
z:
	u = 0
	v = ak
	e = q
g:
	Fn2427(m, u)
	a = m.M
	al = m.G1
	Fn2452(m, al+13606, v, al+2445)
	a = m.M
	if e == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 0
	O = c
	P = a6
A:
	if 1073741823 < P {
		f = w
		goto i
	}
	as = P + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	if as != 0 {
		f = w
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	f = w
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		n = f
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		n = f
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		n = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = f
	goto d
n:
	W = (2 - l2) & 3
	if W == 0 {
		K = l2
		goto B
	}
	I = l2
	J = b + 72 + l2<<2
	X = W
C:
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	if aL == 0 {
		l = I
		goto a
	}
	Y = I + 1
	Z = X + -1
	if Z != 0 {
		I = Y
		J = J + 4
		X = Z
		goto C
	}
	K = Y
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = K
	h = b + 72 + K<<2
D:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if aM == 0 {
		l = g
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aN != 0 {
		goto E
	}
	l = g + 1
	goto a
r:
	H = 0
	aJ = m.G1
	aK = Fn2566(m, l3, R, b+56, H, b+72, l2, o, aJ+13615, H)
	a = m.M
	if aK < H {
		goto b
	}
	goto n
l:
	if l2 != 2 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = 0
	aE = m.G1
	aF = Fn2566(m, l3, R, b+56, E, b+72, l2, o, aE+13615, E)
	a = m.M
	if aF < E {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
E:
	aO = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aO == 0 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aP == 0 {
		goto v
	}
	aa = g + 4
	if aa != 2 {
		g = aa
		h = h + 16
		goto D
	}
	goto e
y:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto o
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		f = i
		goto i
	}
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	w = i
	O = i
	P = ar
	goto A
x:
	aU = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[16])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ad == 0 {
		goto J
	}
	aW = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	d = aW
K:
	ae = 360
	if d == 0 {
		ak = ae
		goto z
	}
	aY = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[17])))
	aZ = m.G5
	if N == aZ {
		goto L
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+84))
	a1 = m.G26
	if af == a1 {
		goto p
	}
	if a0&268435456 == 0 {
		goto p
	}
L:
	a2 = m.Env.PyNumber_Remainder(m, N, d)
	a = m.M
	r = a2
M:
	if r == 0 {
		u = d
		v = ae
		e = q
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	j = Fn2479(m, a5, b+60, -2147483647, s)
	a = m.M
	if j == s {
		t = s
		goto k
	}
	k = 0
	Fn2487(m, j, k, k)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		t = k
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		t = k
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = k
k:
	u = t
	v = 361
	e = r
	goto g
J:
	aX = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	d = aX
	goto K
p:
	a3 = m.Env.PyUnicode_Format(m, N, d)
	a = m.M
	r = a3
	goto M
}
func Fn3018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, b, I, aD, n, J, w, K, x, L, y, aE, aF, z, N, A int32
	var O, o, aG, aH, aI, B, aJ, aK, P, C, D, Q, aL, R, S, E int32
	var e, f, aM, aN, aO, aP, T, U, aQ, aR, aS, F, aT, i, V, W int32
	var aU, aV, aW, X, c, aX, Y, aY, Z, aZ, a0, d, p, aa, a1, a2 int32
	var G, H, ab, ac, ad, ae, j, g, af, ag, ah, q, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, h, r, at, au, s, av, aw, k, t int32
	var a3, a4, a5, u, ax, ay, v, az, aA, aB, l int32
	var a6 int64
	_, _ = aI, a5
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	a6 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 45399
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, o+122245, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	aB = m.G1
	Fn2709(m, aB+45386, 1425, aB+4148)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 45399
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, t+122245, b+32)
	a = m.M
	goto c
v:
	k = e + 2
	goto b
w:
	k = e + 3
	goto b
f:
	U = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	F = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	aT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aS, F, aT)
	a = m.M
	if i == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
	c = i
l:
	aX = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[22])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Z == 0 {
		goto y
	}
	aZ = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	d = aZ
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto A
	}
	if 1073741823 < p {
		goto m
	}
	aa = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G27
	if a1 == a2 {
		goto B
	}
	j = d
	g = 0
	af = b + 68
	ag = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ah = 0
	q = Fn2720(m, j, af, ag, ah)
	a = m.M
	if g == ah {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if q == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		h = ao
		goto p
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	h = aq
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		l = h
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		l = h
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto e
q:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto D
	}
	C = l2
	D = b + 56 + l2<<2
	Q = P
E:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aL == 0 {
		k = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto E
	}
	E = R
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = E
	f = b + 56 + E<<2
F:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == 0 {
		k = e
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aN != 0 {
		goto G
	}
	k = e + 1
	goto b
s:
	B = 0
	aJ = m.G1
	aK = Fn2835(m, l3, J, b+64, B, b+56, l2, n, aJ+45399, B)
	a = m.M
	if aK < B {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = 0
	aE = m.G1
	aF = Fn2835(m, l3, J, b+64, y, b+56, l2, n, aE+45399, y)
	a = m.M
	if aF < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
G:
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aO == 0 {
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aP == 0 {
		goto w
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto F
	}
	goto f
a:
	as = m.G1
	Fn2709(m, as+45386, 1431, as+4148)
	a = m.M
	h = 0
	goto p
x:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto L
	}
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, W, aV)
	a = m.M
	if aW == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	X = Fn2728(m, F)
	a = m.M
	if X == 0 {
		goto a
	}
	c = X
	goto l
y:
	a0 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	d = a0
	goto z
A:
	if 1073741823 < p {
		goto a
	}
	ar = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
B:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
M:
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
N:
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
	j = G
	g = H
	af = b + 64
	ag = 3
	goto C
}
func Fn3139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, n, H, w, I, x, J, aB, aC, y, K, z, L int32
	var o, aD, aE, aF, aG, aH, N, A, B, O, aI, P, Q, C, e, f int32
	var aJ, aK, aL, aM, R, S, aN, aO, aP, D, aQ, i, T, U, aR, aS int32
	var aT, V, c, aU, W, aV, X, aW, aX, d, p, Y, aY, aZ, E, F int32
	var Z, aa, ab, ac, j, g, ad, ae, a0, a1, q, af, ag, ah, ai, aj int32
	var ak, al, am, an, ao, ap, h, r, aq, ar, s, as, at, k, t, a2 int32
	var a3, a4, u, au, av, v, aw, ax, ay, l int32
	var a5 int64
	_, _ = aF, a4
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a5 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 112982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+122245, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ay = m.G1
	Fn3041(m, ay+112970, 104, ay+1693)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 112982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, t+122245, b+32)
	a = m.M
	goto c
v:
	k = e + 2
	goto b
w:
	k = e + 3
	goto b
f:
	S = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[25])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[26])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if i == 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	c = i
l:
	aU = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[27])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if X == 0 {
		goto y
	}
	aW = m.T0[X].(func(*base.Module, int32, int32) int32)(m, c, W)
	a = m.M
	d = aW
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto A
	}
	if 1073741823 < p {
		goto m
	}
	Y = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aZ = m.G27
	if aY == aZ {
		goto B
	}
	j = d
	g = 0
	ad = b + 64 | 4
	ae = -2147483645
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	q = Fn3071(m, j, ad, ae)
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
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto n
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if q == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	al = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		h = al
		goto p
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	h = an
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		l = h
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		l = h
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto e
q:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto D
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
E:
	aI = *(*int32)(unsafe.Add(a, uint32(B)))
	if aI == 0 {
		k = A
		goto b
	}
	P = A + 1
	Q = O + -1
	if Q != 0 {
		A = P
		B = B + 4
		O = Q
		goto E
	}
	C = P
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = C
	f = b + 56 + C<<2
F:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aJ == 0 {
		k = e
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aK != 0 {
		goto G
	}
	k = e + 1
	goto b
s:
	aG = m.G1
	aH = Fn3122(m, l3, H, b+64, b+56, l2, n, aG+112982)
	a = m.M
	if aH < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aB = m.G1
	aC = Fn3122(m, l3, H, b+64, b+56, l2, n, aB+112982)
	a = m.M
	if aC < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto k
G:
	aL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aL == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aM == 0 {
		goto w
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto F
	}
	goto f
a:
	ap = m.G1
	Fn3041(m, ap+112970, 108, ap+1693)
	a = m.M
	h = 0
	goto p
x:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto L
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
L:
	V = Fn3053(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
y:
	aX = m.Env.PyObject_GetAttr(m, c, W)
	a = m.M
	d = aX
	goto z
A:
	if 1073741823 < p {
		goto a
	}
	ao = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
M:
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	j = E
	g = F
	ad = b + 64
	ae = 4
	goto C
}
func Fn3485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, r, aC, s, t, F, u, G, v, H, w, I, aD, aE, J int32
	var aF, K, aG, L, g, aH, x, aI, y, aJ, j, N, z, A, O, B int32
	var P, C, Q, aK, R, aL, S, h, aM, T, U, aN, aO, aP, d, aQ int32
	var V, e, f, c, aR, W, aS, aT, X, Y, aU, Z, aV, aa, aW, aX int32
	var ab, aY, ac, aZ, ad, a0, a1, a2, a3, ae, af, ag, ah, D, ai, i int32
	var aj, ak, al, am, an, ao, ap, aq, E, k, a4, a5, a6, l, ar, as int32
	var n, at, au, o, av, aw, p, ax, ay, az, q int32
	var aA, a7, a8 int64
	_, _, _ = aM, aP, a6
	aB = m.G0
	b = aB - 112
	m.G0 = b
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aA
	r = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	a7 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	aM = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto v
	}
	T = h + 6388
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 3 {
		goto x
	}
	U = 4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, h+122245, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if n == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto e
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	az = m.G1
	Fn3370(m, az+89367, 262, az+3301)
	a = m.M
	q = 0
g:
	m.G0 = b + 112
	return q
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if l == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, k+122245, b+32)
	a = m.M
	goto c
a:
	aQ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[32])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aR)+76))
	if W == 0 {
		goto z
	}
	aS = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, f)
	a = m.M
	X = aS
A:
	Y = 0
	if Y <= X {
		goto B
	}
	D = 263
p:
	ai = m.G1
	Fn3370(m, ai+89367, D, ai+3301)
	a = m.M
	i = Y
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if f == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if e == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		q = i
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		q = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = i
	goto g
k:
	switch l2 + -3 {
	case 0:
		z = 0
		goto s
	case 1:
		goto C
	default:
		goto u
	}
l:
	aD = m.G1
	aE = Fn3462(m, l3, l1+l2<<2, b+64, b+96, l2, s, aD+92332)
	a = m.M
	if aE < 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		g = J
		goto D
	}
	aF = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < K {
		goto E
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = K + 1
E:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	g = L
D:
	if 2 < uint32(l2) {
		d = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aH != 0 {
		goto F
	}
	E = l2
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	goto m
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	goto n
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	goto o
F:
	x = l2 + 1
	if x == 3 {
		d = g
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b+96+x<<2)))
	if aI == 0 {
		E = x
		goto h
	}
	y = l2 + 2
	if y == 3 {
		d = g
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+96+y<<2)))
	if aJ == 0 {
		E = y
		goto h
	}
	d = g
	goto a
s:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	if z != 0 {
		d = z
		goto a
	}
	aK = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < R {
		goto N
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = R + 1
N:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	d = S
	goto a
C:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	z = j
	goto s
v:
	T = h + 6849
	goto w
x:
	U = 3
	goto y
z:
	aT = m.Env.PyObject_SetAttr(m, c, V, f)
	a = m.M
	X = aT
	goto A
B:
	aU = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[33])))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	if aa == 0 {
		goto P
	}
	aW = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, e)
	a = m.M
	ab = aW
Q:
	if 0 <= ab {
		goto R
	}
	D = 264
	goto p
P:
	aX = m.Env.PyObject_SetAttr(m, c, Z, e)
	a = m.M
	ab = aX
	goto Q
R:
	aY = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[34])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+76))
	if ad == 0 {
		goto S
	}
	a0 = m.G5
	a1 = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, c, ac, a0)
	a = m.M
	ae = a1
T:
	if 0 <= ae {
		goto U
	}
	D = 265
	goto p
S:
	a2 = m.G5
	a3 = m.Env.PyObject_SetAttr(m, c, ac, a2)
	a = m.M
	ae = a3
	goto T
U:
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto q
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto q
}
func Fn3601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 7291
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 122704
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+122245, b)
	a = m.M
b:
	at = m.G1
	Fn3370(m, at+7273, 1413, at+3301)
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
	Fn3370(m, aq+7273, 1414, aq+3301)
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
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[36])))
	y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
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
	ax = Fn3462(m, l3, l1+l2<<2, b+64, b+60, l2, w, aw+7291)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 7291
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[40])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[41])))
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
func Fn3607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ao, b, ap, v, w, B, aq, ar, g, o, as, at, au, p, C int32
	var d, D, E, av, aw, f, F, G, H, I, J, ax, ay, az, aA, aB int32
	var q, aC, aD, aE, K, L, aF, aG, c, N, O, j, aH, x, P, Q int32
	var aI, R, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var k, aX, y, z, S, aY, aZ, a0, T, e, a1, a2, U, r, V, a3 int32
	var a4, a5, a6, a7, W, s, X, Y, Z, aa, ab, ac, ad, ae, af, t int32
	var l, ag, ah, ai, aj, h, u, ak, al, am, n int32
	var a8 int64
	var a9, ba, bb, bc, bd, i, an float64
	_, _, _ = au, aB, aE
	A = 0
	ao = m.G0
	b = ao - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	ap = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a8
	if l3 == A {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q + 13264
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q + 122704
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, q+122245, b+16)
	a = m.M
b:
	am = m.G1
	Fn3370(m, am+13246, 1447, am+3301)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		n = h
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		n = h
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		n = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = h
	goto d
a:
	aj = m.G1
	Fn3370(m, aj+13246, 1448, aj+3301)
	a = m.M
	h = 0
	goto f
l:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto a
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto a
	}
	ai = l
	goto l
v:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[43])))
	c = m.T0[J].(func(*base.Module, int32, int32) int32)(m, f, aG)
	a = m.M
	if c == 0 {
		l = f
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G25
	if j != aH {
		goto w
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		Q = x
		goto x
	}
	P = x + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Q = P
x:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	y = c
	z = Q
y:
	if 1073741823 < z {
		goto n
	}
	S = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aZ = m.G25
	if aY == aZ {
		e = y
		goto z
	}
	a0 = Fn3610(m, b+84)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 < 0 {
		t = T
		goto h
	}
	e = T
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = m.G28
	if a1 != a2 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U <= r {
		goto o
	}
	if r <= U>>1 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(a3+r<<2))) = e
e:
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		h = ab
		goto f
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	h = ad
	goto f
C:
	if g == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
D:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aw, b+88, int32(-2147483647), E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto q
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	if I == 0 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J != 0 {
		goto v
	}
E:
	ax = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = m.G1
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, ay+64768, b)
	a = m.M
	l = f
	goto g
j:
	if l2 != 1 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	d = p
	goto i
k:
	aq = m.G1
	ar = Fn3462(m, l3, l1+l2<<2, b+88, b+80, l2, v, aq+13264)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ar < 0 {
		goto C
	}
	if l2 != 0 {
		d = g
		goto i
	}
	if g != 0 {
		d = g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 13264
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 122704
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+122245, b+48)
	a = m.M
	goto b
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto k
h:
	if t == 0 {
		goto a
	}
	l = t
	goto g
r:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto a
	}
	ai = c
	goto l
w:
	aI = m.G24
	if j != aI {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(R) {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = m.Env.PyFloat_FromDouble(m, base.F64_convert_i32_s(aJ*(1-R&3)))
	a = m.M
	k = aK
s:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	y = k
	z = aX
	goto y
J:
	aW = m.Env.PyNumber_Float(m, c)
	a = m.M
	k = aW
	goto s
c:
	if base.F64_ne(i, float64(-1)) != 0 {
		an = i
		goto K
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU != 0 {
		goto r
	}
	an = float64(-1)
K:
	aV = m.Env.PyFloat_FromDouble(m, an)
	a = m.M
	k = aV
	goto s
I:
	bd = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	i = bd
	goto c
H:
	aL = m.G26
	if j != aL {
		goto L
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aM&64 == 0 {
		goto M
	}
	aN = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+88)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a9 = Fn3608(m, c, aN, aO)
	a = m.M
	i = a9
	goto c
L:
	aP = m.G30
	if j != aP {
		goto N
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = Fn3608(m, c, c+16, aQ)
	a = m.M
	i = bb
	goto c
M:
	ba = Fn3609(m, c)
	a = m.M
	i = ba
	goto c
N:
	aR = m.G31
	if j != aR {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bc = Fn3608(m, c, aS, aT)
	a = m.M
	i = bc
	goto c
A:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	W = 0
	s = m.Env.PyObject_VectorcallMethod(m, a7, b+88, int32(-2147483646), W)
	a = m.M
	if s == W {
		t = e
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
o:
	a4 = m.Env.PyList_Append(m, d, e)
	a = m.M
	if -1 < a4 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	t = a5
	goto h
}
func Fn3630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, am, b, an, s, t, y, ao, ap, e, k, aq, ar, as, l, z int32
	var c, A, B, at, au, f, C, D, u, h, n, E, F, av, aw, i int32
	var G, H, v, ax, ay, I, az, aA, w, o, aB, aC, aD, J, K, aE int32
	var aF, L, aG, N, aH, aI, aJ, aK, d, O, P, aL, aM, Q, p, R int32
	var aN, aO, aP, S, q, T, U, V, W, aQ, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, j, ah, ai, g, aj, ak, al, r int32
	var aR int64
	_, _ = as, aD
	x = 0
	am = m.G0
	b = am - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	an = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aR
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
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, o+122245, b)
	a = m.M
a:
	al = m.G1
	Fn3370(m, al+65850, 1563, al+3301)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		r = g
		goto e
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = g
	goto e
f:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		g = j
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		g = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = j
	goto b
c:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto i
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	ae = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
		j = ae
		goto f
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = af + 1
	j = ag
	goto f
j:
	j = 0
	goto f
k:
	ab = m.G1
	Fn3370(m, ab+65850, 1565, ab+3301)
	a = m.M
	goto j
y:
	aa = m.G1
	Fn3370(m, aa+65850, 1564, aa+3301)
	a = m.M
	g = 0
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	Z = m.G1
	Fn3370(m, Z+65850, 1565, Z+3301)
	a = m.M
	goto j
n:
	aQ = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aQ {
		goto c
	}
	goto l
z:
	if 1073741823 < n {
		goto o
	}
	V = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	W = m.G1
	Fn3370(m, W+65850, 1564, W+3301)
	a = m.M
	g = 0
	goto b
p:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto q
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if d == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G28
	if aL != aM {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q <= p {
		goto n
	}
	if p <= Q>>1 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p + 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aN+p<<2))) = d
	goto c
r:
	aJ = m.G26
	aK = m.Env.PyObject_VectorcallDict(m, aJ, I, int32(-2147483645), int32(0))
	a = m.M
	d = aK
	goto p
s:
	aG = m.G26
	N = *(*int32)(unsafe.Add(a, uint32(aG+L)))
	if N == 0 {
		goto r
	}
	aH = m.G26
	aI = m.T0[N].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, I, -2147483645, 0)
	a = m.M
	d = aI
	goto p
C:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w)+85)))
	if aE&8 == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)+28))
	L = aF
	goto s
D:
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
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
E:
	B = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = m.Env.PyObject_VectorcallMethod(m, au, b+64, int32(-2147483646), int32(0))
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto t
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if f == 0 {
		goto y
	}
	u = 0
	h = Fn3380(m, f, u, u)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == u {
		goto z
	}
	if 1073741823 < n {
		goto u
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, aw, b+64, int32(-2147483646), int32(0))
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto v
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	v = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	I = b + 64 | 4
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	aA = m.G26
	w = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if az != w {
		goto C
	}
	L = 24
	goto s
g:
	if l2 != 1 {
		goto x
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		c = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	c = l
	goto d
h:
	ao = m.G1
	ap = Fn3462(m, l3, l1+l2<<2, b+64, b+60, l2, s, ao+65868)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap < 0 {
		goto D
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 65868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, k+122245, b+32)
	a = m.M
	goto a
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto h
A:
	aO = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = 0
	q = m.Env.PyObject_VectorcallMethod(m, aP, b+64, int32(-2147483646), S)
	a = m.M
	if q == S {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
}
func Fn3674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ay, b, az, y, z, D, aA, aB, h, t, aC, aD, aE, u, E int32
	var c, aF, F, aG, G, aH, v, aI, aJ, aK, H, I, aL, d, aM, J int32
	var aN, K, aO, aP, e, A, aQ, aR, L, w, N, aS, aT, aU, aV, O int32
	var x, P, Q, R, S, T, U, i, aW, V, aX, W, aY, aZ, X, Y int32
	var Z, a0, aa, a1, ab, a2, a3, f, a4, ac, a5, ad, a6, a7, g, ae int32
	var af, a8, ag, a9, ah, ba, bb, ai, aj, ak, al, am, an, ao, k, l int32
	var n, ap, aq, o, p, ar, as, j, at, B, au, q, r, av, aw, ax int32
	var s int32
	var bc int64
	_, _ = aE, aK
	C = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	az = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == C {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 52029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 122704
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, v+122245, b)
	a = m.M
a:
	ax = m.G1
	Fn3370(m, ax+52011, 1878, ax+3301)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
i:
	if d != 0 {
		goto u
	}
	j = 1879
b:
	at = m.G1
	Fn3370(m, at+52011, j, at+3301)
	a = m.M
	B = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if au == B {
		s = B
		goto c
	}
	q = au
	r = B
j:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		s = r
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aw
	if aw != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = r
	goto c
v:
	aL = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = aL
	goto i
w:
	if h == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	aF = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[48])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if G == 0 {
		goto v
	}
	aH = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aH
	goto i
g:
	if l2 != 1 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	c = u
	goto e
h:
	aA = m.G1
	aB = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, y, aA+52029)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < 0 {
		goto w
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 52029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 122704
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+122245, b+32)
	a = m.M
	goto a
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < D {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = D + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto h
u:
	aM = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[49])))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if K == 0 {
		goto z
	}
	aO = m.T0[K].(func(*base.Module, int32, int32) int32)(m, c, J)
	a = m.M
	e = aO
A:
	A = 1879
	if e != 0 {
		goto B
	}
	k = d
	l = 0
	n = A
f:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if l == 0 {
		j = n
		goto b
	}
	o = l
	p = n
l:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		j = p
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		j = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
	goto b
z:
	aP = m.Env.PyObject_GetAttr(m, c, J)
	a = m.M
	e = aP
	goto A
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = m.G28
	if aQ != aR {
		goto C
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L <= w {
		goto m
	}
	if w <= L>>1 {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w + 1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aS+w<<2))) = e
d:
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
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto o
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i != 0 {
		goto E
	}
	j = 1880
	goto b
C:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	O = 0
	x = m.Env.PyObject_VectorcallMethod(m, aV, b+56, int32(-2147483646), O)
	a = m.M
	if x == O {
		k = d
		l = e
		n = A
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
m:
	aT = m.Env.PyList_Append(m, d, e)
	a = m.M
	if aT < 0 {
		k = d
		l = e
		n = A
		goto f
	}
	goto d
E:
	aW = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[49])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if W == 0 {
		goto F
	}
	aY = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, i)
	a = m.M
	X = aY
G:
	if 0 <= X {
		goto H
	}
	o = i
	p = 1880
	goto l
F:
	aZ = m.Env.PyObject_SetAttr(m, c, V, i)
	a = m.M
	X = aZ
	goto G
H:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[49])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if ab == 0 {
		goto I
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	f = a2
J:
	if f != 0 {
		goto K
	}
	j = 1881
	goto b
I:
	a3 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	f = a3
	goto J
K:
	a4 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[41])))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ad == 0 {
		goto L
	}
	a6 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	g = a6
M:
	if g != 0 {
		goto N
	}
	o = f
	p = 1881
	goto l
L:
	a7 = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	g = a7
	goto M
N:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	a8 = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[41])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(a9)+76))
	if ah == 0 {
		goto O
	}
	ba = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, g)
	a = m.M
	ai = ba
P:
	aj = 0
	if aj <= ai {
		goto Q
	}
	k = g
	l = aj
	n = 1881
	goto f
O:
	bb = m.Env.PyObject_SetAttr(m, c, ag, g)
	a = m.M
	ai = bb
	goto P
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		q = c
		r = am
		goto j
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	q = c
	r = ao
	goto j
}
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aN, b, i, aO, D, O, c, P, e, Q, aP, aQ, aR, aS, R int32
	var aT, aU, aV, S, aW, aX, T, aY, U, V, W, X, l, Y, Z, aZ int32
	var a0, E, F, aa, ab, a1, u, v, r, G, H, d, ac, ad, s, a2 int32
	var w, a3, ae, af, x, a4, ag, ah, ai, j, I, a5, aj, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, q, n, bi, bj, k, ak, bk int32
	var bl, bm, J, al, am, o, bn, bo, an, bp, bq, ao, ap, aq, ar, as int32
	var p, at, au, av, aw, br, K, bs, L, ax, ay, y, az, aA, z, f int32
	var g, aB, aC, aD, aE, h, A, aF, aG, B, aH, aI, aJ, aK, N, bt int32
	var aL, t, aM int32
	_, _ = aR, aV
	C = 0
	aN = m.G0
	b = aN - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aO != 0 {
		aM = C
		goto t
	}
	D = 0
	if l2 == D {
		h = D
		goto b
	}
	O = 0
	c = m.Env.PyList_New(m, O)
	a = m.M
	if c == O {
		h = D
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto u
	}
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 115234
	aP = m.G41
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, Q+8717, b)
	a = m.M
	z = P
f:
	f = 0
	g = z
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto m
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		h = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		h = g
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = g
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	N = 0
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == N {
		t = N
		goto c
	}
	aL = m.G1
	Fn3879(m)
	a = m.M
	Fn3766(m, aL+35496, 231, aL+3044)
	a = m.M
	t = N
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3777(m, l0)
	a = m.M
	aM = t
t:
	m.G0 = b + 48
	return aM
u:
	aS = m.G5
	if e == aS {
		R = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 19817
		aT = m.G4
		aU = *(*int32)(unsafe.Add(a, uint32(aT)))
		aV = m.Env.PyErr_Format(m, aU, R+122409, b+16)
		a = m.M
		z = 0
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = m.G9
	aX = m.G1
	if S == aW {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[50])))
	aY = m.G33
	if S != aY {
		goto w
	}
v:
	U = m.Env.PyDict_Size(m, e)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		r = e
		G = U
		H = 1
		goto n
	}
	W = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = V + W
	r = e
	G = U
	H = W
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	if r != 0 {
		d = r
		ac = G
		ad = H
		goto o
	}
	z = 0
	goto f
o:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
x:
	a2 = Fn3871(m, d, ac, b+44, b+40, b+36, ad)
	a = m.M
	switch a2 + 1 {
	case 0:
		f = d
		g = s
		goto a
	case 1:
		goto y
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a3
	if w == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto j
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a4
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	if x == ag {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ai
	if ai != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a5 = m.G26
	if I != a5 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if aj < 1073741824 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	n = j
B:
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	k = m.Env.PyObject_Repr(m, bj)
	a = m.M
	if k != 0 {
		goto C
	}
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	f = d
	g = ak
	goto a
p:
	d = l
	ac = 0
	ad = X
	goto o
w:
	if T == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	X = 0
	l = m.Env.PyObject_VectorcallMethod(m, T, b+24, int32(-2147483647), X)
	a = m.M
	if l != 0 {
		goto E
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	z = Y
	goto f
d:
	r = u
	G = v
	H = 0
	goto n
D:
	a1 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	u = a1
	v = 0
	goto d
E:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aZ = m.G29
	if Z == aZ {
		goto p
	}
	a0 = m.G28
	if Z == a0 {
		goto p
	}
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	F = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		u = E
		v = F
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		u = E
		v = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = E
	v = F
	goto d
y:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		t = c
		goto c
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		t = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = c
	goto c
F:
	f = d
	g = p
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		f = d
		g = s
		goto a
	}
	n = q
	goto B
z:
	a7 = m.G24
	if I != a7 {
		goto G
	}
	a8 = m.G24
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	q = ba
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = a6
	goto e
G:
	bb = m.G25
	if I == bb {
		bc = m.G25
		bd = *(*int32)(unsafe.Add(a, uint32(bc)+44))
		be = m.T0[bd].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		q = be
		goto e
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[51])))
	bh = m.Env.PyObject_Format(m, j, bg)
	a = m.M
	q = bh
	goto e
C:
	bk = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[51])))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bm = m.G26
	if bl != bm {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	o = k
I:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	an = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ap = 25
	aq = 31
	ar = 2
	as = 7
	p = Fn3878(m, b+24, 3, bp+bq+1, ao<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(ao)>>(uint(ar)%32))&as|(an<<(uint(ap)%32)>>(uint(aq)%32)+int32(uint32(an)>>(uint(ar)%32))&as))
	a = m.M
	if p == 0 {
		f = d
		g = s
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br <= K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K + 1
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bs+K<<2))) = p
	y = 0
l:
	if y == 0 {
		goto x
	}
	goto F
H:
	J = m.Env.PyObject_Format(m, k, bk)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	if J == 0 {
		f = d
		g = s
		goto a
	}
	o = J
	goto I
J:
	L = m.Env.PyList_Append(m, c, p)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		y = L
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		y = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = L
	goto l
}
func Fn5231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, o, I, x, J, y, K, aC, aD, z, L, A, N int32
	var p, aE, aF, aG, aH, aI, O, B, C, P, aJ, Q, R, D, j, k int32
	var aK, aL, aM, aN, S, aO, T, aP, f, aQ, U, aR, aS, d, V, aT int32
	var aU, e, W, X, Y, aV, aW, Z, aa, ab, aX, E, q, ac, c, aY int32
	var ad, aZ, a0, F, ae, a1, a2, a3, a4, G, af, r, ag, ah, ai, aj int32
	var g, h, ak, al, am, an, ao, ap, aq, i, s, ar, as, t, at, au int32
	var l, u, a5, a6, a7, v, av, aw, w, ax, ay, az, n int32
	var a8 int64
	_, _ = aG, a7
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	a8 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	if l3 == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto m
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto n
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 114335
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+122245, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	az = m.G1
	Fn4944(m, az+114284, 524, az+3579)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 114335
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, u+122245, b+32)
	a = m.M
	goto c
x:
	l = j + 2
	goto a
y:
	l = j + 3
	goto a
f:
	aO = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[55])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if U == 0 {
		goto z
	}
	aR = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	d = aR
A:
	if d == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	e = m.Env.PyObject_VectorcallMethod(m, aU, b+56, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if e != 0 {
		goto C
	}
	Y = 0
	g = Y
	h = Y
b:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if g == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if h == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	aq = m.G1
	Fn4944(m, aq+114284, 524, aq+3579)
	a = m.M
	i = 0
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		n = i
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		n = i
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		n = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = i
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto D
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == 0 {
		l = B
		goto a
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto E
	}
	D = Q
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = D
	k = b + 72 + D<<2
F:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if aK == 0 {
		l = j
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aL != 0 {
		goto G
	}
	l = j + 1
	goto a
u:
	aH = m.G1
	aI = Fn5146(m, l3, I, b+56, b+72, l2, o, aH+114335)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aC = m.G1
	aD = Fn5146(m, l3, I, b+56, b+72, l2, o, aC+114335)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto n
G:
	aM = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aM == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aN == 0 {
		goto y
	}
	S = j + 4
	if S != 2 {
		j = S
		k = k + 16
		goto F
	}
	goto f
z:
	aS = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	d = aS
	goto A
C:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = m.G29
	if aV != aW {
		goto L
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z <= 1073741823 {
		goto M
	}
	c = e
l:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aY)+64))
	if ad == 0 {
		goto N
	}
	aZ = m.G1
	a0 = m.Env.Py_EnterRecursiveCall(m, aZ+12537)
	a = m.M
	if a0 == 0 {
		goto O
	}
	g = 0
	h = c
	goto b
r:
	if 1073741823 < E {
		c = q
		goto l
	}
	ac = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		c = q
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = q
	goto l
L:
	ab = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if ab != 0 {
		goto P
	}
	g = e
	h = 0
	goto b
M:
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	E = aa
	q = e
	goto r
P:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	E = aX
	q = ab
	goto r
s:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		i = r
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		i = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = r
	goto j
N:
	G = 0
	af = m.Env.PyObject_Call(m, d, c, G)
	a = m.M
	if af == G {
		g = G
		h = c
		goto b
	}
	r = af
	goto s
O:
	F = 0
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, c, F)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ae != 0 {
		r = ae
		goto s
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 != 0 {
		g = F
		h = c
		goto b
	}
	a2 = m.G1
	a3 = m.G16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.Env.PyErr_SetString(m, a4, a2+50997)
	a = m.M
	g = F
	h = c
	goto b
}
func Fn5383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aQ, b, aR, z, A, K, aS, aT, g, s, aU, aV, aW, t, L int32
	var h, N, aX, aY, O, P, u, aZ, a0, a1, Q, R, v, a2, S, T int32
	var U, c, B, i, j, a3, a4, V, a5, C, W, D, X, E, Y, F int32
	var Z, aa, a6, a7, a8, ab, ac, ad, ae, af, ag, d, ah, ai, aj, a9 int32
	var ak, ba, al, bb, bc, f, G, am, bd, an, be, ao, bf, bg, e, ap int32
	var aq, bh, bi, bj, bk, ar, as, at, au, av, bl, aw, bm, ax, bn, ay int32
	var bo, bp, az, aA, aB, aC, k, o, w, x, l, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, H, I, p, q, aM, aN, n, y, aO, aP, r int32
	var bq int64
	_, _ = aW, a1
	J = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	aR = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == J {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 9500
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122704
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, u+122245, b)
	a = m.M
a:
	T = m.G1
	Fn4944(m, T+9464, 2696, T+3579)
	a = m.M
	r = 0
b:
	m.G0 = b + 80
	return r
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		r = n
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		r = n
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		r = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = n
	goto b
d:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		n = q
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		n = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	n = q
	goto c
m:
	if H == 0 {
		n = I
		goto c
	}
	p = H
	q = I
	goto d
n:
	aL = m.G1
	Fn4944(m, aL+9464, aK, aL+3579)
	a = m.M
	H = aJ
	I = 0
	goto m
e:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if k == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if l == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	aJ = w
	aK = x
	goto n
p:
	aC = 0
	k = aC
	o = az
	w = aA
	x = aB
	l = aC
	goto e
q:
	i = 0
	j = U
z:
	if B != 0 {
		goto A
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = m.G28
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != a4 {
		goto B
	}
	if V <= j {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(a5+j<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if W < 1073741824 {
		E = C
		Y = W
		goto r
	}
	F = C
s:
	d = F
	ah = j + 1
C:
	if i == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	a9 = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[58])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if al == 0 {
		goto D
	}
	bb = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	f = bb
E:
	G = 2707
	am = 0
	if f != 0 {
		goto F
	}
	k = 0
	o = c
	w = d
	x = G
	l = am
	goto e
G:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if v != 0 {
		goto H
	}
	aJ = 0
	aK = 2706
	goto n
I:
	if g == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = m.G28
	if N == aX {
		goto J
	}
	aY = m.G29
	if N != aY {
		goto G
	}
J:
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		P = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
	P = 0
K:
	U = 0
	c = h
	B = P
	goto q
k:
	if l2 != 1 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	h = t
	goto j
l:
	aS = m.G1
	aT = Fn5146(m, l3, l1+l2<<2, b+64, b+76, l2, z, aS+9500)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT < 0 {
		goto I
	}
	if l2 != 0 {
		h = g
		goto j
	}
	if g != 0 {
		h = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 9500
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122704
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, s+122245, b+32)
	a = m.M
	goto a
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto l
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	if S != 0 {
		U = -1
		c = v
		B = S
		goto q
	}
	az = v
	aA = 0
	aB = 2706
	goto p
N:
	bl = m.G22
	aw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aw {
		goto O
	}
	bm = m.G22
	*(*int32)(unsafe.Add(a, uint32(bm))) = aw + 1
O:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = m.G22
	if 1073741823 < ax {
		p = d
		q = bn
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	bo = m.G22
	if ay != 0 {
		p = d
		q = bo
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bp = m.G22
	p = d
	q = bp
	goto d
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto t
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	ad = m.G21
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		ag = ad
		goto P
	}
	af = m.G21
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	ag = af
P:
	H = i
	I = ag
	goto m
A:
	Z = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if Z != 0 {
		d = Z
		ah = j
		goto C
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto f
	}
	a6 = m.G18
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = Fn4968(m, aa, a7)
	a = m.M
	if a8 != 0 {
		goto Q
	}
	az = c
	aA = i
	aB = 2706
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
	F = E
	goto s
B:
	if V <= j {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+16+j<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		F = D
		goto s
	}
	E = D
	Y = X
	goto r
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
D:
	bc = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	f = bc
	goto E
F:
	bd = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[59])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ao == 0 {
		goto R
	}
	bf = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	e = bf
S:
	if e != 0 {
		goto T
	}
	k = f
	o = c
	w = d
	x = G
	l = am
	goto e
R:
	bg = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	e = bg
	goto S
T:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bh = m.G22
	if e == bh {
		goto v
	}
	bi = m.G21
	if e == bi {
		goto v
	}
	bj = m.G5
	if e != bj {
		goto U
	}
v:
	bk = m.G22
	at = base.B2i32(e == bk)
V:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if at == 0 {
		i = d
		j = ah
		goto z
	}
	goto N
U:
	ar = 0
	as = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ar <= as {
		at = as
		goto V
	}
	k = ar
	o = c
	w = d
	x = G
	l = e
	goto e
}
func Fn5611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ay, b, az, x, y, E, aA, aB, g, s, aC, aD, aE, t, F int32
	var i, G, h, H, aF, aG, aH, u, aI, aJ, aK, I, J, K, aL, aM int32
	var L, f, N, O, aN, aO, aP, aQ, P, Q, j, aR, aS, c, z, R int32
	var aT, aU, aV, aW, aX, aY, d, S, T, aZ, a0, a1, U, k, V, W int32
	var a2, a3, A, B, X, Y, Z, aa, l, ab, C, ac, a4, a5, n, ad int32
	var ae, af, ag, ah, ai, aj, ak, o, al, am, v, an, ao, e, ap, aq int32
	var ar, as, at, p, q, au, av, w, aw, ax, r int32
	var a6 int64
	_, _, _, _ = aE, aH, aK, aV
	D = 0
	ay = m.G0
	b = ay - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	az = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	if l3 == D {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 71805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+122245, b+32)
	a = m.M
b:
	ap = m.G1
	Fn5488(m, ap+71739, 319, ap+3493)
	a = m.M
	r = 0
c:
	m.G0 = b + 128
	return r
h:
	if p == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		r = q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		r = q
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto c
i:
	at = m.G1
	Fn5488(m, at+71739, as, at+3493)
	a = m.M
	p = ar
	q = 0
	goto h
j:
	ar = aq
	as = 320
	goto i
t:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	L = 0
	f = m.Env.PyObject_VectorcallMethod(m, aM, b+112, int32(-2147483646), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if f == 0 {
		aq = L
		goto j
	}
	aN = m.G22
	if f == aN {
		goto l
	}
	aO = m.G21
	if f == aO {
		goto l
	}
	aP = m.G5
	if f != aP {
		goto v
	}
l:
	aQ = m.G22
	Q = base.B2i32(f == aQ)
w:
	if Q != 0 {
		goto x
	}
	j = 322
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62])))
	c = Fn5479(m, aS)
	a = m.M
	if c == 0 {
		e = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if z != 0 {
		goto y
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 63344
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, R+61685, b+16)
	a = m.M
	o = 0
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	v = 324
	if o == 0 {
		e = v
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		e = v
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = v
a:
	ar = f
	as = e
	goto i
A:
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if h != 0 {
		goto t
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 48097
	aF = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, H+61685, b)
	a = m.M
	aq = 0
	goto j
f:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	i = t
	goto e
g:
	aA = m.G1
	aB = Fn5583(m, l3, l1+l2<<2, b+112, b+96, l2, x, aA+71805)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB < 0 {
		goto A
	}
	if l2 != 0 {
		i = g
		goto e
	}
	if g != 0 {
		i = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 71805
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 122704
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+122245, b+64)
	a = m.M
	goto b
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	goto g
v:
	P = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= P {
		Q = P
		goto w
	}
	e = 321
	goto a
x:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
D:
	p = f
	q = i
	goto h
y:
	aW = m.G5
	if z != aW {
		d = z
		goto E
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[63])))
	d = aY
E:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
F:
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Fn5606(m, b+112, 3, a1+16, U<<25>>31+int32(uint32(U)>>2)&7)
	a = m.M
	if k == 0 {
		o = d
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G27
	if a2 == a3 {
		goto G
	}
	l = c
	ab = b + 104
	C = 0
	ac = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	n = Fn5481(m, l, ab, ac, 0)
	a = m.M
	Fn5468(m, C)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		e = j
		goto a
	}
	ah = 0
	Fn5525(m, n, ah, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		e = j
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = j
	goto a
G:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
I:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
J:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	l = A
	ab = b + 100
	C = B
	ac = 3
	goto H
}
func Fn5612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ay, b, az, x, y, E, aA, aB, g, s, aC, aD, aE, t, F int32
	var i, G, h, H, aF, aG, aH, u, aI, aJ, aK, I, J, K, aL, aM int32
	var L, f, N, O, aN, aO, aP, aQ, P, Q, j, aR, aS, c, z, R int32
	var aT, aU, aV, aW, aX, aY, d, S, T, aZ, a0, a1, U, k, V, W int32
	var a2, a3, A, B, X, Y, Z, aa, l, ab, C, ac, a4, a5, n, ad int32
	var ae, af, ag, ah, ai, aj, ak, o, al, am, v, an, ao, e, ap, aq int32
	var ar, as, at, p, q, au, av, w, aw, ax, r int32
	var a6 int64
	_, _, _, _ = aE, aH, aK, aV
	D = 0
	ay = m.G0
	b = ay - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	az = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	if l3 == D {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 71805
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	aI = m.G10
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, u+122245, b+32)
	a = m.M
b:
	ap = m.G1
	Fn5488(m, ap+71739, 330, ap+3493)
	a = m.M
	r = 0
c:
	m.G0 = b + 128
	return r
h:
	if p == 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		r = q
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		r = q
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	r = q
	goto c
i:
	at = m.G1
	Fn5488(m, at+71739, as, at+3493)
	a = m.M
	p = ar
	q = 0
	goto h
j:
	ar = aq
	as = 331
	goto i
t:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	L = 0
	f = m.Env.PyObject_VectorcallMethod(m, aM, b+112, int32(-2147483646), L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if f == 0 {
		aq = L
		goto j
	}
	aN = m.G22
	if f == aN {
		goto l
	}
	aO = m.G21
	if f == aO {
		goto l
	}
	aP = m.G5
	if f != aP {
		goto v
	}
l:
	aQ = m.G22
	Q = base.B2i32(f == aQ)
w:
	if Q == 0 {
		goto x
	}
	j = 333
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[62])))
	c = Fn5479(m, aS)
	a = m.M
	if c == 0 {
		e = j
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if z != 0 {
		goto y
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R + 63344
	aT = m.G11
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, R+61685, b+16)
	a = m.M
	o = 0
z:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	v = 335
	if o == 0 {
		e = v
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		e = v
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = v
a:
	ar = f
	as = e
	goto i
A:
	if g == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	h = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if h != 0 {
		goto t
	}
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 48097
	aF = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, H+61685, b)
	a = m.M
	aq = 0
	goto j
f:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	i = t
	goto e
g:
	aA = m.G1
	aB = Fn5583(m, l3, l1+l2<<2, b+112, b+96, l2, x, aA+71805)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aB < 0 {
		goto A
	}
	if l2 != 0 {
		i = g
		goto e
	}
	if g != 0 {
		i = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 71805
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 122704
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, s+122245, b+64)
	a = m.M
	goto b
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	goto g
v:
	P = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= P {
		Q = P
		goto w
	}
	e = 332
	goto a
x:
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
D:
	p = f
	q = i
	goto h
y:
	aW = m.G5
	if z != aW {
		d = z
		goto E
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[63])))
	d = aY
E:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
F:
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = Fn5606(m, b+112, 3, a1+13, U<<25>>31+int32(uint32(U)>>2)&7)
	a = m.M
	if k == 0 {
		o = d
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = m.G27
	if a2 == a3 {
		goto G
	}
	l = c
	ab = b + 104
	C = 0
	ac = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	n = Fn5481(m, l, ab, ac, 0)
	a = m.M
	Fn5468(m, C)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto o
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if n == 0 {
		e = j
		goto a
	}
	ah = 0
	Fn5525(m, n, ah, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		e = j
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = j
	goto a
G:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
I:
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Y + 1
J:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	l = A
	ab = b + 100
	C = B
	ac = 3
	goto H
}
func Fn5923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, I, az, o, J, w, K, x, L, y, aA, aB, z, N, A int32
	var O, p, aC, aD, aE, B, aF, aG, P, C, D, Q, aH, R, S, E int32
	var h, i, aI, aJ, aK, aL, T, aM, U, e, j, aN, V, aO, aP, d int32
	var W, X, aQ, aR, c, Y, F, Z, aa, ab, aS, aT, aU, aV, ac, ad int32
	var ae, af, ag, ah, ai, aj, aW, aX, aY, aZ, q, G, r, a0, a1, k int32
	var H, ak, al, f, am, s, an, ao, g, ap, aq, ar, as, l, t, a2 int32
	var a3, a4, u, at, au, v, av, aw, ax, n int32
	var a5 int64
	_, _ = aE, a4
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a5 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 27185
	aC = m.G10
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+122245, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ax = m.G1
	Fn5788(m, ax+95382, 282, ax+2753)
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
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, t+122245, b+32)
	a = m.M
	goto c
v:
	l = h + 2
	goto b
w:
	l = h + 3
	goto b
f:
	aM = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[71])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if V == 0 {
		goto x
	}
	aO = m.T0[V].(func(*base.Module, int32, int32) int32)(m, j, U)
	a = m.M
	d = aO
y:
	if d == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 1
z:
	X = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	c = m.Env.PyObject_VectorcallMethod(m, aR, b+56, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto h
	}
	F = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		aa = F
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z
A:
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if c == 0 {
		goto l
	}
	aS = m.G22
	if c == aS {
		goto m
	}
	aT = m.G21
	if c == aT {
		goto m
	}
	aU = m.G5
	if c != aU {
		goto B
	}
m:
	aV = m.G22
	ae = base.B2i32(c == aV)
C:
	if ae == 0 {
		goto n
	}
	af = m.Env.PySequence_Contains(m, c, e)
	a = m.M
	if 0 <= af {
		goto D
	}
	f = 285
a:
	am = m.G1
	Fn5788(m, am+95382, f, am+2753)
	a = m.M
	s = 0
E:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		g = s
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		g = s
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = s
i:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if e == 0 {
		n = g
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		n = g
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = g
	goto e
p:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
G:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		l = C
		goto b
	}
	R = C + 1
	S = Q + -1
	if S != 0 {
		C = R
		D = D + 4
		Q = S
		goto G
	}
	E = R
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = E
	i = b + 72 + E<<2
H:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if aI == 0 {
		l = h
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aJ != 0 {
		goto I
	}
	l = h + 1
	goto b
s:
	B = 0
	aF = m.G1
	aG = Fn5889(m, l3, J, b+56, B, b+72, l2, o, aF+95727, B)
	a = m.M
	if aG < B {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aA = m.G1
	aB = Fn5889(m, l3, J, b+56, y, b+72, l2, o, aA+95727, y)
	a = m.M
	if aB < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
I:
	aK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aK == 0 {
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aL == 0 {
		goto w
	}
	T = h + 4
	if T != 2 {
		h = T
		i = i + 16
		goto H
	}
	goto f
x:
	aP = m.Env.PyObject_GetAttr(m, j, U)
	a = m.M
	d = aP
	goto y
l:
	ad = m.G1
	Fn5788(m, ad+95382, 284, ad+2753)
	a = m.M
	g = 0
	goto i
B:
	ac = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ac {
		ae = ac
		goto C
	}
	f = 285
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	r = 287
	a0 = m.G4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	k = Fn5779(m, a1, b+60, -2147483647, G)
	a = m.M
	if k == G {
		f = r
		goto a
	}
	H = 0
	Fn5821(m, k, H, H, H)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		f = r
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = r
	goto a
D:
	if af != 1 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ai == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto q
	}
	aW = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	q = aW
r:
	if q != 0 {
		s = q
		goto E
	}
	f = 286
	goto a
q:
	if ah == 0 {
		goto N
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if aX != 0 {
		aY = Fn5924(m, c, e)
		a = m.M
		q = aY
		goto r
	}
N:
	aZ = Fn5925(m, c, e)
	a = m.M
	q = aZ
	goto r
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, az, b, c, aA, w, x, A, aB, aC, i, r, aD, aE, aF, s int32
	var B, d, C, e, t, aG, aH, aI, D, E, F, G, H, aJ, I, f int32
	var g, aK, y, J, aL, k, z, K, aM, j, L, N, O, P, aN, aO int32
	var aP, Q, R, aQ, aR, aS, l, n, S, T, U, V, h, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, aT, aU, u, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, o, v, as, at, au, av, aw, ax, ay, p int32
	var aV int64
	_, _ = aF, aI
	q = 0
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == q {
		p = q
		goto d
	}
	aA = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 61887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, t+122245, b)
	a = m.M
a:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ay = m.G1
	Fn6592(m, ay+61861, 142, ay+1845)
	a = m.M
	p = q
d:
	m.G0 = b + 80
	return p
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		p = o
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		p = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
	goto d
b:
	ar = m.G1
	Fn6592(m, ar+61861, 143, ar+1845)
	a = m.M
	o = 0
	goto e
x:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if g == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, aU, b+64, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if u == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		o = ao
		goto e
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	o = aq
	goto e
c:
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto u
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if e == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if h == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aa {
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
y:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = m.Env.PyDict_Size(m, c)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
z:
	aJ = m.Env.PyDict_Size(m, c)
	a = m.M
	if G != aJ {
		Q = F
		R = 0
		goto A
	}
	I = 0
	f = I
	g = I
B:
	aK = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if aK == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		k = y
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	k = aL
C:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		j = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j = aM
D:
	if g == 0 {
		goto j
	}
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
	if f == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	aN = m.G5
	if j == aN {
		goto E
	}
	aO = m.Env.PyDict_SetItem(m, e, k, j)
	a = m.M
	if aO != 0 {
		l = j
		n = k
		goto F
	}
E:
	aP = m.Env.PyDict_Size(m, c)
	a = m.M
	if G == aP {
		f = j
		g = k
		goto B
	}
	Q = j
	R = k
A:
	aQ = m.G1
	aR = m.G6
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+48271)
	a = m.M
	l = Q
	n = R
F:
	if n == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	if l == 0 {
		h = c
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		h = c
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		h = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = c
	goto c
G:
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
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
H:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto y
	}
	h = 0
	goto c
n:
	if l2 != 1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	d = s
	goto m
o:
	aB = m.G1
	aC = Fn6643(m, l3, l1+l2<<2, b+64, c, b+60, l2, w, aB+61887, 1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aC < 0 {
		goto G
	}
	if l2 != 0 {
		d = i
		goto m
	}
	if i != 0 {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 61887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+122245, b+32)
	a = m.M
	goto a
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto o
}
func Fn6848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aF, b, aG, w, x, J, aH, aI, h, r, aJ, aK, aL, s, K int32
	var i, L, aM, y, aN, l, N, t, aO, aP, aQ, O, P, Q, aR, aS int32
	var aT, R, S, e, aU, T, aV, U, aW, aX, f, u, V, aY, aZ, z int32
	var A, W, X, Y, Z, n, aa, j, ab, c, ac, ad, ae, af, ag, a0 int32
	var a1, a2, a3, ah, ai, aj, ak, B, a4, a5, g, a6, a7, C, D, al int32
	var am, an, ao, o, ap, E, aq, a8, a9, p, ar, as, F, at, au, av int32
	var aw, ax, ay, az, aA, aB, G, H, d, aC, k, v, aD, aE, q int32
	var ba int64
	_, _ = aL, aQ
	I = 0
	aF = m.G0
	b = aF - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aG = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == I {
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 52519
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+122245, b)
	a = m.M
b:
	S = m.G1
	Fn6726(m, S+52488, 251, S+1482)
	a = m.M
	q = 0
c:
	m.G0 = b + 64
	return q
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		q = k
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		q = k
		goto c
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		q = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	q = k
	goto c
a:
	aC = m.G1
	Fn6726(m, aC+52488, d, aC+1482)
	a = m.M
	k = 0
	goto d
e:
	aU = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[79])))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if U == 0 {
		goto u
	}
	aW = m.T0[U].(func(*base.Module, int32, int32) int32)(m, e, T)
	a = m.M
	f = aW
v:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto w
	}
	if 1073741823 < u {
		goto k
	}
	V = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aZ = m.G27
	if aY == aZ {
		goto x
	}
	n = f
	aa = b + 60
	j = 0
	ab = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	c = Fn6723(m, n, aa, ab)
	a = m.M
	if j == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	ag = 252
	if c == 0 {
		d = ag
		goto a
	}
	a0 = m.G22
	if c == a0 {
		goto m
	}
	a1 = m.G21
	if c == a1 {
		goto m
	}
	a2 = m.G5
	if c != a2 {
		goto z
	}
m:
	a3 = m.G22
	ai = base.B2i32(c == a3)
A:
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
	if ai != 0 {
		goto B
	}
	B = 253
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[80])))
	g = Fn6722(m, a5)
	a = m.M
	if g == 0 {
		d = B
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a7 = m.G27
	if a6 == a7 {
		goto C
	}
	o = g
	ap = b + 60
	E = 0
	aq = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	p = Fn6723(m, o, ap, aq)
	a = m.M
	Fn6709(m, E)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if p == 0 {
		d = B
		goto a
	}
	F = 0
	Fn6759(m, p, F, F, F)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		d = B
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	av = 253
	if au == 0 {
		G = av
		H = p
		goto g
	}
	d = av
	goto a
E:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto p
	}
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, Q, aS)
	a = m.M
	if aT != 0 {
		goto F
	}
	d = 252
	goto a
G:
	if h == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
h:
	L = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[77])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[78])))
	aN = *(*int32)(unsafe.Add(a, uint32(y)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aM, y, aN)
	a = m.M
	if l == 0 {
		goto E
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		e = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	e = l
	goto e
i:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	i = s
	goto h
j:
	aH = m.G1
	aI = Fn6817(m, l3, l1+l2<<2, b+56, b+52, l2, w, aH+52519)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aI < 0 {
		goto G
	}
	if l2 != 0 {
		i = h
		goto h
	}
	if h != 0 {
		i = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 52519
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 122704
	aJ = m.G10
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+122245, b+32)
	a = m.M
	goto b
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto j
p:
	R = Fn6733(m, y)
	a = m.M
	if R != 0 {
		e = R
		goto e
	}
	d = 252
	goto a
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
u:
	aX = m.Env.PyObject_GetAttr(m, e, T)
	a = m.M
	f = aX
	goto v
g:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = G
	goto a
w:
	if u <= 1073741823 {
		goto J
	}
	d = 252
	goto a
x:
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
K:
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = X + 1
L:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	n = z
	aa = b + 56
	j = A
	ab = 2
	goto y
M:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = ag
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	az = 252
	if ay == 0 {
		G = az
		H = c
		goto g
	}
	d = az
	goto a
z:
	ah = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ah < 0 {
		goto M
	}
	ai = ah
	goto A
B:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		k = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aw + 1
	k = i
	goto d
C:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
N:
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
O:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	o = C
	ap = b + 56
	E = D
	aq = 2
	goto D
J:
	aA = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	aB = 252
	if aA != 0 {
		d = aB
		goto a
	}
	G = aB
	H = e
	goto g
}
func Fn7294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+122245, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn7159(m, aw+104410, 101, aw+2508)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+122245, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[86])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[87])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if l == 0 {
		goto f
	}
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn7287(m, l3, L, b+64, b+80, l2, j, aD+105029)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn7287(m, l3, L, b+64, b+80, l2, j, ay+105029)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn7159(m, ah+104410, 105, ah+2508)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn7159(m, ag+104410, 106, ag+2508)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn7730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aK, b, aL, F, G, O, H, aM, aN, i, w, aO, aP, aQ, x int32
	var P, c, aR, Q, aS, R, aT, y, aU, aV, aW, S, T, aX, e, aY int32
	var aZ, a0, a1, U, V, W, X, Y, a2, Z, a3, aa, a4, a5, I, ab int32
	var a6, J, a7, s, ac, ad, a8, a9, ba, ae, d, bb, af, bc, ag, bd int32
	var be, z, t, A, f, bf, bg, ah, bh, ai, bi, bj, j, aj, bk, ak int32
	var al, g, am, an, K, ao, ap, aq, ar, bl, bm, bn, bo, n, as, at int32
	var au, av, aw, B, C, D, E, o, u, p, q, r, ax, ay, az, aA int32
	var aB, aC, aD, aE, h, aF, L, aG, k, l, aH, aI, aJ, v int32
	var bp int64
	_, _ = aQ, aW
	N = 0
	aK = m.G0
	b = aK - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	aL = m.G1
	bp = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	if l3 == N {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 48089
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 122704
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, y+122245, b)
	a = m.M
b:
	aJ = m.G1
	Fn7562(m, aJ+48063, 931, aJ+2283)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
l:
	if e != 0 {
		goto z
	}
	h = 944
a:
	aF = m.G1
	Fn7562(m, aF+48063, h, aF+2283)
	a = m.M
	L = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aG == L {
		v = L
		goto c
	}
	k = aG
	l = L
d:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		v = l
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = l
	goto c
A:
	aX = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	e = aX
	goto l
B:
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
f:
	aR = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[89])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if R == 0 {
		goto A
	}
	aT = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	e = aT
	goto l
j:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	c = x
	goto f
k:
	H = 0
	aM = m.G1
	aN = Fn7687(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aM+48089, H)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aN < H {
		goto B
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 48089
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122704
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, w+122245, b+32)
	a = m.M
	goto b
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto k
z:
	aY = m.G22
	if e == aY {
		goto m
	}
	aZ = m.G21
	if e == aZ {
		goto m
	}
	a0 = m.G5
	if e != a0 {
		goto E
	}
m:
	a1 = m.G22
	W = base.B2i32(e == a1)
F:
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
	if W != 0 {
		goto G
	}
	a2 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[92])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if aa == 0 {
		goto H
	}
	a4 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	I = a4
I:
	if I != 0 {
		k = c
		l = I
		goto d
	}
	h = 945
	goto a
g:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if o == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if p == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if q == 0 {
		h = r
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		h = r
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		h = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = r
	goto a
e:
	o = B
	u = C
	p = 0
	q = D
	r = E
	goto g
E:
	U = 0
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if U <= V {
		W = V
		goto F
	}
	B = U
	C = e
	D = 0
	E = 944
	goto e
G:
	ab = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[90])))
	J = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[91])))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, a6, J, a7)
	a = m.M
	if s == 0 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		d = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	d = s
p:
	bb = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[92])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ag == 0 {
		goto K
	}
	bd = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	z = bd
L:
	t = 948
	A = 0
	if z == A {
		aw = A
		goto q
	}
	f = m.Env.PyList_New(m, int32(1))
	a = m.M
	if f != 0 {
		goto M
	}
	o = 0
	u = d
	p = z
	q = A
	r = t
	goto g
H:
	a5 = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	I = a5
	goto I
J:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_GivenExceptionMatches(m, ad, a9)
	a = m.M
	if ba != 0 {
		goto N
	}
	h = 948
	goto a
r:
	ae = Fn7565(m, J)
	a = m.M
	if ae != 0 {
		d = ae
		goto p
	}
	h = 948
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
K:
	be = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	z = be
	goto L
q:
	B = 0
	C = d
	D = aw
	E = t
	goto e
M:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bf))) = z
	bg = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ai == 0 {
		goto O
	}
	bi = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	j = bi
P:
	if j == 0 {
		B = f
		C = d
		D = A
		E = t
		goto e
	}
	aj = 0
	bk = m.Env.PyList_Extend(m, f, j)
	a = m.M
	if aj <= bk {
		goto Q
	}
	o = f
	u = d
	p = aj
	q = j
	r = t
	goto g
O:
	bj = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	j = bj
	goto P
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto s
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	g = m.Env.PyList_AsTuple(m, f)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	K = 0
	if g == K {
		aw = K
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if aq == 0 {
		goto u
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto u
	}
	bl = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	n = bl
v:
	if n != 0 {
		goto R
	}
	B = g
	C = d
	D = K
	E = t
	goto e
u:
	if ap == 0 {
		goto S
	}
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if bm != 0 {
		bn = Fn7720(m, d, g)
		a = m.M
		n = bn
		goto v
	}
S:
	bo = Fn7721(m, d, g)
	a = m.M
	n = bo
	goto v
R:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto w
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		k = c
		l = n
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		k = c
		l = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = c
	l = n
	goto d
}
func Fn7776(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, Y, b, d, q, j, f, Z, aa, ab, ac, r, ad, ae, af, ag int32
	var s, ah, ai, aj, ak, t, al, am, an, ao, u, ap, aq, ar, as, v int32
	var at, au, av, aw, w, ax, ay, az, aA, x, aB, aC, aD, aE, y, aF int32
	var aG, aH, aI, z, aJ, aK, aL, aM, A, aN, aO, aP, k, B, aQ, c int32
	var aR, C, aS, D, aT, E, aU, F, aV, G, aW, H, aX, I, aY, J int32
	var aZ, a0, a1, K, a2, a3, l, L, N, g, a4, a5, a6, O, n, h int32
	var P, Q, R, S, a7, T, a8, o, i, U, V, a9, W, X int32
	var e, ba, bb, bc, bd, be, bf int64
	_ = a6
	p = 0
	Y = m.G0
	b = Y - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	d = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == p {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto d
	}
	if j == 0 {
		goto c
	}
	if l2 != 0 {
		goto e
	}
	f = 0
	Z = m.G1
	aa = Fn7687(m, l3, l1+l2<<2, b+32, f, b+80, f, j, Z+69161, f)
	a = m.M
	if aa < f {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab != 0 {
		goto j
	}
	ac = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < r {
		goto k
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = r + 1
k:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af != 0 {
		goto l
	}
	ag = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < s {
		goto m
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = s + 1
m:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj != 0 {
		goto n
	}
	ak = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < t {
		goto o
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = t + 1
o:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an != 0 {
		goto p
	}
	ao = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < u {
		goto q
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = u + 1
q:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar != 0 {
		goto r
	}
	as = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < v {
		goto s
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = v + 1
s:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
r:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av != 0 {
		goto t
	}
	aw = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < w {
		goto u
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = w + 1
u:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az != 0 {
		goto v
	}
	aA = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < x {
		goto w
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = x + 1
w:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD != 0 {
		goto x
	}
	aE = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < y {
		goto y
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = y + 1
y:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH != 0 {
		goto z
	}
	aI = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < z {
		goto A
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z + 1
A:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL != 0 {
		goto B
	}
	aM = m.G22
	A = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < A {
		goto C
	}
	aN = m.G22
	*(*int32)(unsafe.Add(a, uint32(aN))) = A + 1
C:
	aO = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+8))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
f:
	a7 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < T {
		goto E
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = T + 1
E:
	o = 0
F:
	i = *(*int32)(unsafe.Add(a, uint32(b+80+o)))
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
a:
	a9 = m.G5
	W = o + 4
	if W != 44 {
		o = W
		goto F
	}
	X = a9
G:
	m.G0 = b + 128
	return X
g:
	n = O
H:
	h = *(*int32)(unsafe.Add(a, uint32(b+80+n)))
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	R = n + 4
	if R != 44 {
		n = R
		goto H
	}
	S = m.G1
	Fn7562(m, S+69145, 1848, S+2283)
	a = m.M
	X = 0
	goto G
d:
	O = 0
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 69161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, g+122245, b)
	a = m.M
	O = N
	goto g
c:
	if l2 != 0 {
		goto e
	}
	aQ = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if c < 1073741824 {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
h:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
J:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
K:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
L:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
M:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
N:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
O:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
i:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = m.G22
	K = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < K {
		goto P
	}
	a2 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a2))) = K + 1
P:
	a3 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	l = *(*int32)(unsafe.Add(a, uint32(q)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	goto f
R:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	if 1073741815 < c {
		goto i
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c + 9
	goto i
S:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	if c != 1073741817 {
		goto R
	}
	goto O
T:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	if c < 1073741818 {
		goto S
	}
	goto N
U:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if c != 1073741819 {
		goto T
	}
	goto M
V:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	if c < 1073741820 {
		goto U
	}
	goto L
W:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if c != 1073741821 {
		goto V
	}
	goto K
X:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(D))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	if c < 1073741822 {
		goto W
	}
	goto J
I:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(C))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if c != 1073741823 {
		goto X
	}
	goto h
	goto h
}
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, E, aC, p, F, w, G, x, H, aD, aE, y, I, z, J int32
	var q, aF, aG, aH, aI, aJ, K, A, B, L, aK, N, O, C, h, i int32
	var aL, aM, aN, aO, P, j, c, Q, aP, R, aQ, S, aR, aS, d, aT int32
	var aU, k, e, T, U, V, W, aV, X, D, aW, Y, f, l, Z, n int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, g, an, ao int32
	var ap, aq, ar, r, as, at, au, av, o, s, aX, aY, aZ, t, aw, ax int32
	var u, ay, az, aA, v int32
	var a0 int64
	_, _ = aH, aZ
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
		goto j
	}
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 35916
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+122245, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aA = m.G1
	Fn7809(m, aA+35684, 85, aA+1441)
	a = m.M
	v = 0
h:
	m.G0 = b + 80
	return v
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 35916
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+122245, b+32)
	a = m.M
	goto d
v:
	o = h + 2
	goto a
w:
	o = h + 3
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	aP = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[101])))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if S == 0 {
		goto y
	}
	aR = m.T0[S].(func(*base.Module, int32, int32) int32)(m, j, R)
	a = m.M
	d = aR
z:
	if d == 0 {
		g = c
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = m.G27
	if aT != aU {
		goto A
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
B:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
C:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[102])))
	if X == 0 {
		goto D
	}
	f = X
	l = k
	Z = b + 56
	n = e
	aa = 1
E:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
F:
	ac = m.Env.PyObject_Vectorcall(m, l, Z, aa, f)
	a = m.M
	if n == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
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
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if ac == 0 {
		goto c
	}
	r = ac
G:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		v = r
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		v = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = r
	goto h
q:
	K = (2 - l2) & 3
	if K == 0 {
		C = l2
		goto H
	}
	A = l2
	B = b + 72 + l2<<2
	L = K
I:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if aK == 0 {
		o = A
		goto a
	}
	N = A + 1
	O = L + -1
	if O != 0 {
		A = N
		B = B + 4
		L = O
		goto I
	}
	C = N
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = C
	i = b + 72 + C<<2
J:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if aL == 0 {
		o = h
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aM != 0 {
		goto K
	}
	o = h + 1
	goto a
s:
	aI = m.G1
	aJ = Fn7913(m, l3, F, b+56, b+72, l2, p, aI+35916)
	a = m.M
	if aJ < 0 {
		goto d
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aD = m.G1
	aE = Fn7913(m, l3, F, b+56, b+72, l2, p, aD+35916)
	a = m.M
	if aE < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
K:
	aN = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aO == 0 {
		goto w
	}
	P = h + 4
	if P != 2 {
		h = P
		i = i + 16
		goto J
	}
	goto f
y:
	aS = m.Env.PyObject_GetAttr(m, j, R)
	a = m.M
	d = aS
	goto z
c:
	ar = m.G1
	Fn7809(m, ar+35684, 87, ar+1441)
	a = m.M
	r = 0
	goto G
b:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if d == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
P:
	g = c
	goto b
D:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		g = k
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = k
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[102])))
	if Y == D {
		goto P
	}
	f = Y
	l = c
	Z = b + 60
	n = D
	aa = -2147483648
	goto E
}
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, b, C, ay, l, D, u, E, v, F, az, aA, w, G, x, H int32
	var n, aB, aC, aD, aE, aF, I, y, z, J, aG, K, L, A, f, g int32
	var aH, aI, aJ, aK, N, h, O, P, aL, aM, e, Q, R, aN, S, aO int32
	var T, aP, aQ, c, o, U, aR, V, aS, W, aT, aU, X, aV, aW, aX int32
	var aY, Y, Z, d, aa, ab, ac, ad, aZ, a0, ae, af, B, ag, ah, ai int32
	var aj, ak, al, am, an, i, p, ao, ap, q, aq, ar, j, r, a1, a2 int32
	var a3, s, as, at, t, au, av, aw, k int32
	var a4 int64
	_, _ = aD, a3
	ax = m.G0
	b = ax - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	C = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	a4 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == 0 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
		goto k
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto l
	case 2:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 63108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+122245, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aw = m.G1
	Fn8000(m, aw+63068, 2367, aw+3548)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 63108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, r+122245, b+32)
	a = m.M
	goto c
u:
	j = f + 2
	goto b
v:
	j = f + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = O + 1
w:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = m.Env.PyObject_VectorcallMethod(m, aM, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if e == 0 {
		goto a
	}
	aN = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[106])))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if T == 0 {
		goto x
	}
	aP = m.T0[T].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	c = aP
y:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto z
	}
	if 1073741823 < o {
		goto n
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	aR = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[107])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+64))
	if W == 0 {
		goto A
	}
	aT = m.G1
	aU = m.Env.Py_EnterRecursiveCall(m, aT+12537)
	a = m.M
	if aU != 0 {
		goto h
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		d = X
		goto o
	}
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV != 0 {
		goto h
	}
	aW = m.G1
	aX = m.G16
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	m.Env.PyErr_SetString(m, aY, aW+50997)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto a
	}
	am = c
B:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a:
	an = m.G1
	Fn8000(m, an+63068, 2376, an+3548)
	a = m.M
	i = 0
C:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		k = i
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		k = i
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = i
	goto e
p:
	I = (2 - l2) & 3
	if I == 0 {
		A = l2
		goto D
	}
	y = l2
	z = b + 72 + l2<<2
	J = I
E:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if aG == 0 {
		j = y
		goto b
	}
	K = y + 1
	L = J + -1
	if L != 0 {
		y = K
		z = z + 4
		J = L
		goto E
	}
	A = K
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = A
	g = b + 72 + A<<2
F:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if aH == 0 {
		j = f
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aI != 0 {
		goto G
	}
	j = f + 1
	goto b
r:
	aE = m.G1
	aF = Fn8137(m, l3, D, b+56, b+72, l2, l, aE+63108)
	a = m.M
	if aF < 0 {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	az = m.G1
	aA = Fn8137(m, l3, D, b+56, b+72, l2, l, az+63108)
	a = m.M
	if aA < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto l
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aJ == 0 {
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aK == 0 {
		goto v
	}
	N = f + 4
	if N != 2 {
		f = N
		g = g + 16
		goto F
	}
	goto f
x:
	aQ = m.Env.PyObject_GetAttr(m, e, S)
	a = m.M
	c = aQ
	goto y
z:
	if 1073741823 < o {
		goto a
	}
	aj = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto a
	}
	am = e
	goto B
o:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
L:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ae = m.Env.PyObject_VectorcallMethod(m, a0, b+56, int32(-2147483647), ad)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto j
	}
	B = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		ah = B
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag
M:
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if ae == 0 {
		goto a
	}
	i = ae
	goto C
A:
	Y = 0
	Z = m.Env.PyObject_Call(m, c, V, Y)
	a = m.M
	if Z == Y {
		goto h
	}
	d = Z
	goto o
}
func Fn8350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, aS, b, i, aT, D, Q, c, R, e, S, aU, aV, aW, aX, T int32
	var aY, aZ, a0, U, a1, a2, V, a3, W, X, Y, Z, l, aa, ab, a4 int32
	var a5, E, F, ac, ad, a6, s, t, o, G, H, d, ae, af, u, a7 int32
	var v, a8, ag, ah, w, a9, ai, aj, I, ak, ba, J, bb, p, al, am int32
	var bc, bd, be, an, f, bf, bg, x, K, ao, ap, aq, ar, q, as, at int32
	var au, bh, bi, y, av, aw, ax, ay, az, g, L, aA, bj, aB, bk, N int32
	var bl, O, aC, aD, z, aE, aF, n, j, k, aG, aH, aI, aJ, h, A int32
	var aK, aL, B, aM, aN, aO, aP, P, bm, aQ, r, aR int32
	_, _ = aW, a0
	C = 0
	aS = m.G0
	b = aS - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aT != 0 {
		aR = C
		goto t
	}
	D = 0
	if l2 == D {
		h = D
		goto a
	}
	Q = 0
	c = m.Env.PyList_New(m, Q)
	a = m.M
	if c == Q {
		h = D
		goto a
	}
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R
	e = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if e != 0 {
		goto u
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 115234
	aU = m.G41
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, S+8717, b)
	a = m.M
	n = R
b:
	j = n
	k = 0
c:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto m
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if j == 0 {
		h = k
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		h = k
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = k
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto f
	}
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if B == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	P = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bm == P {
		r = P
		goto d
	}
	aQ = m.G1
	Fn8151(m)
	a = m.M
	Fn8000(m, aQ+35496, 2987, aQ+3548)
	a = m.M
	r = P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8013(m, l0)
	a = m.M
	aR = r
t:
	m.G0 = b + 48
	return aR
u:
	aX = m.G5
	if e == aX {
		T = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 19817
		aY = m.G4
		aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
		a0 = m.Env.PyErr_Format(m, aZ, T+122409, b+16)
		a = m.M
		n = 0
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = m.G9
	a2 = m.G1
	if U == a1 {
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[109])))
	a3 = m.G33
	if U != a3 {
		goto w
	}
v:
	W = m.Env.PyDict_Size(m, e)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if X <= 1073741823 {
		goto x
	}
	o = e
	G = 1
	H = W
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o != 0 {
		d = o
		ae = G
		af = H
		goto o
	}
	n = 0
	goto b
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
y:
	a7 = Fn8157(m, d, af, b+44, b+40, b+36, ae)
	a = m.M
	switch a7 + 1 {
	case 0:
		j = d
		k = u
		goto c
	case 1:
		goto z
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = a8
	if v == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = a9
	if w == 0 {
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ai {
		goto j
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	ak = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[110])))
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[111])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if p == I {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		f = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	f = p
p:
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bg = m.G27
	if bf == bg {
		goto B
	}
	q = f
	as = 0
	at = -2147483647
	au = b + 32
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh
	bi = Fn7993(m, q, au, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if y == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto k
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if az == 0 {
		n = d
		goto b
	}
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		n = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		aB = L
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
	bj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = bj
D:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bk <= N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bl+N<<2))) = g
	z = 0
l:
	if z == 0 {
		goto y
	}
	j = d
	k = g
	goto c
r:
	d = l
	ae = Z
	af = 0
	goto o
w:
	if V == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	Z = 0
	l = m.Env.PyObject_VectorcallMethod(m, V, b+28, int32(-2147483647), Z)
	a = m.M
	if l != 0 {
		goto G
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	n = aa
	goto b
x:
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = X + Y
	o = e
	G = Y
	H = W
	goto n
e:
	o = s
	G = 0
	H = t
	goto n
F:
	a6 = m.Env.PyObject_GetIter(m, e)
	a = m.M
	s = a6
	t = 0
	goto e
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a4 = m.G29
	if ab == a4 {
		goto r
	}
	a5 = m.G28
	if ab == a5 {
		goto r
	}
	E = m.Env.PyObject_GetIter(m, l)
	a = m.M
	F = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		s = E
		t = F
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		s = E
		t = F
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	s = E
	t = F
	goto e
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		r = c
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		r = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = c
	goto d
A:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto H
	}
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, am, bd)
	a = m.M
	if be == 0 {
		j = d
		k = u
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
H:
	an = Fn8003(m, J)
	a = m.M
	if an == 0 {
		j = d
		k = u
		goto c
	}
	f = an
	goto p
B:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	q = K
	as = x
	at = 2
	au = b + 28
	goto C
E:
	O = m.Env.PyList_Append(m, c, g)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		z = O
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		z = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	z = O
	goto l
}
func Fn8558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+122245, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn8389(m, aw+104122, 1239, aw+1881)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+122245, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[117])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if l == 0 {
		goto f
	}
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn8446(m, l3, L, b+64, b+80, l2, j, aD+105029)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn8446(m, l3, L, b+64, b+80, l2, j, ay+105029)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn8389(m, ah+104122, 1243, ah+1881)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn8389(m, ag+104122, 1244, ag+1881)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn8562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+122245, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn8389(m, aw+104865, 1278, aw+1881)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+122245, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[117])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if l == 0 {
		goto f
	}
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn8446(m, l3, L, b+64, b+80, l2, j, aD+105029)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn8446(m, l3, L, b+64, b+80, l2, j, ay+105029)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn8389(m, ah+104865, 1282, ah+1881)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn8389(m, ag+104865, 1283, ag+1881)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn8566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, K, j, L, v, N, w, O, x, P, ay, az, y, Q int32
	var z, R, A, S, k, aA, aB, aC, aD, aE, T, U, B, C, aF, D int32
	var E, f, g, aG, aH, aI, aJ, V, c, F, W, G, H, aK, aL, e int32
	var X, aM, aN, l, Y, Z, aa, ab, ac, ad, ae, af, ag, aO, ah, ai int32
	var I, n, aj, d, o, ak, al, p, am, an, q, ao, ap, h, r, aP int32
	var aQ, aR, s, aq, ar, t, as, at, u, au, av, aw, i int32
	var aS, aT int64
	_, _ = aC, aR
	J = 0
	ax = m.G0
	b = ax - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	K = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == J {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+122245, b)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto i
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	aw = m.G1
	Fn8389(m, aw+104694, 1319, aw+1881)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto c
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 105029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aP = m.G10
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, r+122245, b+32)
	a = m.M
	goto b
w:
	h = g + 2
	goto a
x:
	h = g + 3
	goto a
y:
	h = l2 + C
	goto a
e:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto A
	}
	W = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	G = W
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	H = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	e = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[116])))
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
C:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[117])))
	l = m.Env.PyObject_VectorcallMethod(m, aN, b+64, int32(-2147483647), e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto p
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if l == 0 {
		goto f
	}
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae <= 1073741823 {
		goto D
	}
	d = c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		i = d
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		i = d
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = d
	goto d
r:
	T = 3
	U = l2 & T
	if U == T {
		E = l2
		goto E
	}
	B = b + 80 + l2<<2
	C = 0
F:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if aF == 0 {
		goto y
	}
	D = C + 1
	if U^D != 3 {
		B = B + 4
		C = D
		goto F
	}
	E = l2 + D
E:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + E<<2
	g = E
G:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if aG == 0 {
		h = g
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aH != 0 {
		goto H
	}
	h = g + 1
	goto a
t:
	aD = m.G1
	aE = Fn8446(m, l3, L, b+64, b+80, l2, j, aD+105029)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto r
l:
	if l2 != 3 {
		goto v
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	ay = m.G1
	az = Fn8446(m, l3, L, b+64, b+80, l2, j, ay+105029)
	a = m.M
	if az < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	goto m
u:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < N {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = N + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto n
H:
	aI = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aI == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aJ == 0 {
		goto x
	}
	V = g + 4
	if V != 3 {
		f = f + 16
		g = V
		goto G
	}
	goto e
s:
	if 1073741823 < I {
		d = n
		goto g
	}
	aj = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
D:
	ai = ae + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	I = ai
	n = c
	goto s
z:
	ah = m.G1
	Fn8389(m, ah+104694, 1323, ah+1881)
	a = m.M
	d = 0
	goto g
f:
	ag = m.G1
	Fn8389(m, ag+104694, 1324, ag+1881)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	I = aO
	n = 0
	goto s
B:
	if 1073741823 < G {
		goto f
	}
	af = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn8859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b, L, ax, p, N, x, O, y, P, ay, az, z, Q, A, R int32
	var q, aA, aB, aC, aD, aE, S, B, C, T, aF, U, V, D, i, j int32
	var aG, aH, aI, aJ, W, aK, aL, aM, aN, X, aO, d, aP, E, Y, Z int32
	var aQ, aa, aR, ab, aS, aT, c, aU, k, aV, aW, F, aX, aY, aZ, a0 int32
	var e, a1, a2, a3, a4, a5, G, ac, ad, l, ae, af, H, ag, ah, I int32
	var ai, r, J, K, f, g, aj, ak, al, am, h, s, an, ao, t, ap int32
	var aq, n, u, a6, a7, a8, v, ar, as, w, at, au, av, o int32
	var a9 int64
	_, _ = aC, a8
	aw = m.G0
	b = aw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	L = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	a9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
	if l3 == 0 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto n
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto o
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 18359
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, q+122245, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	av = m.G1
	Fn8732(m, av+18325, 140, av+2464)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 18359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+122245, b+32)
	a = m.M
	goto b
x:
	n = i + 2
	goto a
y:
	n = i + 3
	goto a
e:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aM = m.Env.PyObject_GetOptionalAttr(m, aK, aL, b+56)
	a = m.M
	if aM != 0 {
		goto z
	}
	aN = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < X {
		goto p
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = X + 1
p:
	E = m.G21
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	Z = m.G5
	if Y < 1073741824 {
		r = E
		J = Z
		K = Y
		goto j
	}
	f = E
	g = Z
f:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		h = f
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		h = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = f
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto l
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		o = h
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto d
q:
	S = (2 - l2) & 3
	if S == 0 {
		D = l2
		goto A
	}
	B = l2
	C = b + 72 + l2<<2
	T = S
B:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if aF == 0 {
		n = B
		goto a
	}
	U = B + 1
	V = T + -1
	if V != 0 {
		B = U
		C = C + 4
		T = V
		goto B
	}
	D = U
A:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = D
	j = b + 72 + D<<2
C:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if aG == 0 {
		n = i
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aH != 0 {
		goto D
	}
	n = i + 1
	goto a
u:
	aD = m.G1
	aE = Fn8836(m, l3, N, b+56, b+72, l2, p, aD+18359)
	a = m.M
	if aE < 0 {
		goto b
	}
	goto q
n:
	if l2 != 2 {
		goto w
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	ay = m.G1
	az = Fn8836(m, l3, N, b+56, b+72, l2, p, ay+18359)
	a = m.M
	if az < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto o
D:
	aI = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aI == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aJ == 0 {
		goto y
	}
	W = i + 4
	if W != 2 {
		i = W
		j = j + 16
		goto C
	}
	goto e
I:
	al = 0
	Fn8712(m, al)
	a = m.M
	am = m.G1
	Fn8732(m, am+18325, 144, am+2464)
	a = m.M
	h = al
	goto k
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
	f = r
	g = J
	goto f
J:
	aQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[122])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if ab == 0 {
		goto K
	}
	aS = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = aS
L:
	if c == 0 {
		goto m
	}
	aU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[123])))
	aV = m.G5
	if k != aV {
		goto M
	}
	aW = m.G5
	if c != aW {
		goto g
	}
	l = 1
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if l == 0 {
		goto N
	}
	H = m.G21
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag < 1073741824 {
		r = H
		J = d
		K = ag
		goto j
	}
	f = H
	g = d
	goto f
z:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto I
	}
	aP = m.G5
	if d != aP {
		goto J
	}
	goto p
K:
	aT = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = aT
	goto L
N:
	I = m.G22
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741824 <= ai {
		f = I
		g = d
		goto f
	}
	r = I
	J = d
	K = ai
	goto j
m:
	Fn8712(m, c)
	a = m.M
	ah = m.G1
	Fn8732(m, ah+18325, 147, ah+2464)
	a = m.M
	f = 0
	g = d
	goto f
g:
	e = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if e == 0 {
		goto m
	}
	a1 = m.G22
	if e == a1 {
		goto s
	}
	a2 = m.G21
	if e == a2 {
		goto s
	}
	a3 = m.G5
	if e != a3 {
		goto O
	}
s:
	a4 = m.G22
	G = base.B2i32(e == a4)
P:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if G < 0 {
		goto m
	}
	l = G
	goto h
M:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = m.G25
	if F == aX {
		goto g
	}
	aY = m.G24
	if F != aY {
		goto Q
	}
	if c != k {
		goto g
	}
	l = 1
	goto h
Q:
	aZ = m.G26
	if F != aZ {
		goto g
	}
	if c == k {
		l = 1
		goto h
	}
	a0 = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(a0 != 0)
	goto h
O:
	a5 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	G = a5
	goto P
}
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b, B, aw, n, C, s, D, t, E, ax, ay, u, F, v, G int32
	var o, az, aA, aB, aC, aD, H, w, x, I, aE, J, K, y, f, g int32
	var aF, aG, aH, aI, L, aJ, N, d, h, aK, O, aL, aM, c, P, Q int32
	var R, aN, aO, i, S, T, aP, aQ, e, U, V, W, X, Y, Z, aa int32
	var ab, aR, aS, ac, ad, z, ae, af, ag, ah, A, ai, aj, ak, al, j int32
	var am, an, ao, ap, k, p, aT, aU, aV, q, aq, ar, r, as, at, au int32
	var l int32
	var aW int64
	_, _ = aB, aV
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	aW = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 27526
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, o+122245, b)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	au = m.G1
	Fn8890(m, au+27500, 2713, au+2197)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 27526
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27185
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, p+122245, b+32)
	a = m.M
	goto c
t:
	k = f + 2
	goto b
u:
	k = f + 3
	goto b
f:
	aJ = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[126])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	if O == 0 {
		goto v
	}
	aL = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, N)
	a = m.M
	c = aL
w:
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
x:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
y:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	i = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483647), R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if i == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, aQ, b+56, int32(-2147483646), int32(0))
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
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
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
	if e == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
A:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	ac = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483647), ab)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto h
	}
	z = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		af = z
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto h
	}
	af = ae
B:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if ac == 0 {
		goto a
	}
	j = ac
C:
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if d == 0 {
		l = j
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		l = j
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = j
	goto e
p:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto D
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
E:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if aE == 0 {
		k = w
		goto b
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto E
	}
	y = J
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = y
	g = b + 72 + y<<2
F:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF == 0 {
		k = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aG != 0 {
		goto G
	}
	k = f + 1
	goto b
q:
	aC = m.G1
	aD = Fn8994(m, l3, C, b+56, b+72, l2, n, aC+27526)
	a = m.M
	if aD < 0 {
		goto c
	}
	goto p
i:
	if l2 != 2 {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto f
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	ax = m.G1
	ay = Fn8994(m, l3, C, b+56, b+72, l2, n, ax+27526)
	a = m.M
	if ay < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto j
G:
	aH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aH == 0 {
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aI == 0 {
		goto u
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto F
	}
	goto f
v:
	aM = m.Env.PyObject_GetAttr(m, h, N)
	a = m.M
	c = aM
	goto w
a:
	al = m.G1
	Fn8890(m, al+27500, 2722, al+2197)
	a = m.M
	j = 0
	goto C
z:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	A = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		aj = A
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai
L:
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn9957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, c, W, h, o, p, u, q, X, Y, Z, aa, v, ab, ac int32
	var ad, ae, w, af, ag, ah, ai, x, aj, ak, al, am, y, an, ao, ap int32
	var aq, z, ar, as, at, au, A, av, aw, ax, ay, B, az, aA, aB, aC int32
	var C, aD, aE, aF, aG, D, aH, aI, aJ, i, aK, aL, aM, r, E, aN int32
	var d, aO, F, aP, G, aQ, aR, aS, e, aT, H, aU, I, aV, aW, aX int32
	var f, aY, J, aZ, K, a0, a1, a2, L, a3, s, j, N, O, a4, P int32
	var k, a5, a6, a7, l, t, n, Q, R, S, T, U int32
	var g, a8, a9, ba, bb, bc int64
	_, _ = aM, a7
	V = m.G0
	b = V - 160
	m.G0 = b
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bc
	if l3 == 0 {
		goto e
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < h {
		l = h
		goto a
	}
	if o == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 16441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 122704
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, k+122245, b)
	a = m.M
	l = 0
a:
	t = l
m:
	n = *(*int32)(unsafe.Add(a, uint32(b+112+t)))
	if n == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
b:
	S = t + 4
	if S != 40 {
		t = S
		goto m
	}
	T = m.G1
	Fn9830(m, T+16417, 157, T+2063)
	a = m.M
	U = 0
n:
	m.G0 = b + 160
	return U
c:
	a2 = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < L {
		goto o
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = L + 1
o:
	s = 0
p:
	j = *(*int32)(unsafe.Add(a, uint32(b+112+s)))
	if j == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	a4 = m.G5
	P = s + 4
	if P != 40 {
		s = P
		goto p
	}
	U = a4
	goto n
e:
	if l2 != 1 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aN = m.G22
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d < 1073741824 {
		goto r
	}
	aO = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
s:
	aP = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
g:
	aR = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aR
	aS = m.G21
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	if e < 1073741824 {
		goto t
	}
	aT = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
u:
	aU = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
h:
	aW = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	aX = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	if f < 1073741824 {
		goto v
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
i:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aZ
j:
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a1
	goto c
f:
	q = 0
	X = m.G1
	Y = Fn9948(m, l3, l1+l2<<2, b+64, q, b+112, l2, o, X+16441, q)
	a = m.M
	if Y < q {
		l = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z != 0 {
		goto w
	}
	aa = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < v {
		goto x
	}
	ab = m.G22
	*(*int32)(unsafe.Add(a, uint32(ab))) = v + 1
x:
	ac = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad != 0 {
		goto y
	}
	ae = m.G22
	w = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < w {
		goto z
	}
	af = m.G22
	*(*int32)(unsafe.Add(a, uint32(af))) = w + 1
z:
	ag = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		goto A
	}
	ai = m.G22
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < x {
		goto B
	}
	aj = m.G22
	*(*int32)(unsafe.Add(a, uint32(aj))) = x + 1
B:
	ak = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto C
	}
	am = m.G21
	y = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < y {
		goto D
	}
	an = m.G21
	*(*int32)(unsafe.Add(a, uint32(an))) = y + 1
D:
	ao = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		goto E
	}
	aq = m.G21
	z = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < z {
		goto F
	}
	ar = m.G21
	*(*int32)(unsafe.Add(a, uint32(ar))) = z + 1
F:
	as = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
E:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at != 0 {
		goto G
	}
	au = m.G21
	A = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < A {
		goto H
	}
	av = m.G21
	*(*int32)(unsafe.Add(a, uint32(av))) = A + 1
H:
	aw = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
G:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax != 0 {
		goto I
	}
	ay = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < B {
		goto J
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = B + 1
J:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
I:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aB != 0 {
		goto K
	}
	aC = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < C {
		goto L
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = C + 1
L:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
K:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF != 0 {
		goto M
	}
	aG = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < D {
		goto N
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = D + 1
N:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
M:
	if l2 != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 16441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 122704
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, i+122245, b+32)
	a = m.M
	l = h
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < u {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = u + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	goto f
P:
	G = m.G22
	*(*int32)(unsafe.Add(a, uint32(G))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if 1073741821 < d {
		goto g
	}
	aQ = m.G22
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d + 3
	goto g
r:
	F = m.G22
	*(*int32)(unsafe.Add(a, uint32(F))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if d != 1073741823 {
		goto P
	}
	goto s
Q:
	I = m.G21
	*(*int32)(unsafe.Add(a, uint32(I))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	if 1073741821 < e {
		goto h
	}
	aV = m.G21
	*(*int32)(unsafe.Add(a, uint32(aV))) = e + 3
	goto h
t:
	H = m.G21
	*(*int32)(unsafe.Add(a, uint32(H))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	if e != 1073741823 {
		goto Q
	}
	goto u
R:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	if 1073741821 < f {
		goto j
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = f + 3
	goto j
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	if f != 1073741823 {
		goto R
	}
	goto i
	goto i
}
func Fn9970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, l, B, r, C, s, D, t, ae, af, u, E, v int32
	var F, n, ag, ah, ai, w, aj, ak, G, x, y, H, al, I, J, z int32
	var d, e, am, an, ao, ap, K, aq, L, h, f, ar, N, as, at, c int32
	var O, P, Q, au, av, i, R, S, g, T, U, V, W, j, o, aw int32
	var ax, ay, p, X, Y, q, Z, aa, ab, k int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	if l3 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto g
	}
	B = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 102171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+122245, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	ab = m.G1
	Fn9830(m, ab+102082, 268, ab+2063)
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 102171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+122245, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	aq = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[137])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if N == 0 {
		goto s
	}
	as = m.T0[N].(func(*base.Module, int32, int32) int32)(m, f, L)
	a = m.M
	c = as
t:
	if c == 0 {
		goto i
	}
	O = m.Env.PyObject_IsInstance(m, h, c)
	a = m.M
	if O == -1 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = m.G21
	av = m.G22
	if O != 0 {
		goto u
	}
	i = au
v:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	g = i
k:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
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
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto w
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
x:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		j = x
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
	d = z
	e = b + 72 + z<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		j = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	w = 0
	aj = m.G1
	ak = Fn9948(m, l3, B, b+56, w, b+72, l2, l, aj+102171, w)
	a = m.M
	if ak < w {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ae = m.G1
	af = Fn9948(m, l3, B, b+56, t, b+72, l2, l, ae+102171, t)
	a = m.M
	if af < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto r
	}
	K = d + 4
	if K != 2 {
		d = K
		e = e + 16
		goto y
	}
	goto e
s:
	at = m.Env.PyObject_GetAttr(m, f, L)
	a = m.M
	c = at
	goto t
i:
	Fn9801(m, c)
	a = m.M
	S = m.G1
	Fn9830(m, S+102082, 269, S+2063)
	a = m.M
	g = 0
	goto k
u:
	i = av
	goto v
}
func Fn10229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, aC, b, d, x, y, i, z, A, aD, v, w, B, C, D, aE int32
	var aF, g, E, F, G, H, I, J, K, L, p, N, c, O, aG, aH int32
	var j, P, Q, aI, R, aJ, S, aK, q, aL, aM, aN, T, U, aO, e int32
	var aP, aQ, aR, aS, aT, V, r, aU, W, f, aV, X, aW, Y, aX, aY int32
	var Z, aZ, a0, a1, aa, s, ab, ac, ad, ae, af, ag, ah, a2, h, ai int32
	var aj, ak, al, am, n, an, ao, ap, o, t, aq, ar, as, at, au, av int32
	var aw, u, a3, a4, a5, ax, ay, az, aA, aB, l int32
	var a6 int64
	_, _ = aN, a5
	k = 0
	aC = m.G0
	b = aC - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == k {
		l = k
		goto b
	}
	x = 1
	if x < l2 {
		goto t
	}
	y = x
u:
	i = m.Env.PyTuple_FromArray(m, l1+4, y+-1)
	a = m.M
	if i != 0 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		l = k
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A == 0 {
		aw = k
		goto i
	}
	l = k
b:
	m.G0 = b + 80
	return l
a:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	aB = m.G1
	Fn10133(m, aB+66398, 128, aB+2413)
	a = m.M
	l = k
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 66438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+122245, b+32)
	a = m.M
	goto a
i:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = aw
	goto b
v:
	aD = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	if l2 == 0 {
		goto w
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
w:
	C = 1
	if l2 < C {
		goto y
	}
	D = C
z:
	aE = m.G1
	aF = Fn10199(m, l3, l1+l2<<2, b+64, d, b+60, D, v, aE+66438, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aF < 0 {
		goto A
	}
	if 0 < l2 {
		c = g
		goto e
	}
	E = (1 - l2) & 7
	if E == 0 {
		J = l2
		goto B
	}
	F = l2
	G = E
C:
	if g == 0 {
		goto l
	}
	H = F + 1
	I = G + -1
	if I != 0 {
		F = H
		G = I
		goto C
	}
	J = H
B:
	if uint32(l2+6) < 7 {
		c = g
		goto e
	}
	K = J + -1
D:
	if g == 0 {
		goto l
	}
	L = K + 8
	if L != 0 {
		K = L
		goto D
	}
	c = g
e:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aH, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	if j == 0 {
		goto F
	}
	aI = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[140])))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if S == 0 {
		goto G
	}
	aK = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aK
H:
	if e == 0 {
		goto d
	}
	aP = m.G1
	aQ = m.G5
	aR = m.G10
	if j != aQ {
		goto I
	}
	af = 0
	ag = aR
	ah = aP + 61584
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	m.Env.PyErr_SetString(m, a2, ah)
	a = m.M
	h = af
c:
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
	if h == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	am = m.G1
	Fn10133(m, am+66398, 130, am+2413)
	a = m.M
	n = 0
f:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		o = n
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		o = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = n
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		l = o
		goto b
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		l = o
		goto b
	}
	aw = o
	goto i
t:
	y = l2
	goto u
F:
	ap = m.G1
	Fn10133(m, ap+66398, 129, ap+2413)
	a = m.M
	o = 0
	goto g
G:
	aO = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aO
	goto H
A:
	if g == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 66438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122704
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, q+122245, b)
	a = m.M
	goto a
m:
	if l2 < 1 {
		goto K
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	c = p
	goto e
y:
	D = l2
	goto z
I:
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aT = m.G9
	if aS != aT {
		goto M
	}
	V = m.Env.PyDict_Copy(m, j)
	a = m.M
	if V != 0 {
		f = V
		goto q
	}
	h = 0
	goto c
q:
	aV = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[141])))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+64))
	if Y == 0 {
		goto N
	}
	aX = m.G1
	aY = m.Env.Py_EnterRecursiveCall(m, aX+12537)
	a = m.M
	if aY == 0 {
		goto O
	}
	h = f
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aU = m.G9
	W = Fn10130(m, aU, b+68, -2147483647, r)
	a = m.M
	if W == r {
		h = r
		goto c
	}
	f = W
	goto q
P:
	af = f
	ag = a0
	ah = aZ + 50997
	goto J
r:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		n = s
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		n = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = s
	goto f
N:
	aa = m.Env.PyObject_Call(m, e, X, f)
	a = m.M
	if aa != 0 {
		s = aa
		goto r
	}
	h = f
	goto c
O:
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, e, X, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Z != 0 {
		s = Z
		goto r
	}
	aZ = m.G1
	a0 = m.G16
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto P
	}
	h = f
	goto c
}
func Fn10604(m *base.Module) int32 {
	a := m.M
	var G, b, f, H, g, h, I, i, d, J, K, j, k, L, l, n int32
	var N, o, p, O, q, r, P, s, t, Q, u, v, R, w, x, S int32
	var y, z, T, A, B, U, C, e, V, D, c, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var E, F int32
	var bt, bu, bv, bw, bx int64
	G = m.G0
	b = G - 384
	m.G0 = b
	f = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[154]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[158]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[162]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[166]))) = C
	if C == 0 {
		goto a
	}
	e = m.G1
	bt = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bt
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	D = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))) = D
	if D == 0 {
		goto a
	}
	c = m.G1
	bu = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bu
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	bv = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	bw = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bw
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	bx = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = base.I64_rotl(bx, int64(32))
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bs
	E = m.Env.PyTuple_FromArray(m, b, int32(93))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259]))) = E
	if E != 0 {
		F = 0
		goto b
	}
a:
	F = -1
b:
	m.G0 = b + 384
	return F
}
func Fn10715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, n, I, u, J, v, K, w, aC, aD, x, L, y int32
	var N, o, aE, aF, aG, z, aH, aI, O, A, B, P, aJ, Q, R, C int32
	var f, g, aK, aL, aM, aN, S, i, j, d, aO, aP, aQ, T, U, V int32
	var p, D, aR, aS, aT, W, X, aU, aV, c, Y, Z, E, aa, F, aW int32
	var e, ab, aX, aY, q, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var G, an, ao, ap, aq, h, ar, as, at, au, k, r, aZ, a0, a1, s int32
	var av, aw, t, ax, ay, az, l int32
	var a2 int64
	_, _ = aG, a1
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	a2 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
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
	I = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, o+122245, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	az = m.G1
	Fn10618(m, az+88651, 205, az+1549)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27185
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+122245, b+32)
	a = m.M
	goto c
v:
	k = f + 2
	goto b
w:
	k = f + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto x
	}
	aO = m.G1
	aP = m.G6
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.Env.PyErr_SetString(m, aQ, aO+50908)
	a = m.M
a:
	aq = m.G1
	Fn10618(m, aq+88651, 206, aq+1549)
	a = m.M
	h = 0
k:
	if j == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		l = h
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		l = h
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = h
	goto e
l:
	O = (2 - l2) & 3
	if O == 0 {
		C = l2
		goto y
	}
	A = l2
	B = b + 56 + l2<<2
	P = O
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if aJ == 0 {
		k = A
		goto b
	}
	Q = A + 1
	R = P + -1
	if R != 0 {
		A = Q
		B = B + 4
		P = R
		goto z
	}
	C = Q
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = C
	g = b + 56 + C<<2
A:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if aK == 0 {
		k = f
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aL != 0 {
		goto B
	}
	k = f + 1
	goto b
s:
	z = 0
	aH = m.G1
	aI = Fn10701(m, l3, I, b+64, z, b+56, l2, n, aH+92332, z)
	a = m.M
	if aI < z {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	aC = m.G1
	aD = Fn10701(m, l3, I, b+64, w, b+56, l2, n, aC+92332, w)
	a = m.M
	if aD < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
t:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto j
B:
	aM = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aM == 0 {
		goto v
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aN == 0 {
		goto w
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto A
	}
	goto f
x:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	U = b + 68
	V = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[262])))
	D = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[263])))
	if D != aR {
		goto H
	}
	W = 24
I:
	X = *(*int32)(unsafe.Add(a, uint32(p+W)))
	if X == 0 {
		goto m
	}
	aU = m.T0[X].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, U, -2147483646, 0)
	a = m.M
	c = aU
J:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		F = E
		goto K
	}
	aa = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	F = aa
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[143])))
	if e == 0 {
		goto L
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
M:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[264])))
	q = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), e)
	a = m.M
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
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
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
	if q == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		h = ak
		goto k
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	h = am
	goto k
m:
	aV = m.Env.PyObject_VectorcallDict(m, p, U, int32(-2147483646), int32(0))
	a = m.M
	c = aV
	goto J
H:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+85)))
	if aS&8 == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(D)+28))
	W = aT
	goto I
L:
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		ao = G
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto a
	}
	ao = an
N:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, at, b, C, j, D, t, E, u, au, av, v, aw, ax, ay, az int32
	var k, aA, aB, aC, w, aD, aE, aF, l, aG, aH, aI, f, g, h, d int32
	var F, G, H, n, x, aJ, aK, aL, I, J, aM, aN, c, K, L, y int32
	var N, z, aO, e, O, aP, aQ, o, P, Q, R, S, T, U, V, W int32
	var X, Y, Z, A, aa, ab, ac, aR, aS, aT, ad, i, ae, af, ag, ah int32
	var ai, aj, ak, al, aU, aV, aW, aX, aY, p, am, an, q, ao, ap, r int32
	var aq, ar, as, s int32
	var aZ, a0 int64
	_, _, _, _ = az, aC, aI, aY
	B = 0
	at = m.G0
	b = at - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	C = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	if l3 == B {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto h
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 122704
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, k+122245, b+16)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if q == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto d
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if r == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	as = m.G1
	Fn10618(m, as+88418, 310, as+1549)
	a = m.M
	s = 0
f:
	m.G0 = b + 128
	return s
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if p == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if f != 0 {
		goto u
	}
	ak = b + 96 | 4
v:
	al = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ak)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, al+107563, b+48)
	a = m.M
	goto b
r:
	w = 0
	aD = m.G1
	aE = Fn10701(m, l3, D, b+96, w, b+112, l2, j, aD+92332, w)
	a = m.M
	if aE < w {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aF != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l + 122704
	aG = m.G10
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, l+122245, b+64)
	a = m.M
	goto b
h:
	if l2 != 1 {
		goto t
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 92332
	aw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, v+107563, b)
	a = m.M
	goto b
s:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	u = 0
	au = m.G1
	av = Fn10701(m, l3, D, b+96, u, b+112, l2, j, au+92332, u)
	a = m.M
	if av < u {
		goto b
	}
	goto i
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if g == 0 {
		ak = b + 96 | 8
		goto v
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	G = b + 100
	H = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[262])))
	x = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	if x != aJ {
		goto z
	}
	I = 24
A:
	J = *(*int32)(unsafe.Add(a, uint32(n+I)))
	if J == 0 {
		goto j
	}
	aM = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, G, -2147483646, 0)
	a = m.M
	c = aM
B:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto C
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	z = N
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aO = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[148])))
	if e == 0 {
		goto D
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
E:
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[264])))
	o = m.Env.PyObject_VectorcallMethod(m, aQ, b+96, int32(-2147483647), e)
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
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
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
	if o == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto p
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
p:
	if h == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		s = i
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		s = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = i
	goto f
a:
	ad = m.G1
	Fn10618(m, ad+88418, 311, ad+1549)
	a = m.M
	i = 0
	goto p
x:
	aR = m.G1
	aS = m.G6
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	m.Env.PyErr_SetString(m, aT, aR+50908)
	a = m.M
	goto a
j:
	aN = m.Env.PyObject_VectorcallDict(m, n, G, int32(-2147483646), int32(0))
	a = m.M
	c = aN
	goto B
z:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aK&8 == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)+28))
	I = aL
	goto A
D:
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		ab = A
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto a
	}
	ab = aa
F:
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn11091(m *base.Module) int32 {
	a := m.M
	var ag, b, l, ah, ai, t, n, aj, ak, u, v, w, x, al, y, am int32
	var z, an, A, f, ao, ap, aq, ar, as, B, C, at, D, E, au, F int32
	var G, av, H, o, aw, ax, I, c, ay, az, aA, aB, aC, aD, aE, J int32
	var g, aF, aG, aH, aI, aJ, K, h, aK, aL, aM, aN, aO, L, N, aP int32
	var O, p, aQ, aR, P, d, aS, aT, aU, aV, aW, aX, aY, Q, e, aZ int32
	var a0, a1, a2, a3, a4, R, q, a5, a6, S, T, a7, U, j, a8, a9 int32
	var ba, V, W, bb, X, Y, bc, Z, k, bd, be, bf, aa, r, bg, bh int32
	var ab, s, bi, bj, ac, bk, bl, ad, i, bm, ae, af int32
	var bn, bo, bp, bq int64
	ag = m.G0
	b = ag - 32
	m.G0 = b
	l = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269]))) = t
	if t == 0 {
		goto a
	}
	n = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[272]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[274]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	y = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[276]))) = y
	if y == 0 {
		goto a
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	z = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[278]))) = A
	if A == 0 {
		goto a
	}
	f = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[286]))) = D
	if D == 0 {
		goto a
	}
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[288]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	H = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[290]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[292]))) = I
	if I == 0 {
		goto a
	}
	c = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	J = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300]))) = J
	if J == 0 {
		goto a
	}
	g = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	K = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[306]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	L = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[309]))) = O
	if O == 0 {
		goto a
	}
	p = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[311]))) = P
	if P == 0 {
		goto a
	}
	d = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aY
	Q = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[312]))) = Q
	if Q == 0 {
		goto a
	}
	e = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a4
	R = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313]))) = R
	if R == 0 {
		goto a
	}
	q = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	S = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[314]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[316]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	V = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	X = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[319]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	Z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[321]))) = Z
	if Z == 0 {
		goto a
	}
	k = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	aa = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[324]))) = aa
	if aa == 0 {
		goto a
	}
	r = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[327]))) = ab
	if ab == 0 {
		goto a
	}
	s = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	ac = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[330]))) = ac
	if ac == 0 {
		goto a
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = m.G1
	ad = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[331]))) = ad
	if ad == 0 {
		goto a
	}
	i = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	bo = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	ae = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336]))) = ae
	if ae != 0 {
		af = 0
		goto b
	}
a:
	af = -1
b:
	m.G0 = b + 32
	return af
}
