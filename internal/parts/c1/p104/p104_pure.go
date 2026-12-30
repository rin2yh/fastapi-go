//go:build !arm64 && !amd64

package p104

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p103"
	"unsafe"
)

func Fn249(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, e, I, J, K, L, N, O, P, s, d, Q, R int32
	var S, T, U, V, W, t, f, X, Y, Z, aa, ab, ac, ad, u, k int32
	var ae, af, ag, ah, ai, v, g, aj, ak, al, am, an, ao, ap, w, h int32
	var aq, ar, as, at, au, av, aw, x, l, ax, ay, az, aA, aB, y, i int32
	var aC, aD, aE, aF, aG, aH, aI, z, n, aJ, aK, aL, aM, aN, A, j int32
	var aO, aP, aQ, aR, aS, aT, aU, B, C, D, p, E, q, F, G, o int32
	var aV, aW, aX, aY int64
	H = m.G0
	b = H - 80
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	e = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	s = Fn263(m, b+44, b+48, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	aV = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aV
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	t = Fn263(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	u = Fn263(m, b+36, b+48, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	aW = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aW
	af = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	v = Fn263(m, b+32, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	w = Fn263(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = w
	if w == 0 {
		goto a
	}
	h = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	av = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	x = Fn263(m, b+24, b+48, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	aX = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aX
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	y = Fn263(m, b+20, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	z = Fn263(m, b+16, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38]))) = z
	if z == 0 {
		goto a
	}
	n = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aY
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	A = Fn263(m, b+12, b+48, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	B = Fn263(m, b+8, b+48, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = B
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
	m.G0 = b + 80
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
func Fn458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, h, aB, i, j, e, K, aC, aD, aE, L, N, aF, aG, O, P int32
	var v, r, Q, aH, R, b, s, w, f, aI, aJ, S, aK, x, T, y int32
	var U, V, z, A, W, X, aL, aM, aN, Y, Z, aa, ab, ac, ad, ae int32
	var t, af, ag, aO, ah, c, aP, d, ai, aQ, aR, aS, aT, B, aj, aU int32
	var k, C, ak, D, al, am, an, ao, l, ap, aq, E, F, G, aV, aW int32
	var H, ar, aX, aY, aZ, a0, I, a1, a2, n, as, u, o, at, au, a3 int32
	var av, a4, aw, a5, ax, a6, a7, J, p, q, a8, ay, g, az int32
	_, _ = aE, aS
	aA = m.G0
	h = aA - 32
	m.G0 = h
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aB != 0 {
		az = 0
		goto q
	}
	i = 0
	if l2 == i {
		p = i
		q = i
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e != 0 {
		goto r
	}
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(h))) = K + 85806
	aC = m.G37
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, K+9457, h)
	a = m.M
	L = 0
	p = L
	q = L
b:
	Fn326(m, q)
	a = m.M
	Fn326(m, p)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a8 == 0 {
		g = i
		goto a
	}
	ay = m.G1
	Fn461(m)
	a = m.M
	Fn346(m, ay+31976, 220, ay+903)
	a = m.M
	g = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn357(m, l0)
	a = m.M
	az = g
q:
	m.G0 = h + 32
	return az
r:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = m.G30
	if N == aF {
		goto s
	}
	aG = m.G31
	if N != aG {
		goto t
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O <= 1073741823 {
		goto u
	}
	b = e
	s = 0
	w = 0
h:
	f = w
v:
	if s != 0 {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aJ = m.G30
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aI != aJ {
		goto x
	}
	if S <= f {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aK+f<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if T < 1073741824 {
		V = T
		z = x
		goto i
	}
	A = x
j:
	ad = A
	ae = f + 1
y:
	t = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ad
	if t == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ah = m.Env.PyObject_Size(m, aO)
	a = m.M
	if ah == -1 {
		goto f
	}
	c = m.Env.PyLong_FromSsize_t(m, ah)
	a = m.M
	if c == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if d != 0 {
		goto z
	}
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ai + 43802
	aQ = m.G16
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, ai+55760, h+16)
	a = m.M
	J = c
k:
	p = J
	q = b
	goto b
t:
	v = 0
	r = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if r == v {
		p = v
		q = v
		goto b
	}
	Q = 0
	aH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if R == Q {
		p = Q
		q = r
		goto b
	}
	b = r
	s = R
	w = -1
	goto h
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	P = 0
	b = e
	s = P
	w = P
	goto h
A:
	a3 = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < av {
		goto B
	}
	a4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(a4))) = av + 1
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = m.G12
	if 1073741823 < aw {
		g = a5
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	a6 = m.G12
	if ax != 0 {
		g = a6
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a7 = m.G12
	g = a7
	goto a
z:
	aT = m.G5
	if c == aT {
		goto l
	}
	B = 0
	if c == d {
		o = B
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G34
	if aj != aU {
		goto C
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k != C {
		goto D
	}
	l = int32(uint32(k) >> 3)
E:
	if l == 0 {
		o = B
		goto d
	}
	if l == 1 {
		goto F
	}
	ap = l << 2
	aq = 8
	E = l
	F = c + ap + aq
	G = d + ap + aq
G:
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aV - aW
	if uint32(E) < 2 {
		n = H
		goto m
	}
	ar = -4
	if H == 0 {
		E = E + -1
		F = F + ar
		G = G + ar
		goto G
	}
	n = H
m:
	if n == 0 {
		o = B
		goto d
	}
	if k&2 != 0 {
		goto H
	}
	as = n
I:
	u = as
g:
	o = base.B2i32(0 < u)
d:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto n
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if o == 0 {
		f = ae
		goto v
	}
	goto A
f:
	J = 0
	goto k
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	aa = m.G11
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		g = aa
		goto a
	}
	ac = m.G11
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	g = ac
	goto a
w:
	W = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if W != 0 {
		ad = W
		ae = f
		goto y
	}
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto c
	}
	aL = m.G25
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn368(m, X, aM)
	a = m.M
	if aN == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
	A = z
	goto j
x:
	if S <= f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		A = y
		goto j
	}
	V = U
	z = y
	goto i
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = a1 - a2
	goto m
p:
	if I < 0 {
		J = c
		goto k
	}
	o = I
	goto d
l:
	aZ = m.Env.PyObject_RichCompare(m, c, d, int32(4))
	a = m.M
	a0 = Fn452(m, aZ)
	a = m.M
	I = a0
	goto p
C:
	aX = m.G33
	if aj != aX {
		goto l
	}
	aY = Fn460(m, c, d)
	a = m.M
	I = aY
	goto p
D:
	ak = 3
	D = k & ak
	al = C & ak
	if !(uint32(D) <= uint32(al)) {
		u = -1
		goto g
	}
	if !(uint32(al) <= uint32(D)) {
		u = 1
		goto g
	}
	am = 3
	an = int32(uint32(k) >> (uint(am) % 32))
	ao = (an - int32(uint32(C)>>(uint(am)%32))) * (1 - D)
	if ao != 0 {
		u = ao
		goto g
	}
	l = an
	goto E
H:
	as = 0 - n
	goto I
}
func Fn635(m *base.Module) int32 {
	a := m.M
	var I, b, r, c, j, J, K, L, N, O, s, e, P, Q, R, S int32
	var T, U, V, W, t, d, X, Y, Z, aa, ab, u, ac, ad, ae, af int32
	var ag, ah, ai, v, k, aj, ak, al, am, an, w, l, ao, ap, aq, ar int32
	var as, x, n, at, au, av, aw, y, f, ax, ay, az, aA, aB, aC, aD int32
	var z, h, aE, aF, aG, aH, aI, aJ, A, i, aK, aL, aM, aN, aO, aP int32
	var B, g, aQ, aR, aS, aT, aU, aV, aW, C, D, E, p, F, q, G int32
	var H, o int32
	var aX, aY int64
	I = m.G0
	b = I - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	j = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	s = Fn650(m, b+44, b+48, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	aX = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(aX, int64(32))
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	t = Fn650(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	v = Fn650(m, b+36, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[61])))
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[68])))
	w = Fn650(m, b+32, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69]))) = w
	if w == 0 {
		goto a
	}
	l = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	x = Fn650(m, b+28, b+48, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74]))) = x
	if x == 0 {
		goto a
	}
	n = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	aY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(aY, int64(32))
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	y = Fn650(m, b+24, b+48, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	z = Fn650(m, b+20, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	A = Fn650(m, b+16, b+48, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	B = Fn650(m, b+12, b+48, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94]))) = B
	if B == 0 {
		goto a
	}
	g = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	C = Fn650(m, b+8, b+48, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = C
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
	m.G0 = b + 96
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
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ab, b, ac, q, r, x, ad, ae, e, k, af, ag, ah, l, y int32
	var s, z, ai, t, aj, g, A, n, ak, al, am, B, C, D, an, ao int32
	var ap, E, c, aq, F, ar, G, as, at, d, o, H, au, av, u, v int32
	var I, J, K, L, h, f, N, O, P, aw, ax, Q, R, S, T, U int32
	var V, W, X, i, p, Y, Z, aa, j int32
	var ay int64
	_, _ = ah, am
	w = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ac = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == w {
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 57104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 95378
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+94797, b)
	a = m.M
a:
	aa = m.G1
	Fn969(m, aa+57085, 488, aa+4316)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		j = i
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = i
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = i
	goto c
b:
	X = m.G1
	Fn969(m, X+57085, 489, X+4316)
	a = m.M
	i = 0
	goto i
d:
	aq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[101])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if G == 0 {
		goto o
	}
	as = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = as
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto q
	}
	if 1073741823 < o {
		goto j
	}
	H = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = m.G21
	if au == av {
		goto r
	}
	h = d
	f = 0
	N = b + 64 | 4
	O = -2147483645
s:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	P = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	Q = 0
	R = Fn965(m, h, N, O, Q)
	a = m.M
	if f == Q {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if R == 0 {
		goto b
	}
	i = R
	goto i
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, D, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn972(m, t)
	a = m.M
	if E == 0 {
		goto b
	}
	c = E
	goto d
v:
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
f:
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100])))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ai, t, aj)
	a = m.M
	if g == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = A + 1
	c = g
	goto d
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	s = l
	goto f
h:
	ad = m.G1
	ae = Fn1066(m, l3, l1+l2<<2, b+64, b+60, l2, q, ad+57104)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ae < 0 {
		goto v
	}
	if l2 != 0 {
		s = e
		goto f
	}
	if e != 0 {
		s = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 57104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+94797, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto h
o:
	at = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = at
	goto p
q:
	if 1073741823 < o {
		goto b
	}
	W = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
z:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto l
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	h = u
	f = v
	N = b + 64
	O = 4
	goto s
}
func Fn1295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ag, b, ah, x, y, B, z, ai, aj, g, n, ak, al, am, o int32
	var C, h, D, p, E, an, F, G, d, ao, q, ap, aq, ar, H, I int32
	var as, J, K, L, N, O, e, P, i, r, s, t, u, at, c, au int32
	var Q, v, R, S, T, U, V, W, j, X, Y, Z, aa, ab, ac, f int32
	var w, ad, ae, k int32
	var av, l, af int64
	_, _, _ = am, ao, ar
	A = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ah = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == A {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+94797, b)
	a = m.M
a:
	O = m.G1
	Fn1203(m, O+81507, 64, O+3265)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		k = f
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		k = f
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	if ae != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	k = f
	goto c
h:
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	f = ac
	goto b
d:
	X = m.G1
	Fn1203(m, X+81507, 64, X+3265)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		f = 0
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	aa = 0
	if Z != 0 {
		f = aa
		goto b
	}
	ab = j
	ac = aa
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
q:
	i = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	c = m.Env.X_PyObject_GC_New(m, at)
	a = m.M
	if c == 0 {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	au = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = au + 532
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Q + 1
r:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(v)
	af = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if s == v {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	if t == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	if r == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < T {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = T + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if u == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		f = c
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W == 0 {
		ab = e
		ac = c
		goto h
	}
	f = c
	goto b
n:
	as = *(*int32)(unsafe.Add(a, uint32(p)+152))
	J = m.T0[as].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if J != 0 {
		e = J
		goto i
	}
	K = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		j = K
		goto d
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	j = N
	goto d
s:
	if g == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
e:
	D = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[105])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[106])))
	if E < 1 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if an != 44 {
		goto n
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[106]))) = G
	d = *(*int32)(unsafe.Add(a, uint32(F+822260+G<<2)+408))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	ao = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
	goto i
f:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	h = o
	goto e
g:
	z = 0
	ai = m.G1
	aj = Fn1289(m, l3, l1+l2<<2, b+64, z, b+76, l2, x, ai+82336, z)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < z {
		goto s
	}
	if l2 != 0 {
		h = g
		goto e
	}
	if g != 0 {
		h = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 82336
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+94797, b+32)
	a = m.M
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto g
}
func Fn1475(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, g, K, L, N, O, P, Q, t, h, R, S, T int32
	var U, V, W, u, i, X, Y, Z, aa, ab, ac, v, l, ad, ae, af int32
	var ag, ah, w, e, ai, aj, ak, al, am, an, ao, x, f, ap, aq, ar int32
	var as, at, au, av, y, d, aw, ax, ay, az, aA, aB, aC, aD, z, j int32
	var aE, aF, aG, aH, aI, aJ, A, n, aK, aL, aM, aN, aO, B, k, aP int32
	var aQ, aR, aS, aT, aU, C, o, aV, aW, aX, aY, aZ, D, E, F, q int32
	var G, r, H, I, p int32
	J = m.G0
	b = J - 64
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	g = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	t = Fn1493(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	u = Fn1493(m, b+40, b+48, U, V, W, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	v = Fn1493(m, b+36, b+48, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[128]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	w = Fn1493(m, b+32, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	x = Fn1493(m, b+28, b+48, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))) = x
	if x == 0 {
		goto a
	}
	f = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	y = Fn1493(m, b+24, b+48, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	z = Fn1493(m, b+20, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151]))) = z
	if z == 0 {
		goto a
	}
	j = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	A = Fn1493(m, b+16, b+48, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[115])))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	B = Fn1493(m, b+12, b+48, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160]))) = B
	if B == 0 {
		goto a
	}
	k = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	C = Fn1493(m, b+8, b+48, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165]))) = C
	if C == 0 {
		goto a
	}
	o = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	D = Fn1493(m, b+4, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 64
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 20106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+94797, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn1806(m, aa+20079, 1004, aa+2056)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 20106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24961
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+94797, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn2156(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn2072(m, l3, D, b+64, b+80, l2, j, ah+20106)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn2072(m, l3, D, b+64, b+80, l2, j, ac+20106)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, w, x, z, ag, ah, f, l, ai, aj, ak, n, A int32
	var g, B, o, C, al, D, E, h, am, p, an, ao, ap, F, G, aq int32
	var H, I, J, K, L, d, N, i, q, r, s, t, ar, c, as, O int32
	var u, P, Q, R, S, T, U, j, V, W, X, Y, Z, aa, e, v int32
	var ab, ac, k int32
	var at, ad int64
	_, _, _ = ak, am, ap
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == y {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 76137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+94797, b)
	a = m.M
a:
	L = m.G1
	Fn2738(m, L+76105, 22, L+2209)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		k = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = e
	goto c
h:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto b
d:
	V = m.G1
	Fn2738(m, V+76105, 22, V+2209)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		e = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	Y = 0
	if X != 0 {
		e = Y
		goto b
	}
	Z = j
	aa = Y
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
q:
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[177])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[179])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 1438
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if r == u {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = P + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = r
	if s == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	if q == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < R {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q
	if t == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		e = c
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U == 0 {
		Z = d
		aa = c
		goto h
	}
	e = c
	goto b
n:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+152))
	H = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if H != 0 {
		d = H
		goto i
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		j = I
		goto d
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	j = K
	goto d
s:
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
e:
	B = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[174])))
	if C < 1 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 12 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[174]))) = E
	h = *(*int32)(unsafe.Add(a, uint32(D+835284+E<<2)+1572))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	am = m.Env.PyObject_Init(m, h, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	d = h
	goto i
f:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	g = n
	goto e
g:
	ag = m.G1
	ah = Fn2828(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+76137)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
		goto s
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 76137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+94797, b+32)
	a = m.M
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto g
}
func Fn2848(m *base.Module) int32 {
	a := m.M
	var T, b, l, U, V, q, r, W, s, n, X, Y, t, u, Z, v int32
	var c, aa, ab, ac, ad, ae, w, e, af, ag, ah, ai, x, h, aj, ak int32
	var al, y, i, am, an, ao, z, o, ap, aq, A, p, ar, as, B, C int32
	var at, D, j, au, av, aw, E, F, ax, G, f, ay, az, aA, aB, H int32
	var g, aC, aD, aE, aF, I, d, aG, aH, aI, aJ, aK, J, aL, K, aM int32
	var L, N, aN, O, k, aO, aP, aQ, P, Q, aR, R, S int32
	T = m.G0
	b = T - 32
	m.G0 = b
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[183]))) = s
	if s == 0 {
		goto a
	}
	n = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	t = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[188]))) = v
	if v == 0 {
		goto a
	}
	c = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	w = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	x = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	an = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203]))) = z
	if z == 0 {
		goto a
	}
	o = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206]))) = A
	if A == 0 {
		goto a
	}
	p = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[209]))) = D
	if D == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	E = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213]))) = G
	if G == 0 {
		goto a
	}
	f = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	H = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215]))) = H
	if H == 0 {
		goto a
	}
	g = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	I = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217]))) = I
	if I == 0 {
		goto a
	}
	d = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	J = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218]))) = J
	if J == 0 {
		goto a
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	K = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[220]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[222]))) = O
	if O == 0 {
		goto a
	}
	k = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aQ
	P = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[224]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[226]))) = R
	if R != 0 {
		S = 0
		goto b
	}
a:
	S = -1
b:
	m.G0 = b + 32
	return S
}
func Fn3017(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, c, bL, d int32
	var e, bM, bN, f, g, h, i int32
	b = m.Env.X_PyDict_NewPresized(m, int32(30))
	a = m.M
	if b == 0 {
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = m.Env.PyDict_SetItem(m, b, k, n)
	a = m.M
	if o < 0 {
		goto a
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[228])))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.Env.PyDict_SetItem(m, b, q, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[229])))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	y = m.Env.PyDict_SetItem(m, b, v, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = m.Env.PyDict_SetItem(m, b, A, C)
	a = m.M
	if D < 0 {
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[231])))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	I = m.Env.PyDict_SetItem(m, b, F, H)
	a = m.M
	if I < 0 {
		goto a
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[232])))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	N = *(*int32)(unsafe.Add(a, uint32(L)+28))
	O = m.Env.PyDict_SetItem(m, b, K, N)
	a = m.M
	if O < 0 {
		goto a
	}
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[233])))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+32))
	T = m.Env.PyDict_SetItem(m, b, Q, S)
	a = m.M
	if T < 0 {
		goto a
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[234])))
	W = m.G5
	X = m.Env.PyDict_SetItem(m, b, V, W)
	a = m.M
	if X < 0 {
		goto a
	}
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[235])))
	aa = m.G5
	ab = m.Env.PyDict_SetItem(m, b, Z, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[236])))
	ae = m.G5
	af = m.Env.PyDict_SetItem(m, b, ad, ae)
	a = m.M
	if af < 0 {
		goto a
	}
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[237])))
	ai = m.G5
	aj = m.Env.PyDict_SetItem(m, b, ah, ai)
	a = m.M
	if aj < 0 {
		goto a
	}
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[238])))
	am = m.G5
	an = m.Env.PyDict_SetItem(m, b, al, am)
	a = m.M
	if an < 0 {
		goto a
	}
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[239])))
	aq = m.G5
	ar = m.Env.PyDict_SetItem(m, b, ap, aq)
	a = m.M
	if ar < 0 {
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[240])))
	au = m.G5
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[241])))
	ay = m.G5
	az = m.Env.PyDict_SetItem(m, b, ax, ay)
	a = m.M
	if az < 0 {
		goto a
	}
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[242])))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+36))
	aE = m.Env.PyDict_SetItem(m, b, aB, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[243])))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	aJ = m.Env.PyDict_SetItem(m, b, aG, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[244])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[245])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[246])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+52))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[247])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[248])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+60))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[249])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+64))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[250])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+68))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[251])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[252])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[253])))
	bv = m.G5
	bw = m.Env.PyDict_SetItem(m, b, bu, bv)
	a = m.M
	if bw < 0 {
		goto a
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[254])))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+80))
	bB = m.Env.PyDict_SetItem(m, b, by, bA)
	a = m.M
	if bB < 0 {
		goto a
	}
	bC = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[255])))
	bE = m.G12
	bF = m.Env.PyDict_SetItem(m, b, bD, bE)
	a = m.M
	if bF < 0 {
		goto a
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[256])))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+84))
	bK = m.Env.PyDict_SetItem(m, b, bH, bJ)
	a = m.M
	if bK < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	bL = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[257])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[257])))
	f = bN
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	return c
b:
	i = m.G1
	Fn3024(m, i+75263, 14, i+1802)
	a = m.M
	return 0
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3034(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var v, aj, ak, as, at int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+1583 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto v
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[at].(func(*base.Module, int32))(m, l0)
	a = m.M
v:
	return
}
func Fn3143(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var v, aj, ak, as, at int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+1646 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto v
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[at].(func(*base.Module, int32))(m, l0)
	a = m.M
v:
	return
}
func Fn4006(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, d, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, s, h, V, W, X, Y, Z, aa, t, i, ab, ac, ad, ae, af int32
	var ag, u, f, ah, ai, aj, ak, al, am, an, v, j, ao, ap, aq, ar int32
	var as, at, w, n, au, av, aw, ax, ay, x, g, az, aA, aB, aC, aD int32
	var aE, aF, y, k, aG, aH, aI, aJ, aK, aL, z, e, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, A, l, aU, aV, aW, aX, aY, aZ, B, C, D, p int32
	var E, q, F, G, o int32
	H = m.G0
	b = H - 80
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	d = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[267])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	s = Fn4019(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	t = Fn4019(m, b+40, b+48, Y, Z, aa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[266])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	u = Fn4019(m, b+36, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
	v = Fn4019(m, b+32, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	as = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[287])))
	at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[288])))
	w = Fn4019(m, b+28, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[289]))) = w
	if w == 0 {
		goto a
	}
	n = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292])))
	x = Fn4019(m, b+24, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[293]))) = x
	if x == 0 {
		goto a
	}
	g = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[266])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	y = Fn4019(m, b+20, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297]))) = y
	if y == 0 {
		goto a
	}
	k = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[266])))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[301])))
	z = Fn4019(m, b+16, b+48, aJ, aK, aL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302]))) = z
	if z == 0 {
		goto a
	}
	e = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
	A = Fn4019(m, b+12, b+48, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309]))) = A
	if A == 0 {
		goto a
	}
	l = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[266])))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[312])))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	B = Fn4019(m, b+8, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314]))) = B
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
	m.G0 = b + 80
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
func Fn4117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ae, b, af, w, x, B, ag, ah, e, l, ai, aj, ak, n, C int32
	var o, y, D, al, c, am, E, an, F, ao, p, ap, aq, ar, G, H int32
	var as, q, h, at, I, au, J, av, aw, r, d, K, L, ax, z, ay int32
	var i, N, O, az, aA, aB, P, f, Q, R, S, T, U, V, aC, aD int32
	var j, W, X, s, t, u, Y, g, Z, aa, v, ab, ac, ad, k int32
	var aE int64
	_, _ = ak, ar
	A = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	af = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == A {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 63982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+94797, b)
	a = m.M
a:
	ad = m.G1
	Fn4018(m, ad+63959, 284, ad+2956)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
g:
	h = 0
	if q == h {
		s = h
		t = h
		u = h
		goto c
	}
	at = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[317])))
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if J == 0 {
		goto p
	}
	av = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	r = av
q:
	if r != 0 {
		goto r
	}
	K = 0
s:
	s = 0
	t = K
	u = q
c:
	Fn4002(m, u)
	a = m.M
	Fn4002(m, t)
	a = m.M
	Fn4002(m, s)
	a = m.M
	Y = m.G1
	Fn4018(m, Y+63959, 288, Y+2956)
	a = m.M
	g = h
h:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		k = g
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		k = g
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		k = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = g
	goto b
t:
	as = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	q = as
	goto g
u:
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	y = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < D {
		c = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = D + 1
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = al
v:
	am = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[316])))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if F == 0 {
		goto t
	}
	ao = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	q = ao
	goto g
e:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	o = n
	goto d
f:
	ag = m.G1
	ah = Fn4094(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+63982)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
		goto u
	}
	if l2 != 0 {
		o = e
		goto d
	}
	if e != 0 {
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 63982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+94797, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto f
p:
	aw = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	r = aw
	goto q
y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = q
	L = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[318])))
	z = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[319])))
	ay = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ax, z, ay)
	a = m.M
	if i == 0 {
		goto z
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		f = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
	f = i
j:
	Q = 0
	R = m.Env.PySequence_Contains(m, f, d)
	a = m.M
	if R < Q {
		s = d
		t = f
		u = Q
		goto c
	}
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
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	aC = m.G11
	aD = m.G12
	if R == 1 {
		goto A
	}
	j = aC
B:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		g = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	g = j
	goto h
r:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto y
	}
	K = r
	goto s
m:
	X = 0
	s = d
	t = X
	u = X
	goto c
z:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto C
	}
	az = m.G15
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, O, aA)
	a = m.M
	if aB == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	P = Fn4020(m, z)
	a = m.M
	if P == 0 {
		goto m
	}
	f = P
	goto j
A:
	j = aD
	goto B
}
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ab, b, C, j, D, r, E, s, F, t, G, ac, ad, u, H int32
	var v, I, w, J, k, ae, af, ag, ah, ai, K, L, x, y, aj, z int32
	var A, c, d, ak, al, am, an, N, e, f, g, l, O, P, Q, R int32
	var S, T, h, n, ao, ap, aq, o, U, V, p, W, X, q, Y, Z int32
	var aa, i int32
	var ar, as int64
	_, _ = ag, aq
	B = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	if l3 == B {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 53328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, k+94797, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aa = m.G1
	Fn4721(m, aa+53320, 109, aa+3023)
	a = m.M
	i = 0
e:
	m.G0 = b + 96
	return i
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 53328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24961
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+94797, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + y
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn4809(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		i = l
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		A = l2
		goto t
	}
	x = b + 80 + l2<<2
	y = 0
u:
	aj = *(*int32)(unsafe.Add(a, uint32(x)))
	if aj == 0 {
		goto s
	}
	z = y + 1
	if L^z != 3 {
		x = x + 4
		y = z
		goto u
	}
	A = l2 + z
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + A<<2
	d = A
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		h = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn4796(m, l3, D, b+64, b+80, l2, j, ah+53328)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ac = m.G1
	ad = Fn4796(m, l3, D, b+64, b+80, l2, j, ac+53328)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn5003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, r, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, n, F, ak, i, s, G, t, H, I, J, K, j int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, d, ap int32
	var aq, ar, as, at, o, R, S, au, av, aw, T, U, ax, ay, V, az int32
	var aA, aB, aC, aD, W, aE, aF, aG, aH, e, aI, aJ, aK, aL, aM, p int32
	var X, Y, b, aN, aO, k, Z, q int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G33
	if h != aa {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G33
	if z != ab {
		goto j
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(aP, aQ) == 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(q < 1)
e:
	if k != 0 {
		goto k
	}
	return 1
b:
	return 0
l:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aN - aO
	goto e
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if e != 0 {
		goto m
	}
	return -1
i:
	aj = m.G34
	if h != aj {
		goto n
	}
	n = 1
	if l0 == l1 {
		b = n
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G34
	if F != ak {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != s {
		goto p
	}
	j = int32(uint32(i) >> 3)
q:
	if j == 0 {
		b = n
		goto a
	}
	if j == 1 {
		goto l
	}
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
r:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	x = al - am
	if uint32(w) < 2 {
		k = x
		goto e
	}
	N = -4
	if x == 0 {
		u = u + N
		v = v + N
		w = w + -1
		goto r
	}
	k = x
	goto e
j:
	ac = m.G34
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto s
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(f, base.F64_convert_i32_s(ad*(A-r&3))) == 0 {
		goto b
	}
	b = A
	goto a
s:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto t
	}
	if base.F64_le(f, float64(0)) == 0 {
		goto b
	}
	return 1
t:
	B = r & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto u
	}
	C = 1
	if uint32(C) < uint32(B) {
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
v:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if c != 0 {
		goto w
	}
	return -1
u:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto v
w:
	ae = m.G12
	if c == ae {
		goto f
	}
	af = m.G11
	if c == af {
		goto f
	}
	ag = m.G5
	if c != ag {
		goto x
	}
f:
	ah = m.G12
	l = base.B2i32(c == ah)
y:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = l
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
x:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto y
n:
	au = m.G20
	if h != au {
		goto z
	}
	if l0 != l1 {
		goto A
	}
	return 1
o:
	an = m.G33
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto B
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ge(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
p:
	G = 3
	t = i & G
	H = s & G
	if !(uint32(t) <= uint32(H)) {
		q = -1
		goto d
	}
	if !(uint32(H) <= uint32(t)) {
		q = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(s)>>(uint(I)%32))) * (1 - t)
	if K != 0 {
		q = K
		goto d
	}
	j = J
	goto q
B:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto C
	}
	if base.F64_ge(g, float64(0)) == 0 {
		goto b
	}
	b = n
	goto a
C:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto D
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
E:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if d != 0 {
		goto F
	}
	return -1
D:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		b = n
		goto a
	}
	goto E
F:
	ap = m.G12
	if d == ap {
		goto g
	}
	aq = m.G11
	if d == aq {
		goto g
	}
	ar = m.G5
	if d != ar {
		goto G
	}
g:
	as = m.G12
	o = base.B2i32(d == as)
H:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		b = o
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return o
G:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	o = at
	goto H
z:
	ay = m.G35
	if h != ay {
		goto I
	}
	if l0 != l1 {
		goto J
	}
	return 1
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = m.G20
	if av != aw {
		goto c
	}
	T = -1
	U = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if U != T {
		goto K
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax != 0 {
		b = T
		goto a
	}
K:
	return base.B2i32(U < 1)
I:
	aD = m.G36
	if h != aD {
		goto c
	}
	if l0 != l1 {
		goto L
	}
	return 1
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G35
	if V == az {
		aA = Fn5005(m, l0, l1)
		a = m.M
		return aA
	}
	aB = m.G36
	if V != aB {
		goto c
	}
	aC = Fn5006(m, l0, l1)
	a = m.M
	return aC
L:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = m.G36
	if W == aE {
		aF = Fn5007(m, l0, l1)
		a = m.M
		return aF
	}
	aG = m.G35
	if W != aG {
		goto c
	}
	aH = Fn5008(m, l0, l1)
	a = m.M
	return aH
m:
	aI = m.G12
	if e == aI {
		goto h
	}
	aJ = m.G11
	if e == aJ {
		goto h
	}
	aK = m.G5
	if e != aK {
		goto M
	}
h:
	aL = m.G12
	p = base.B2i32(e == aL)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = p
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = p
	goto a
M:
	aM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aM
	goto N
k:
	if i&2 != 0 {
		goto O
	}
	Z = k
P:
	q = Z
	goto d
O:
	Z = 0 - k
	goto P
}
func Fn5096(m *base.Module) int32 {
	a := m.M
	var F, b, n, G, o, H, p, I, J, K, L, N, O, e, P, q int32
	var Q, r, R, S, T, U, V, W, f, X, s, Y, t, Z, aa, ab int32
	var ac, ad, ae, g, af, u, ag, v, ah, ai, aj, ak, al, am, h, an int32
	var w, ao, x, y, ap, aq, ar, as, at, i, au, z, av, A, aw, ax int32
	var ay, az, aA, aB, j, aC, B, aD, C, aE, aF, aG, aH, aI, aJ, k int32
	var aK, D, aL, E, aM, aN, aO, aP, aQ, aR, c, l, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H, N, Q, V, Y, ad, ag, al, ao, at, av, aA, aD, aI, aL, aQ
	F = m.G0
	b = F - 128
	m.G0 = b
	n = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[322])))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[323])))
	H = m.Env.PyObject_GetOptionalAttr(m, G, o, b+124)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if p != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324]))) = p
		P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
		q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[325])))
		Q = m.Env.PyObject_GetOptionalAttr(m, P, q, b+124)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(b)+124))
		if r != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[326]))) = r
			X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[322])))
			s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[327])))
			Y = m.Env.PyObject_GetOptionalAttr(m, X, s, b+124)
			a = m.M
			t = *(*int32)(unsafe.Add(a, uint32(b)+124))
			if t != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[328]))) = t
				af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
				u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[329])))
				ag = m.Env.PyObject_GetOptionalAttr(m, af, u, b+124)
				a = m.M
				v = *(*int32)(unsafe.Add(a, uint32(b)+124))
				if v != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[330]))) = v
					an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
					w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331])))
					ao = m.Env.PyObject_GetOptionalAttr(m, an, w, b+124)
					a = m.M
					x = *(*int32)(unsafe.Add(a, uint32(b)+124))
					if x != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[332]))) = x
						au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[322])))
						z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
						av = m.Env.PyObject_GetOptionalAttr(m, au, z, b+124)
						a = m.M
						A = *(*int32)(unsafe.Add(a, uint32(b)+124))
						if A != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[334]))) = A
							aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[322])))
							B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[335])))
							aD = m.Env.PyObject_GetOptionalAttr(m, aC, B, b+124)
							a = m.M
							C = *(*int32)(unsafe.Add(a, uint32(b)+124))
							if C != 0 {
								k = m.G1
								*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[336]))) = C
								aK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[322])))
								D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[337])))
								aL = m.Env.PyObject_GetOptionalAttr(m, aK, D, b+124)
								a = m.M
								E = *(*int32)(unsafe.Add(a, uint32(b)+124))
								if E != 0 {
									c = m.G1
									l = m.G9
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[338]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[339]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[340]))) = l
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[341]))) = E
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[342]))) = c + 858052
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[343]))) = c + 857780
									*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[344]))) = c + 857508
									d = 0
								} else {
									aM = m.Env.PyErr_Occurred(m)
									a = m.M
									if aM != 0 {
									} else {
										*(*int32)(unsafe.Add(a, uint32(b)+112)) = D
										aN = m.G1
										aO = m.G16
										aP = *(*int32)(unsafe.Add(a, uint32(aO)))
										aQ = m.Env.PyErr_Format(m, aP, aN+64208, b+112)
										a = m.M
									}
									aR = m.G1
									*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[341]))) = 0
									d = -1
								}
							} else {
								aE = m.Env.PyErr_Occurred(m)
								a = m.M
								if aE != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
									aF = m.G1
									aG = m.G16
									aH = *(*int32)(unsafe.Add(a, uint32(aG)))
									aI = m.Env.PyErr_Format(m, aH, aF+64208, b+96)
									a = m.M
								}
								aJ = m.G1
								*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[336]))) = 0
								d = -1
							}
						} else {
							aw = m.Env.PyErr_Occurred(m)
							a = m.M
							if aw != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
								ax = m.G1
								ay = m.G16
								az = *(*int32)(unsafe.Add(a, uint32(ay)))
								aA = m.Env.PyErr_Format(m, az, ax+64208, b+80)
								a = m.M
							}
							aB = m.G1
							*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[334]))) = 0
							d = -1
						}
					} else {
						y = -1
						ap = m.Env.PyErr_Occurred(m)
						a = m.M
						if ap != 0 {
							d = y
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
							aq = m.G1
							ar = m.G16
							as = *(*int32)(unsafe.Add(a, uint32(ar)))
							at = m.Env.PyErr_Format(m, as, aq+64208, b+64)
							a = m.M
							d = y
						}
					}
				} else {
					ah = m.Env.PyErr_Occurred(m)
					a = m.M
					if ah != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
						ai = m.G1
						aj = m.G16
						ak = *(*int32)(unsafe.Add(a, uint32(aj)))
						al = m.Env.PyErr_Format(m, ak, ai+64208, b+48)
						a = m.M
					}
					am = m.G1
					*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[330]))) = 0
					d = -1
				}
			} else {
				Z = m.Env.PyErr_Occurred(m)
				a = m.M
				if Z != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
					aa = m.G1
					ab = m.G16
					ac = *(*int32)(unsafe.Add(a, uint32(ab)))
					ad = m.Env.PyErr_Format(m, ac, aa+64208, b+32)
					a = m.M
				}
				ae = m.G1
				*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[328]))) = 0
				d = -1
			}
		} else {
			R = m.Env.PyErr_Occurred(m)
			a = m.M
			if R != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
				S = m.G1
				T = m.G16
				U = *(*int32)(unsafe.Add(a, uint32(T)))
				V = m.Env.PyErr_Format(m, U, S+64208, b+16)
				a = m.M
			}
			W = m.G1
			*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[326]))) = 0
			d = -1
		}
	} else {
		I = m.Env.PyErr_Occurred(m)
		a = m.M
		if I != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			J = m.G1
			K = m.G16
			L = *(*int32)(unsafe.Add(a, uint32(K)))
			N = m.Env.PyErr_Format(m, L, J+64208, b)
			a = m.M
		}
		O = m.G1
		*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[324]))) = 0
		d = -1
	}
	m.G0 = b + 128
	return d
}
func Fn5537(m *base.Module, l0 int32) {
	a := m.M
	var al, am, an, ao, ap, aq, ar, b, w, x, c, y, z, d, A, B int32
	var e, C, D, f, E, F, g, G, H, h, I, J, i, K, L, j int32
	var N, O, k, P, Q, l, R, S, n, T, U, o, V, W, p, X int32
	var Y, q, Z, aa, r, ab, ac, s, ad, ae, t, af, ag, u, ah, ai int32
	var as, aj, v, at, ak, au int32
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)+196))
	if am == 0 {
		goto a
	}
	an = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if an != 0 {
		goto a
	}
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+24))
	if aq != ao+2955 {
		goto a
	}
	ar = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ar != 0 {
		goto u
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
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
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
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
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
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
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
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
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto h
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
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
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	as = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[345])))
	if 7 < v {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if at != 92 {
		goto v
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[345]))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(ak+858884+v<<2+1628))) = l0
	return
u:
	return
v:
	au = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	m.T0[au].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto u
}
func Fn5858(m *base.Module, l0 int32) {
	a := m.M
	var ai, aj, ak, al, am, an, ao, b, v, w, c, x, y, d, z, A int32
	var e, B, C, f, D, E, g, F, G, h, H, I, i, J, K, j int32
	var L, N, k, O, P, l, Q, R, n, S, T, o, U, V, p, W int32
	var X, q, Y, Z, r, aa, ab, s, ac, ad, t, ae, af, ap, ag, u int32
	var aq, ah, ar int32
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+196))
	if aj == 0 {
		goto a
	}
	ak = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if ak != 0 {
		goto a
	}
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if an != al+3155 {
		goto a
	}
	ao = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if ao != 0 {
		goto t
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto g
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto h
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto i
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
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
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto o
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aa {
		goto q
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	ap = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[346])))
	if 7 < u {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if aq != 80 {
		goto u
	}
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[346]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(ah+861588+u<<2+728))) = l0
	return
t:
	return
u:
	ar = *(*int32)(unsafe.Add(a, uint32(ag)+160))
	m.T0[ar].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto t
}
func Fn5930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, ae, D, af, i, r, E int32
	var s, F, G, H, I, j, t, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, l, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, k, X, o, e, aK int32
	var aL, aM, aN, aO, p, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G33
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G33
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if e != 0 {
		goto l
	}
	return -1
d:
	return base.B2i32(0 < o)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto m
	}
	X = k
n:
	o = X
	goto d
b:
	return 0
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	ae = m.G34
	if h != ae {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G34
	if D != af {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != r {
		goto s
	}
	j = int32(uint32(i) >> 3)
t:
	t = 0
	if j == t {
		b = t
		goto a
	}
	if j == 1 {
		goto o
	}
	J = j<<2 + 8
	u = l0 + J
	v = l1 + J
	w = j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	x = ag - ah
	if uint32(w) < 2 {
		k = x
		goto e
	}
	K = -4
	if x == 0 {
		u = u + K
		v = v + K
		w = w + -1
		goto u
	}
	k = x
	goto e
k:
	ac = m.G34
	if z != ac {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto v
	}
	A = 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_gt(f, float64(0)) == 0 {
		goto b
	}
	return 1
w:
	B = q & 3
	if base.F64_ge(f, float64(0)) == 0 {
		goto x
	}
	C = 1
	if uint32(C) < uint32(B) {
		b = C
		goto a
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
x:
	if B == 0 {
		goto b
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
q:
	ap = m.G20
	if h != ap {
		goto y
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G20
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto z
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
z:
	return base.B2i32(0 < S)
r:
	ai = m.G33
	if D != ai {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto A
	}
	L = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_lt(g, base.F64_convert_i32_s(aj*(L-y&3))) != 0 {
		b = L
		goto a
	}
	goto b
s:
	E = 3
	s = i & E
	F = r & E
	if !(uint32(s) <= uint32(F)) {
		o = -1
		goto d
	}
	if !(uint32(F) <= uint32(s)) {
		o = 1
		goto d
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = (H - int32(uint32(r)>>(uint(G)%32))) * (1 - s)
	if I != 0 {
		o = I
		goto d
	}
	j = H
	goto t
A:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto B
	}
	if base.F64_lt(g, float64(0)) == 0 {
		goto b
	}
	return 1
B:
	N = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	O = 1
	if uint32(O) < uint32(N) {
		goto b
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		b = O
		goto a
	}
D:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if c != 0 {
		goto E
	}
	return -1
C:
	if N == 0 {
		return 1
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto D
E:
	ak = m.G12
	if c == ak {
		goto g
	}
	al = m.G11
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto F
	}
g:
	an = m.G12
	l = base.B2i32(c == an)
G:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		b = l
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return l
F:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ao
	goto G
y:
	at = m.G35
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G35
	if T != au {
		goto I
	}
	av = Fn5931(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G36
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G36
	if U != az {
		goto J
	}
	aA = Fn5933(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G36
	if T != aw {
		goto c
	}
	ax = Fn5932(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G35
	if U != aB {
		goto c
	}
	aC = Fn5934(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G12
	if d == aD {
		goto h
	}
	aE = m.G11
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G12
	n = base.B2i32(d == aG)
L:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		b = n
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
K:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	n = aH
	goto L
m:
	X = 0 - k
	goto n
l:
	aK = m.G12
	if e == aK {
		goto i
	}
	aL = m.G11
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G12
	p = base.B2i32(e == aN)
N:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		b = p
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		b = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return p
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	p = aO
	goto N
}
func Fn6407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var w, f, l, g, n, x, y, h, i, b, z, A, j, B, C, D int32
	var E, F, G, H, o, c, p, I, d, q, r, s, t, J, k, u int32
	var v, e int32
	_ = H
	w = m.G0
	f = w - 16
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l)+56))
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n == 0 {
		goto e
	}
	if l5 != 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = x
	b = 0
f:
	if l4 == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	o = z
j:
	c = 0
	p = o
k:
	I = m.G5
	d = m.Env.PySlice_New(m, i, p, I)
	a = m.M
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if c == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if d == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = k
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = k
b:
	m.G0 = f + 16
	return e
a:
	e = 0
	goto b
e:
	D = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	E = m.G1
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, E+58379, f)
	a = m.M
	goto a
g:
	B = *(*int32)(unsafe.Add(a, uint32(l5)))
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, B)
	a = m.M
	e = C
	goto b
h:
	y = m.G5
	if l6 == 0 {
		i = y
		b = 0
		goto f
	}
	h = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if h == 0 {
		goto a
	}
	i = h
	b = h
	goto f
i:
	A = m.G5
	if l7 == 0 {
		o = A
		goto j
	}
	j = m.Env.PyLong_FromSsize_t(m, l2)
	a = m.M
	if j != 0 {
		c = j
		p = j
		goto k
	}
	Fn6265(m, b)
	a = m.M
	goto a
}
func Fn6506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, e, ao, o, h, A, ap, aq, ar, B, as, at, C, D, p, au int32
	var E, b, r, F, f, av, aw, G, ax, s, H, t, I, u, J, v int32
	var K, L, ay, az, aA, N, O, P, Q, R, S, T, q, U, V, i int32
	var W, X, aB, aC, c, Y, Z, aD, k, aE, aF, w, aG, aH, aI, d int32
	var aJ, aK, aL, aM, aN, x, aa, ab, aO, l, ac, ad, aP, ae, aQ, af int32
	var aR, ag, aS, aT, y, j, n, ah, ai, aj, ak, z, aU, al, g, am int32
	_ = ar
	an = m.G0
	e = an - 16
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ao != 0 {
		am = 0
		goto q
	}
	if l2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if h != 0 {
		goto r
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 85806
	ap = m.G37
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, A+9457, e)
	a = m.M
a:
	z = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aU == z {
		g = z
		goto b
	}
	al = m.G1
	Fn6510(m)
	a = m.M
	Fn6298(m, al+31976, 972, al+1266)
	a = m.M
	g = z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6315(m, l0)
	a = m.M
	am = g
q:
	m.G0 = e + 16
	return am
r:
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	as = m.G30
	if B == as {
		goto s
	}
	at = m.G31
	if B != at {
		goto t
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		D = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	D = 0
u:
	b = h
	r = D
	F = 0
v:
	f = F
w:
	if r != 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = m.G30
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if av != aw {
		goto y
	}
	if G <= f {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(ax+f<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H < 1073741824 {
		u = s
		J = H
		goto i
	}
	v = s
j:
	S = v
	T = f + 1
z:
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = S
	if q == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = W + 1
A:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	c = m.Env.PyObject_VectorcallMethod(m, aC, e+8, int32(-2147483647), X)
	a = m.M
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
	if c == 0 {
		y = b
		goto g
	}
	aD = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[348])))
	aE = m.G5
	if k != aE {
		goto B
	}
	aF = m.G5
	if c != aF {
		goto d
	}
	l = 1
e:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto l
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		f = T
		goto w
	}
	aP = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ae {
		goto C
	}
	aQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ae + 1
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = m.G12
	if 1073741823 < af {
		g = aR
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	aS = m.G12
	if ag != 0 {
		g = aS
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aT = m.G12
	g = aT
	goto b
h:
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if j == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
g:
	j = 0
	n = y
	goto h
t:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	E = *(*int32)(unsafe.Add(a, uint32(au)+112))
	if E == 0 {
		y = p
		goto g
	}
	b = p
	r = E
	F = -1
	goto v
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
n:
	P = m.G11
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto b
	}
	R = m.G11
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto b
x:
	K = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K != 0 {
		S = K
		T = f
		goto z
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto c
	}
	ay = m.G25
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = Fn6326(m, L, az)
	a = m.M
	if aA == 0 {
		y = b
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	v = u
	goto j
y:
	if G <= f {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		v = t
		goto j
	}
	u = t
	J = I
	goto i
D:
	aO = m.Env.PyUnicode_Equal(m, c, k)
	a = m.M
	l = base.B2i32(aO != 0)
	goto e
d:
	d = m.Env.PyObject_RichCompare(m, c, k, int32(2))
	a = m.M
	if d == 0 {
		j = c
		n = b
		goto h
	}
	aJ = m.G12
	if d == aJ {
		goto o
	}
	aK = m.G11
	if d == aK {
		goto o
	}
	aL = m.G5
	if d != aL {
		goto E
	}
o:
	aM = m.G12
	x = base.B2i32(d == aM)
F:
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
	if x < 0 {
		j = c
		n = b
		goto h
	}
	l = x
	goto e
B:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = m.G33
	if w == aG {
		goto d
	}
	aH = m.G34
	if w != aH {
		goto G
	}
	if c != k {
		goto d
	}
	l = 1
	goto e
G:
	aI = m.G20
	if w != aI {
		goto d
	}
	if c != k {
		goto D
	}
	l = 1
	goto e
E:
	aN = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	x = aN
	goto F
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, Y, b, Z, s, t, x, aa, ab, f, l, ac, ad, ae, n, y int32
	var g, d, o, af, ag, ah, z, A, ai, aj, ak, al, B, C, D, E int32
	var u, F, j, G, am, H, an, ao, v, ap, aq, I, ar, J, as, at int32
	var au, av, c, K, L, aw, ax, N, ay, az, aA, p, aB, O, P, Q int32
	var R, q, r, S, T, e, U, aC, h, i, V, W, X, k int32
	var aD int64
	_, _ = ae, ah
	w = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	Z = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == w {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 61144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, o+94797, b)
	a = m.M
b:
	X = m.G1
	Fn6578(m, X+61131, 199, X+2443)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
d:
	if h == 0 {
		k = i
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		k = i
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto c
a:
	U = m.G1
	Fn6578(m, U+61131, e, U+2443)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	h = aC
	i = 0
	goto d
q:
	ai = m.G12
	if d == ai {
		goto h
	}
	aj = m.G11
	if d == aj {
		goto h
	}
	ak = m.G5
	if d != ak {
		goto r
	}
h:
	al = m.G12
	C = base.B2i32(d == al)
s:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if C == 0 {
		goto t
	}
	u = 201
	F = 0
	j = Fn6675(m, g, 1, F)
	a = m.M
	if j == F {
		e = u
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	G = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	H = b + 68
	an = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[351])))
	ao = m.G34
	v = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if an != v {
		goto u
	}
	I = 24
v:
	ar = m.G34
	J = *(*int32)(unsafe.Add(a, uint32(ar+I)))
	if J == 0 {
		goto j
	}
	as = m.G34
	at = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, as, H, -2147483646, 0)
	a = m.M
	c = at
w:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if c == 0 {
		e = u
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+87)))
	if ax&1 == 0 {
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = ay * (1 - N&3)
l:
	if p != -1 {
		goto m
	}
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto m
	}
	q = c
	r = 201
z:
	S = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < S {
		e = r
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = T
	if T != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	e = r
	goto a
A:
	if f == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
e:
	d = Fn6675(m, g, 1, 0)
	a = m.M
	if d != 0 {
		goto q
	}
	e = 200
	goto a
f:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	g = n
	goto e
g:
	aa = m.G1
	ab = Fn6669(m, l3, l1+l2<<2, b+64, b+60, l2, s, aa+61144)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab < 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 61144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+94797, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	goto g
r:
	B = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= B {
		C = B
		goto s
	}
	q = d
	r = 200
	goto z
t:
	R = Fn6675(m, g, 2, 0)
	a = m.M
	if R != 0 {
		h = g
		i = R
		goto d
	}
	e = 203
	goto a
j:
	au = m.G34
	av = m.Env.PyObject_VectorcallDict(m, au, H, int32(-2147483646), int32(0))
	a = m.M
	c = av
	goto w
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v)+85)))
	if ap&8 == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)+28))
	I = aq
	goto v
x:
	aA = Fn6676(m, c)
	a = m.M
	p = aA
	goto l
y:
	az = m.Env.PyLong_AsLong(m, c)
	a = m.M
	p = az
	goto l
m:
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
	Q = m.Env.PyUnicode_FromOrdinal(m, p)
	a = m.M
	if Q == 0 {
		e = u
		goto a
	}
	h = g
	i = Q
	goto d
}
func Fn6708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, z, ac, j, A, r, B, s, C, ad, ae, t, D, u, E int32
	var k, af, ag, ah, ai, aj, F, v, w, G, ak, H, I, x, e, f int32
	var al, am, an, ao, J, g, c, K, ap, aq, l, L, N, O, P, Q int32
	var R, S, ar, y, n, T, d, U, V, h, o, as, at, au, p, W int32
	var X, q, Y, Z, aa, i int32
	var av int64
	_, _ = ah, au
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto i
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 78162
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+94797, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aa = m.G1
	Fn6578(m, aa+78142, 347, aa+2443)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 78162
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, o+94797, b+32)
	a = m.M
	goto b
q:
	h = e + 2
	goto a
r:
	h = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aq, b+56, int32(-2147483646), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if l == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q <= 1073741823 {
		goto u
	}
	d = c
g:
	if g == 0 {
		i = d
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = d
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
l:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
w:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak == 0 {
		h = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto w
	}
	x = H
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 72 + x<<2
x:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == 0 {
		h = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if am != 0 {
		goto y
	}
	h = e + 1
	goto a
n:
	ai = m.G1
	aj = Fn6669(m, l3, A, b+56, b+72, l2, j, ai+78162)
	a = m.M
	if aj < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ad = m.G1
	ae = Fn6669(m, l3, A, b+56, b+72, l2, j, ad+78162)
	a = m.M
	if ae < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ao == 0 {
		goto r
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto x
	}
	goto e
m:
	if 1073741823 < y {
		d = n
		goto g
	}
	T = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		d = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = n
	goto g
t:
	S = m.G1
	Fn6578(m, S+78142, 348, S+2443)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ar
	n = 0
	goto m
u:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	y = R
	n = c
	goto m
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, y, ac, j, z, r, A, s, B, ad, ae, t, C, u, D int32
	var k, af, ag, ah, ai, aj, E, v, w, F, ak, G, H, x, e, f int32
	var al, am, an, ao, I, d, ap, aq, J, K, L, c, g, N, O, P int32
	var Q, R, h, l, S, T, U, V, i, n, ar, as, at, o, W, X int32
	var p, Y, Z, aa, q int32
	var au int64
	_, _ = ah, at
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	au = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 60080
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+94797, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	aa = m.G1
	Fn6578(m, aa+60017, 504, aa+2443)
	a = m.M
	q = 0
f:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 60080
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 24961
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+94797, b+32)
	a = m.M
	goto b
p:
	i = e + 2
	goto a
q:
	i = e + 3
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = m.G20
	if ap != aq {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		c = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
	c = d
k:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
t:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = c
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
u:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
v:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		h = g
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		h = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto h
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		q = h
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		q = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = h
	goto f
l:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak == 0 {
		i = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 72 + x<<2
y:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al == 0 {
		i = e
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if am != 0 {
		goto z
	}
	i = e + 1
	goto a
m:
	ai = m.G1
	aj = Fn6669(m, l3, z, b+56, b+72, l2, j, ai+60080)
	a = m.M
	if aj < 0 {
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
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ad = m.G1
	ae = Fn6669(m, l3, z, b+56, b+72, l2, j, ad+60080)
	a = m.M
	if ae < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto l
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto j
z:
	an = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if an == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ao == 0 {
		goto q
	}
	I = e + 4
	if I != 2 {
		e = I
		f = f + 16
		goto y
	}
	goto d
r:
	K = m.Env.PyObject_Str(m, d)
	a = m.M
	if K != 0 {
		c = K
		goto k
	}
	L = m.G1
	Fn6578(m, L+60017, 510, L+2443)
	a = m.M
	h = 0
	goto g
s:
	P = m.G1
	Fn6578(m, P+60017, 511, P+2443)
	a = m.M
	goto v
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, z, aj, s, t, A, u, B, ak, al, C, am, D, an, E int32
	var v, ao, j, ap, aq, ar, k, F, G, l, H, w, x, I, as, J int32
	var at, K, au, e, av, L, N, O, aw, ax, ay, n, P, Q, R, c int32
	var S, o, y, az, aA, T, g, d, h, U, aB, aC, p, V, W, X int32
	var Y, Z, aa, ab, ac, ad, f, q, ae, af, r, ag, ah, i int32
	var aD int64
	_, _, _ = ar, av, ay
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto e
	}
	if s == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 74495
	av = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	L = e + 7248
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 1 {
		goto t
	}
	N = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	if l2 < 1 {
		goto v
	}
	O = e + 24961
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, e+94797, b)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	R = m.G1
	Fn6578(m, R+73822, 513, R+2443)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		i = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		i = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = f
	goto c
d:
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		f = ab
		goto g
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	f = ad
	goto g
x:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
m:
	Y = m.G1
	Fn6578(m, Y+73822, X, Y+2443)
	a = m.M
	f = 0
	goto g
a:
	if g == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	p = m.Env.PyObject_VectorcallMethod(m, aC, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if p != 0 {
		goto x
	}
	X = 515
	goto m
i:
	S = m.G12
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	y = base.B2i32(c == S)
	if c == S {
		g = y
		d = o
		h = c
		goto a
	}
	az = m.G11
	if c == az {
		g = y
		d = o
		h = c
		goto a
	}
	aA = m.G5
	if c == aA {
		g = y
		d = o
		h = c
		goto a
	}
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= T {
		g = T
		d = o
		h = c
		goto a
	}
	X = 514
	goto m
j:
	switch l2 + -1 {
	case 0:
		w = 0
		goto o
	case 1:
		goto z
	default:
		goto q
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
k:
	ak = m.G1
	al = Fn6669(m, l3, l1+l2<<2, b+56, b+72, l2, s, ak+74495)
	a = m.M
	if al < 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C != 0 {
		v = C
		goto A
	}
	am = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < D {
		goto B
	}
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = D + 1
B:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	v = E
A:
	if l2 != 0 {
		c = v
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao != 0 {
		c = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+94797, b+32)
	a = m.M
	goto e
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto k
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto l
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	if w != 0 {
		c = w
		goto i
	}
	as = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < J {
		goto F
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = J + 1
F:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = 0
	d = au
	h = K
	goto a
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	w = l
	goto o
r:
	L = e + 7675
	goto s
t:
	N = 1
	goto u
v:
	O = e + 95378
	goto w
}
func Fn6795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, l, I, aC, C, aD, n, J, K, aE, aF, aG, L, g, aH, N int32
	var aI, O, aJ, aK, d, P, Q, R, S, aL, aM, T, U, V, t, aN int32
	var W, aO, D, u, v, w, X, b, x, o, e, f, aP, aQ, Y, aR int32
	var E, Z, F, aa, G, ab, H, ac, ad, aS, aT, aU, ae, af, ag, ah int32
	var ai, aj, c, p, ak, al, am, aV, aW, aX, an, ao, aY, aZ, y, ap int32
	var aq, ar, as, i, h, j, k, at, au, z, A, B, av, aw, q, r int32
	var ax, s, ay, az, aA int32
	aB = m.G0
	l = aB - 16
	m.G0 = l
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[360])))
	C = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[361])))
	aD = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aC, C, aD)
	a = m.M
	if n == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		g = n
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
	g = n
h:
	aH = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[362])))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if O == 0 {
		goto r
	}
	aJ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, g, N)
	a = m.M
	d = aJ
s:
	if d != 0 {
		goto t
	}
	P = 0
	i = P
	h = g
	j = P
	k = 66
a:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if j == 0 {
		q = i
		r = k
		goto b
	}
	z = i
	A = j
	B = k
u:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		q = z
		r = B
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	if aw != 0 {
		q = z
		r = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	q = z
	r = B
b:
	ax = m.G1
	Fn6747(m, ax+23267, r, ax+4249)
	a = m.M
	s = q
	ay = 0
v:
	if s == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	m.G0 = l + 16
	return ay
j:
	q = 0
	r = 66
	goto b
q:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto w
	}
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_GivenExceptionMatches(m, K, aF)
	a = m.M
	if aG == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	L = Fn6754(m, C)
	a = m.M
	if L == 0 {
		goto j
	}
	g = L
	goto h
r:
	aK = m.Env.PyObject_GetAttr(m, g, N)
	a = m.M
	d = aK
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = m.G30
	if S == aL {
		goto x
	}
	aM = m.G31
	if S != aM {
		goto y
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T <= 1073741823 {
		goto z
	}
	b = d
	x = 0
	o = 0
f:
	e = x
	f = 0
c:
	if o != 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = m.G30
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aP != aQ {
		goto B
	}
	if Y <= e {
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(aR+e<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z < 1073741824 {
		G = E
		ab = Z
		goto l
	}
	H = E
m:
	c = H
	p = e + 1
C:
	if f == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	am = 0
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[363])))
	aX = m.Env.PyObject_HasAttrWithError(m, c, aW)
	a = m.M
	switch aX + 1 {
	case 0:
		i = c
		h = b
		j = am
		k = 67
		goto a
	case 1:
		e = p
		f = c
		goto c
	default:
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
D:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ao
	aY = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	y = m.Env.PyObject_VectorcallMethod(m, aZ, l+8, int32(-2147483647), ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto n
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if y != 0 {
		goto E
	}
	i = c
	h = b
	j = am
	k = 68
	goto a
o:
	if 1073741823 < D {
		b = u
		x = v
		o = w
		goto f
	}
	X = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		b = u
		x = v
		o = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = u
	x = v
	o = w
	goto f
y:
	t = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if t != 0 {
		goto F
	}
	z = 0
	A = d
	B = 66
	goto u
z:
	U = T + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	V = 0
	D = U
	u = d
	v = V
	w = V
	goto o
F:
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	if W == 0 {
		i = 0
		h = t
		j = d
		k = 66
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	D = aO
	u = t
	v = -1
	w = W
	goto o
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ae {
		goto p
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	if af != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
p:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		aj = ag
		goto G
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	aj = ai
G:
	s = f
	ay = aj
	goto v
A:
	ac = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ac != 0 {
		c = ac
		p = e
		goto C
	}
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto d
	}
	aS = m.G25
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = Fn6794(m, ad, aT)
	a = m.M
	if aU != 0 {
		goto H
	}
	i = f
	h = b
	j = 0
	k = 66
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
	H = G
	goto m
B:
	if Y <= e {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		H = F
		goto m
	}
	G = F
	ab = aa
	goto l
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
E:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		e = p
		f = c
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		e = p
		f = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = p
	f = c
	goto c
}
func Fn6962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 67426
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+94797, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn6886(m, aa+67399, 241, aa+3352)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 67426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+94797, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn6942(m, l3, C, b+64, b+80, l2, g, ah+67426)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn6942(m, l3, C, b+64, b+80, l2, g, ac+67426)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, s, t, x, u, af, ag, i, o, ah, ai, aj, p int32
	var y, e, z, ak, v, al, l, A, q, am, an, ao, B, C, D, ap int32
	var aq, ar, E, f, as, F, at, G, au, av, c, H, I, aw, ax, ay int32
	var az, aA, J, K, aB, L, d, aC, N, aD, O, aE, aF, P, aG, aH int32
	var aI, Q, r, R, S, T, U, V, W, X, aJ, Y, g, h, Z, aK int32
	var j, k, aa, ab, ac, n int32
	var aL int64
	_, _ = aj, ao
	w = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ae = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aL
	if l3 == w {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 84778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+94797, b)
	a = m.M
b:
	ac = m.G1
	Fn7008(m, ac+84735, 738, ac+4278)
	a = m.M
	n = 0
c:
	m.G0 = b + 64
	return n
d:
	if j == 0 {
		n = k
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		n = k
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		n = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = k
	goto c
a:
	Fn6965(m, h)
	a = m.M
	Fn6965(m, g)
	a = m.M
	Z = m.G1
	Fn7008(m, Z+84735, 738, Z+4278)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = aK
	k = 0
	goto d
i:
	Y = 0
	g = Y
	h = Y
	goto a
e:
	as = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[369])))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if G == 0 {
		goto p
	}
	au = m.T0[G].(func(*base.Module, int32, int32) int32)(m, f, F)
	a = m.M
	c = au
q:
	if c != 0 {
		goto r
	}
	g = 0
	h = f
	goto a
s:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto t
	}
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_GivenExceptionMatches(m, D, aq)
	a = m.M
	if ar == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	E = Fn7015(m, v)
	a = m.M
	if E == 0 {
		goto i
	}
	f = E
	goto e
u:
	if i == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
f:
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[367])))
	v = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[368])))
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, ak, v, al)
	a = m.M
	if l == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		f = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
	f = l
	goto e
g:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	e = p
	goto f
h:
	u = 0
	af = m.G1
	ag = Fn7196(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, af+84778, u)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < u {
		goto u
	}
	if l2 != 0 {
		e = i
		goto f
	}
	if i != 0 {
		e = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, o+94797, b+32)
	a = m.M
	goto b
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
p:
	av = m.Env.PyObject_GetAttr(m, f, F)
	a = m.M
	c = av
	goto q
r:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aw = m.G1
	ax = m.G5
	ay = m.G10
	if e != ax {
		goto x
	}
	V = aw + 55662
	W = 0
	X = ay
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, aJ, V)
	a = m.M
	g = c
	h = W
	goto a
x:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G9
	if az != aA {
		goto z
	}
	J = m.Env.PyDict_Copy(m, e)
	a = m.M
	if J != 0 {
		d = J
		goto k
	}
	g = c
	h = 0
	goto a
k:
	aC = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[370])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aD)+64))
	if O == 0 {
		goto A
	}
	aE = m.G1
	aF = m.Env.Py_EnterRecursiveCall(m, aE+12646)
	a = m.M
	if aF != 0 {
		g = c
		h = d
		goto a
	}
	P = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, c, N, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P != 0 {
		r = P
		goto l
	}
	aG = m.G1
	aH = m.G14
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI != 0 {
		g = c
		h = d
		goto a
	}
	V = aG + 45831
	W = d
	X = aH
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	aB = m.G9
	L = Fn7000(m, aB, b+60, -2147483647, K)
	a = m.M
	if L != 0 {
		d = L
		goto k
	}
	g = c
	h = 0
	goto a
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto m
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		j = e
		k = r
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		j = e
		k = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = e
	k = r
	goto d
A:
	Q = m.Env.PyObject_Call(m, c, N, d)
	a = m.M
	if Q == 0 {
		g = c
		h = d
		goto a
	}
	r = Q
	goto l
}
func Fn7307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, q, r, x, s, af, ag, e, l, ah, ai, aj, n int32
	var y, o, t, ak, al, c, z, A, am, u, an, g, B, p, ao, ap int32
	var aq, C, D, E, ar, as, at, F, d, au, G, av, H, aw, ax, f int32
	var I, J, K, ay, az, L, N, O, P, Q, R, S, h, T, v, U int32
	var V, W, X, Y, Z, aA, i, j, aa, ab, ac, k int32
	var aB int64
	_, _ = aj, aq
	w = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	ae = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == w {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 48917
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, p+94797, b)
	a = m.M
a:
	ac = m.G1
	Fn7008(m, ac+48890, 782, ac+4278)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
i:
	if j == 0 {
		k = i
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		k = i
		goto c
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		k = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
	goto c
b:
	Z = m.G1
	Fn7008(m, Z+48890, 791, Z+4278)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = 0
	j = aA
	goto i
j:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto d
	}
	v = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		V = v
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto d
	}
	V = U
r:
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if h == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
k:
	h = 0
	goto j
e:
	au = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[374])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if H == 0 {
		goto s
	}
	aw = m.T0[H].(func(*base.Module, int32, int32) int32)(m, d, G)
	a = m.M
	f = aw
t:
	if f == 0 {
		h = d
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	K = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	L = m.Env.PyObject_VectorcallMethod(m, az, b+64, int32(-2147483645), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto n
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if L != 0 {
		i = L
		j = o
		goto i
	}
	goto b
u:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto v
	}
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_GivenExceptionMatches(m, E, as)
	a = m.M
	if at == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	F = Fn7015(m, u)
	a = m.M
	if F == 0 {
		goto k
	}
	d = F
	goto e
w:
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
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[372])))
	c = Fn7000(m, al, b+68, -2147483647, t)
	a = m.M
	if c == t {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
x:
	A = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[367])))
	u = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[373])))
	an = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, am, u, an)
	a = m.M
	if g == 0 {
		goto u
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		d = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	d = g
	goto e
g:
	if l2 != 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	o = n
	goto f
h:
	s = 0
	af = m.G1
	ag = Fn7196(m, l3, l1+l2<<2, b+64, s, b+60, l2, q, af+48917, s)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag < s {
		goto w
	}
	if l2 != 0 {
		o = e
		goto f
	}
	if e != 0 {
		o = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 48917
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+94797, b+32)
	a = m.M
	goto a
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto h
s:
	ax = m.Env.PyObject_GetAttr(m, d, G)
	a = m.M
	f = ax
	goto t
}
func Fn7912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11809
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+94797, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn7863(m, aa+11768, 29, aa+3424)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 11809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+94797, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn7903(m, l3, C, b+64, b+80, l2, g, ah+11809)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn7903(m, l3, C, b+64, b+80, l2, g, ac+11809)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn7914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[376])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[377])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 45823
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+94797, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn7863(m, aa+45782, 38, aa+3424)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 45823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+94797, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn7903(m, l3, C, b+64, b+80, l2, g, ah+45823)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn7903(m, l3, C, b+64, b+80, l2, g, ac+45823)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn8391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, af, b, ag, v, w, y, ah, ai, g, o, aj, ak, al, p, z int32
	var d, am, A, an, B, ao, q, ap, aq, ar, C, D, as, h, i, at int32
	var r, au, av, aw, E, c, F, G, ax, H, ay, I, az, aA, e, aB int32
	var s, aC, aD, aE, J, f, K, L, aF, aG, N, aH, aI, O, P, Q int32
	var R, S, T, U, V, W, X, Y, Z, j, k, l, aa, ab, t, u int32
	var ac, ad, ae, n int32
	var aJ int64
	_, _ = al, ar
	x = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == x {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 47297
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+94797, b)
	a = m.M
a:
	ae = m.G1
	Fn8063(m, ae+47198, 767, ae+1558)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
g:
	i = 0
	if h == i {
		j = i
		k = i
		l = i
		goto c
	}
	at = m.G1
	r = m.Env.PyObject_Str(m, h)
	a = m.M
	if r == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[380])))
	av = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aw = m.G20
	if av == aw {
		c = r
		goto p
	}
	E = Fn8249(m, r, au)
	a = m.M
	if E == 0 {
		goto h
	}
	c = E
p:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ax = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[381])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if I == 0 {
		goto q
	}
	az = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	e = az
r:
	if e != 0 {
		goto s
	}
	U = 0
t:
	j = U
	k = c
	l = 0
c:
	Fn8022(m, l)
	a = m.M
	Fn8022(m, k)
	a = m.M
	Fn8022(m, j)
	a = m.M
	aa = m.G1
	Fn8063(m, aa+47198, 769, aa+1558)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		n = i
		goto b
	}
	t = ab
	u = i
u:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		n = u
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ad
	if ad != 0 {
		n = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	n = u
	goto b
v:
	as = m.Env.PyObject_GetAttr(m, d, A)
	a = m.M
	h = as
	goto g
w:
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[379])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto v
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, A)
	a = m.M
	h = ao
	goto g
e:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	d = p
	goto d
f:
	ah = m.G1
	ai = Fn8248(m, l3, l1+l2<<2, b+64, b+60, l2, v, ah+47297)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai < 0 {
		goto w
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 47297
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+94797, b+32)
	a = m.M
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto f
h:
	Z = 0
	j = Z
	k = Z
	l = h
	goto c
q:
	aA = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	e = aA
	goto r
z:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto j
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto k
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	t = d
	u = T
	goto u
s:
	aB = m.G1
	s = m.Env.PyObject_Str(m, e)
	a = m.M
	if s == 0 {
		j = 0
		k = c
		l = e
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[380])))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aE = m.G20
	if aD == aE {
		f = s
		goto l
	}
	J = Fn8249(m, s, aC)
	a = m.M
	if J != 0 {
		f = J
		goto l
	}
	j = 0
	k = c
	l = e
	goto c
l:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto m
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = 25
	Q = 31
	R = 2
	S = 7
	T = Fn8292(m, b+64, 3, aH+aI+1, O<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(O)>>(uint(R)%32))&S|(N<<(uint(P)%32)>>(uint(Q)%32)+int32(uint32(N)>>(uint(R)%32))&S))
	a = m.M
	if T != 0 {
		goto z
	}
	U = f
	goto t
}
func Fn8416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, l, au, g, n, A, av, aw, ax, B, ay, az, C, D, o, aA int32
	var E, b, s, F, e, aB, aC, G, aD, t, H, u, I, J, v, w int32
	var K, L, aE, aF, aG, N, O, P, Q, R, x, S, p, T, U, aH int32
	var q, aI, V, aJ, W, aK, aL, h, X, y, aM, Y, Z, aa, aN, r int32
	var aO, ab, aP, ac, aQ, aR, i, ad, aS, ae, af, ag, aT, ah, aU, ai int32
	var aV, aj, aW, aX, ak, al, aY, aZ, a0, am, c, f, d, an, ao, ap int32
	var aq, j, z, a1, ar, k, as int32
	_, _ = ax, a0
	at = m.G0
	l = at - 32
	m.G0 = l
	au = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if au != 0 {
		as = 0
		goto o
	}
	if l2 != 0 {
		goto p
	}
	j = 1079
a:
	z = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == z {
		k = z
		goto b
	}
	ar = m.G1
	Fn8270(m)
	a = m.M
	Fn8063(m, ar+31976, j, ar+1558)
	a = m.M
	k = z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8074(m, l0)
	a = m.M
	as = k
o:
	m.G0 = l + 32
	return as
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if n == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = A + 85806
		av = m.G37
		aw = *(*int32)(unsafe.Add(a, uint32(av)))
		ax = m.Env.PyErr_Format(m, aw, A+9457, l)
		a = m.M
		j = 1081
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ay = m.G30
	if B == ay {
		goto q
	}
	az = m.G31
	if B != az {
		goto r
	}
q:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		D = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 1
	D = 0
s:
	b = n
	s = D
	F = 0
t:
	e = F
f:
	if s != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = m.G30
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aB != aC {
		goto v
	}
	if G <= e {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(aD+e<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		J = H
		v = t
		goto g
	}
	w = t
h:
	x = e + 1
	S = w
w:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	if p == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if q != 0 {
		goto x
	}
	ak = 1079
y:
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = al + 51033
	aY = m.G16
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, al+55760, l+16)
	a = m.M
	c = ak
	f = b
	d = 0
c:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if d == 0 {
		j = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		j = c
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		j = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = c
	goto a
j:
	c = 1081
	f = am
	d = 0
	goto c
r:
	o = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if o == 0 {
		j = 1081
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	if E == 0 {
		am = o
		goto j
	}
	b = o
	s = E
	F = -1
	goto t
k:
	aT = m.G12
	ah = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ah {
		goto z
	}
	aU = m.G12
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah + 1
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aV = m.G12
	if 1073741823 < ai {
		k = aV
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	aW = m.G12
	if aj != 0 {
		k = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aX = m.G12
	k = aX
	goto b
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	P = m.G11
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		k = P
		goto b
	}
	R = m.G11
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	k = R
	goto b
u:
	K = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if K != 0 {
		x = e
		S = K
		goto w
	}
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto d
	}
	aE = m.G25
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = Fn8086(m, L, aF)
	a = m.M
	if aG == 0 {
		am = b
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	w = v
	goto h
v:
	if G <= e {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+16+e<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		w = u
		goto h
	}
	J = I
	v = u
	goto g
x:
	aI = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[379])))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if W == 0 {
		goto A
	}
	aK = m.T0[W].(func(*base.Module, int32, int32) int32)(m, q, V)
	a = m.M
	h = aK
B:
	X = 1079
	y = 0
	if h == y {
		c = X
		f = b
		d = y
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = m.Env.PySequence_Contains(m, aM, h)
	a = m.M
	if 0 <= Y {
		goto C
	}
	c = X
	f = b
	d = h
	goto c
A:
	aL = m.Env.PyObject_GetAttr(m, q, V)
	a = m.M
	h = aL
	goto B
C:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if Y != 1 {
		e = x
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if r == 0 {
		ak = 1080
		goto y
	}
	aO = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[383])))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ac == 0 {
		goto D
	}
	aQ = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, r, ab)
	a = m.M
	i = aQ
E:
	ad = 1080
	if i == 0 {
		c = ad
		f = b
		d = y
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = m.Env.PySequence_Contains(m, aS, i)
	a = m.M
	if 0 <= ae {
		goto F
	}
	c = ad
	f = b
	d = i
	goto c
D:
	aR = m.Env.PyObject_GetAttr(m, r, ab)
	a = m.M
	i = aR
	goto E
F:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if ae != 1 {
		e = x
		goto f
	}
	goto k
	goto k
}
func Fn8417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aq, f, ar, z, g, h, A, as, at, au, B, av, aw, C, D, E int32
	var n, s, F, G, ax, H, b, o, t, i, ay, az, I, aA, u, J int32
	var v, K, L, w, x, N, O, aB, aC, aD, P, Q, R, S, T, U int32
	var V, p, W, X, aE, q, Y, aF, aG, aH, aI, Z, aJ, aa, aK, aL int32
	var j, y, aM, ab, ac, ad, aN, r, ae, aO, aP, aQ, aR, af, aS, ag int32
	var aT, aU, k, ah, aV, ai, aj, ak, aW, al, aX, am, aY, an, aZ, a0 int32
	var c, d, e, a1, ao, l, ap int32
	_, _, _ = au, aH, aQ
	aq = m.G0
	f = aq - 48
	m.G0 = f
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ar != 0 {
		ap = 0
		goto m
	}
	z = 0
	if l2 != 0 {
		goto n
	}
	s = 1082
g:
	F = 0
	c = s
	d = F
	e = F
a:
	Fn8022(m, d)
	a = m.M
	Fn8022(m, e)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a1 == 0 {
		l = z
		goto b
	}
	ao = m.G1
	Fn8270(m)
	a = m.M
	Fn8063(m, ao+31976, c, ao+1558)
	a = m.M
	l = z
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8074(m, l0)
	a = m.M
	ap = l
m:
	m.G0 = f + 48
	return ap
d:
	i = t
o:
	if o != 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = m.G30
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ay != az {
		goto q
	}
	if I <= i {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(aA+i<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if J < 1073741824 {
		L = J
		w = u
		goto h
	}
	x = u
i:
	U = i + 1
	V = x
r:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = V
	if p == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	aE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if q != 0 {
		goto s
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y + 51033
	aF = m.G16
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, Y+55760, f+16)
	a = m.M
	c = 1082
	d = b
	e = 0
	goto a
t:
	G = 0
	ax = *(*int32)(unsafe.Add(a, uint32(n)+4))
	H = *(*int32)(unsafe.Add(a, uint32(ax)+112))
	if H == G {
		c = E
		d = n
		e = G
		goto a
	}
	b = n
	o = H
	t = -1
	goto d
n:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if h == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(f))) = A + 85806
		as = m.G37
		at = *(*int32)(unsafe.Add(a, uint32(as)))
		au = m.Env.PyErr_Format(m, at, A+9457, f)
		a = m.M
		s = 1084
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = m.G30
	if B == av {
		goto u
	}
	aw = m.G31
	if B != aw {
		goto v
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C <= 1073741823 {
		goto w
	}
	b = h
	o = 0
	t = 0
	goto d
v:
	E = 1084
	n = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if n != 0 {
		goto t
	}
	s = E
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	D = 0
	b = h
	o = D
	t = D
	goto d
x:
	aW = m.G11
	al = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < al {
		goto y
	}
	aX = m.G11
	*(*int32)(unsafe.Add(a, uint32(aX))) = al + 1
y:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	aY = m.G11
	if 1073741823 < am {
		l = aY
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	aZ = m.G11
	if an != 0 {
		l = aZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	a0 = m.G11
	l = a0
	goto b
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		l = R
		goto b
	}
	T = m.G12
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	l = T
	goto b
p:
	N = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if N != 0 {
		U = i
		V = N
		goto r
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto c
	}
	aB = m.G25
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = Fn8086(m, O, aC)
	a = m.M
	if aD != 0 {
		goto z
	}
	c = 1084
	d = b
	e = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
	x = w
	goto i
q:
	if I <= i {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+16+i<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		x = v
		goto i
	}
	L = K
	w = v
	goto h
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
s:
	aI = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[379])))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	if aa == 0 {
		goto A
	}
	aK = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, q, Z)
	a = m.M
	j = aK
B:
	y = 0
	if j != 0 {
		goto C
	}
	c = 1082
	d = b
	e = y
	goto a
A:
	aL = m.Env.PyObject_GetAttr(m, q, Z)
	a = m.M
	j = aL
	goto B
C:
	aM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = m.Env.PySequence_Contains(m, aM, j)
	a = m.M
	if !(0 <= ab) {
		c = 1082
		d = b
		e = j
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ac {
		goto k
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ad
	if ad != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if ab != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	r = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if r != 0 {
		goto D
	}
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ae + 51033
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, ae+55760, f+32)
	a = m.M
	c = 1083
	d = b
	e = y
	goto a
f:
	goto x
D:
	aR = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[383])))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ag == 0 {
		goto E
	}
	aT = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, r, af)
	a = m.M
	k = aT
F:
	ah = 1083
	if k == 0 {
		c = ah
		d = b
		e = y
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = m.Env.PySequence_Contains(m, aV, k)
	a = m.M
	if 0 <= ai {
		goto G
	}
	c = ah
	d = b
	e = k
	goto a
E:
	aU = m.Env.PyObject_GetAttr(m, r, af)
	a = m.M
	k = aU
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if ai == 0 {
		i = U
		goto o
	}
	goto f
	goto f
}
func Fn8431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ak, b, al, s, t, G, am, an, f, j, ao, ap, aq, k, H int32
	var d, ar, as, I, l, at, au, av, J, K, u, L, h, v, aw, ax int32
	var c, N, O, w, P, ay, Q, az, aA, aB, aC, R, S, aD, x, T int32
	var U, V, W, aE, aF, aG, aH, e, X, Y, aI, aJ, Z, aa, ab, aK int32
	var aL, ac, n, ad, ae, y, z, A, B, o, C, D, af, E, p, q int32
	var ag, ah, g, r, ai, aj, i int32
	var aM int64
	_, _, _ = aq, av, aC
	F = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	al = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	if l3 == F {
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
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 35396
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 95378
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, l+94797, b+16)
	a = m.M
a:
	L = m.G1
	Fn8063(m, L+35378, 1254, L+1558)
	a = m.M
	i = 0
b:
	m.G0 = b + 96
	return i
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == 0 {
		i = g
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		i = g
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = g
	goto b
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		g = q
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		g = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = q
	goto c
d:
	Fn8022(m, C)
	a = m.M
	Fn8022(m, B)
	a = m.M
	af = m.G1
	Fn8063(m, af+35378, D, af+1558)
	a = m.M
	E = 0
	if o == E {
		g = E
		goto c
	}
	p = o
	q = E
	goto i
e:
	B = y
	o = 0
	C = z
	D = A
	goto d
s:
	aD = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[385])))
	T = m.G30
	U = *(*int32)(unsafe.Add(a, uint32(T)+52))
	V = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if V == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if W == 0 {
		goto j
	}
	aE = m.T0[W].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	e = aE
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	if e == 0 {
		y = c
		z = w
		A = v
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[384])))
	Z = m.Env.PyUnicode_Join(m, aJ, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = 1261
	ab = 0
	if Z != 0 {
		goto t
	}
	B = ab
	o = e
	C = 0
	D = aa
	goto d
m:
	y = 0
	z = R
	A = S
	goto e
n:
	v = 1260
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[384])))
	c = m.Env.PyUnicode_Split(m, h, ax, int32(-1))
	a = m.M
	if c == 0 {
		R = h
		S = v
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = m.G30
	if P == ay {
		goto s
	}
	Q = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 7334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, Q+24732, b)
	a = m.M
	y = c
	z = w
	A = v
	goto e
u:
	u = m.Env.PyObject_Str(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	if u != 0 {
		h = u
		goto n
	}
	R = 0
	S = 1260
	goto m
v:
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
f:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = m.G20
	if ar != as {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	h = d
	goto n
g:
	if l2 != 1 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	d = k
	goto f
h:
	am = m.G1
	an = Fn8248(m, l3, l1+l2<<2, b+80, b+92, l2, s, am+35396)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an < 0 {
		goto v
	}
	if l2 != 0 {
		d = f
		goto f
	}
	if f != 0 {
		d = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j + 35396
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + 95378
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, j+94797, b+48)
	a = m.M
	goto a
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	goto h
j:
	if U == 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if aF != 0 {
		aG = Fn8423(m, c, x)
		a = m.M
		e = aG
		goto k
	}
z:
	aH = Fn8424(m, c, x)
	a = m.M
	e = aH
	goto k
t:
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[386])))
	ac = Fn8250(m, b+80, aL)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ac == 0 {
		B = ab
		o = e
		C = n
		D = aa
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	p = e
	q = ac
	goto i
}
func Fn8514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, af, b, ag, s, t, B, ah, ai, h, n, aj, ak, al, o, C int32
	var d, am, D, an, E, ao, p, ap, aq, ar, F, G, as, e, u, v int32
	var at, H, au, I, av, aw, c, J, K, ax, ay, az, aA, L, N, O int32
	var i, P, aB, Q, aC, R, aD, aE, f, S, aF, T, aG, U, aH, aI int32
	var g, V, W, k, w, j, X, Y, Z, x, y, z, aa, ab, q, r int32
	var ac, ad, ae, l int32
	var aJ int64
	_, _ = al, ar
	A = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ag = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aJ
	if l3 == A {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto b
	}
	if s == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 47011
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, p+94797, b)
	a = m.M
b:
	ae = m.G1
	Fn8063(m, ae+46989, 2358, ae+1558)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
g:
	u = 2370
	v = 0
	if e == v {
		X = u
		goto h
	}
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[387])))
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto r
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	c = av
s:
	if c != 0 {
		goto t
	}
	x = e
	y = 0
	z = u
i:
	Fn8022(m, x)
	a = m.M
	Fn8022(m, y)
	a = m.M
	aa = m.G1
	Fn8063(m, aa+46989, z, aa+1558)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		l = v
		goto c
	}
	q = ab
	r = v
u:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		l = r
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = r
	goto c
v:
	as = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	e = as
	goto g
w:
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
d:
	am = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[379])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if E == 0 {
		goto v
	}
	ao = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	e = ao
	goto g
e:
	if l2 != 1 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto d
f:
	ah = m.G1
	ai = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, s, ah+47011)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto w
	}
	if l2 != 0 {
		d = h
		goto d
	}
	if h != 0 {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 47011
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+94797, b+32)
	a = m.M
	goto b
p:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto f
j:
	x = 0
	y = Y
	z = Z
	goto i
h:
	Y = 0
	Z = X
	goto j
r:
	aw = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	c = aw
	goto s
t:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	ax = m.G12
	if c == ax {
		goto l
	}
	ay = m.G11
	if c == ay {
		goto l
	}
	az = m.G5
	if c != az {
		goto z
	}
l:
	aA = m.G12
	O = base.B2i32(c == aA)
A:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if O == 0 {
		goto B
	}
	if 1073741823 < i {
		goto m
	}
	P = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	aB = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[383])))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if R == 0 {
		goto C
	}
	aD = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aD
D:
	S = 2371
	if f == 0 {
		X = S
		goto h
	}
	aF = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[387])))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if U == 0 {
		goto E
	}
	aH = m.T0[U].(func(*base.Module, int32, int32) int32)(m, f, T)
	a = m.M
	g = aH
F:
	if g != 0 {
		goto G
	}
	Y = f
	Z = S
	goto j
z:
	L = 0
	N = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if N < L {
		x = L
		y = c
		z = u
		goto i
	}
	O = N
	goto A
a:
	q = d
	r = j
	goto u
n:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = w
	goto a
E:
	aI = m.Env.PyObject_GetAttr(m, f, T)
	a = m.M
	g = aI
	goto F
B:
	if 1073741823 < i {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i == 1073741823 {
		j = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		w = c
		goto n
	}
	j = c
	goto a
C:
	aE = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aE
	goto D
G:
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
	if k == 1073741823 {
		j = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if k != 0 {
		j = g
		goto a
	}
	w = g
	goto n
}
func Fn8954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ae, b, af, w, x, z, ag, ah, f, l, ai, aj, ak, n, A int32
	var i, B, o, C, al, D, E, g, am, p, an, ao, ap, F, G, aq int32
	var H, I, J, K, L, d, N, q, r, h, s, ar, c, as, O, t int32
	var P, Q, j, R, S, T, U, V, W, X, Y, Z, aa, e, u, ab int32
	var ac, k int32
	var at, v, ad int64
	_, _, _ = ak, am, ap
	y = 0
	ae = m.G0
	b = ae - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	af = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == y {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 19271
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+94797, b)
	a = m.M
a:
	L = m.G1
	Fn8838(m, L+19264, 121, L+3178)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		k = e
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	k = e
	goto c
i:
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	e = aa
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	if r == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	if s == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		e = c
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		e = c
		goto b
	}
	Z = d
	aa = c
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto d
e:
	R = m.G1
	Fn8838(m, R+19264, 121, R+3178)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		e = 0
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	U = 0
	if T != 0 {
		e = U
		goto b
	}
	Z = j
	aa = U
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
q:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[391])))
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[392])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[393])))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[394])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 4865
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(t)
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if h == t {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = P + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = Q + 1
	goto d
m:
	aq = *(*int32)(unsafe.Add(a, uint32(o)+152))
	H = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if H != 0 {
		d = H
		goto l
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		j = I
		goto e
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	j = K
	goto e
t:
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
f:
	B = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[389])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[390])))
	if C < 1 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 32 {
		goto m
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[390]))) = E
	g = *(*int32)(unsafe.Add(a, uint32(D+904548+E<<2)+uint32(_consts[395])))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	am = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	d = g
	goto l
g:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	i = n
	goto f
h:
	ag = m.G1
	ah = Fn8934(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+19271)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah < 0 {
		goto t
	}
	if l2 != 0 {
		i = f
		goto f
	}
	if f != 0 {
		i = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 19271
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+94797, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
}
func Fn9157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, x, Z, k, y, q, z, r, A, aa, ab, s, B, t, C int32
	var l, ac, ad, ae, af, ag, D, u, v, E, ah, F, G, w, d, e int32
	var ai, aj, ak, al, H, f, g, am, c, I, an, ao, ap, J, aq, ar int32
	var as, K, L, N, O, h, P, Q, R, S, i, n, at, au, av, o int32
	var T, U, p, V, W, X, j int32
	var aw int64
	_, _, _ = ae, ap, av
	Y = m.G0
	b = Y - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[397])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aw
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
	y = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto i
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 67862
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 24961
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, l+94797, b+16)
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
	Fn9023(m, X+67625, 292, X+2340)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 67862
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 24961
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+94797, b+48)
	a = m.M
	goto b
p:
	i = d + 2
	goto a
q:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if c != 0 {
		goto r
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 51033
	an = m.G16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, I+55760, b)
	a = m.M
j:
	O = m.G1
	Fn9023(m, O+67625, 292, O+2340)
	a = m.M
	h = 0
s:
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
	if f == 0 {
		j = h
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		j = h
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto t
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
u:
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if ah == 0 {
		i = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto u
	}
	w = F
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai == 0 {
		i = d
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aj != 0 {
		goto w
	}
	i = d + 1
	goto a
m:
	af = m.G1
	ag = Fn9127(m, l3, y, b+80, b+72, l2, k, af+67862)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aa = m.G1
	ab = Fn9127(m, l3, y, b+80, b+72, l2, k, aa+67862)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
w:
	ak = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ak == 0 {
		goto p
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if al == 0 {
		goto q
	}
	H = d + 4
	if H != 2 {
		d = H
		e = e + 16
		goto v
	}
	goto e
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
B:
	aq = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	K = m.Env.PyObject_VectorcallMethod(m, as, b+80, int32(-2147483644), int32(0))
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if K != 0 {
		h = K
		goto s
	}
	goto j
	goto j
}
func Fn9437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ai, b, aj, t, u, D, ak, al, c, n, am, an, ao, o, E int32
	var d, ap, F, v, aq, G, ar, p, as, at, au, H, I, av, e, k int32
	var J, K, w, aw, L, ax, ay, g, N, O, P, Q, x, R, az, S int32
	var y, aA, T, aB, aC, f, z, U, V, A, aD, W, aE, aF, h, X int32
	var Y, Z, aa, aG, aH, q, ab, ac, B, r, s, ad, ae, i, j, af int32
	var ag, ah, l int32
	var aI int64
	_, _ = ao, au
	C = 0
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	aj = m.G1
	aI = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aI
	if l3 == C {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 25166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, p+94797, b)
	a = m.M
a:
	ah = m.G1
	Fn9351(m, ah+25141, 23, ah+3646)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
h:
	k = 0
	if e == k {
		r = k
		s = k
		goto c
	}
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[400])))
	w = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[401])))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if L == 0 {
		goto p
	}
	ax = m.T0[L].(func(*base.Module, int32, int32) int32)(m, w, K)
	a = m.M
	g = ax
q:
	if g != 0 {
		goto r
	}
	r = e
	s = 0
c:
	Fn9332(m, r)
	a = m.M
	Fn9332(m, s)
	a = m.M
	ad = m.G1
	Fn9351(m, ad+25141, 24, ad+3646)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae == 0 {
		l = k
		goto b
	}
	i = ae
	j = k
d:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		l = j
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto b
s:
	av = m.Env.PyObject_GetAttr(m, v, F)
	a = m.M
	e = av
	goto h
t:
	if c == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
e:
	ap = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[400])))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	G = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if G == 0 {
		goto s
	}
	ar = m.T0[G].(func(*base.Module, int32, int32) int32)(m, v, F)
	a = m.M
	e = ar
	goto h
f:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	d = o
	goto e
g:
	ak = m.G1
	al = Fn9438(m, l3, l1+l2<<2, b+64, b+76, l2, t, ak+25166)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if al < 0 {
		goto t
	}
	if l2 != 0 {
		d = c
		goto e
	}
	if c != 0 {
		d = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 25166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, n+94797, b+32)
	a = m.M
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto g
p:
	ay = m.Env.PyObject_GetAttr(m, w, K)
	a = m.M
	g = ay
	goto q
r:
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
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if e == g {
		goto w
	}
	x = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R < 1073741824 {
		ac = R
		B = x
		goto k
	}
	i = d
	j = x
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
	i = d
	j = B
	goto d
w:
	az = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[402])))
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if T == 0 {
		goto x
	}
	aB = m.T0[T].(func(*base.Module, int32, int32) int32)(m, y, S)
	a = m.M
	f = aB
y:
	z = 0
	if f == z {
		r = z
		s = z
		goto c
	}
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[402])))
	A = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[401])))
	aD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if W == 0 {
		goto z
	}
	aE = m.T0[W].(func(*base.Module, int32, int32) int32)(m, A, V)
	a = m.M
	h = aE
A:
	if h != 0 {
		goto B
	}
	r = 0
	s = f
	goto c
x:
	aC = m.Env.PyObject_GetAttr(m, y, S)
	a = m.M
	f = aC
	goto y
z:
	aF = m.Env.PyObject_GetAttr(m, A, V)
	a = m.M
	h = aF
	goto A
B:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto l
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	aG = m.G12
	aH = m.G11
	if f == h {
		goto C
	}
	q = aG
D:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= ab {
		i = d
		j = q
		goto d
	}
	ac = ab
	B = q
	goto k
C:
	q = aH
	goto D
}
func Fn9466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[404])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79931
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+94797, b)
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
	Fn9351(m, ab+79703, 169, ab+3646)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 79931
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+94797, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[405])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto w
	}
	x = G
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = x
	g = b + 72 + x<<2
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn9438(m, l3, z, b+56, b+72, l2, l, aj+79931)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ae = m.G1
	af = Fn9438(m, l3, z, b+56, b+72, l2, l, ae+79931)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn9332(m, c)
	a = m.M
	S = m.G1
	Fn9351(m, S+79703, 170, S+3646)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn9359(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn9360(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn9800(m *base.Module) int32 {
	a := m.M
	var J, b, s, c, d, K, L, N, O, P, Q, R, t, h, S, T int32
	var U, V, W, X, u, e, Y, Z, aa, ab, ac, ad, ae, v, f, af int32
	var ag, ah, ai, aj, ak, al, w, l, am, an, ao, ap, aq, x, n, ar int32
	var as, at, au, av, y, g, aw, ax, ay, az, aA, aB, aC, z, i, aD int32
	var aE, aF, aG, aH, aI, A, j, aJ, aK, aL, aM, aN, aO, B, o, aP int32
	var aQ, aR, aS, aT, C, k, aU, aV, aW, aX, aY, aZ, D, E, F, q int32
	var G, r, H, I, p int32
	J = m.G0
	b = J - 64
	m.G0 = b
	s = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		p = s
		goto b
	}
	d = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[410])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[411])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[412])))
	t = Fn9814(m, b+48, b+52, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[413]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[410])))
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[415])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[416])))
	u = Fn9814(m, b+44, b+52, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[417]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[410])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[420])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[421])))
	v = Fn9814(m, b+40, b+52, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[422]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[410])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[425])))
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[426])))
	w = Fn9814(m, b+36, b+52, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[427]))) = w
	if w == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[410])))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[429])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[430])))
	x = Fn9814(m, b+32, b+52, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[431]))) = x
	if x == 0 {
		goto a
	}
	n = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[410])))
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[433])))
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[434])))
	y = Fn9814(m, b+28, b+52, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[435]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[410])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[438])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[439])))
	z = Fn9814(m, b+24, b+52, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[440]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[410])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[443])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[444])))
	A = Fn9814(m, b+20, b+52, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[445]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[410])))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[448])))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[449])))
	B = Fn9814(m, b+16, b+52, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[450]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[410])))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[452])))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[453])))
	C = Fn9814(m, b+12, b+52, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[454]))) = C
	if C == 0 {
		goto a
	}
	k = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[410])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[457])))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[458])))
	D = Fn9814(m, b+8, b+52, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[459]))) = D
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		p = 0
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	q = 0
	if F == q {
		I = q
		goto c
	}
	p = q
b:
	m.G0 = b + 64
	return p
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = I
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		p = s
		goto b
	}
	r = -1
	H = G + r
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		p = r
		goto b
	}
	I = r
	goto c
}
func Fn9857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ac, b, A, f, B, p, C, q, D, r, E, ad, F, ae, s int32
	var G, t, H, u, I, g, af, ag, ah, ai, J, aj, K, L, v, w int32
	var ak, x, y, c, d, al, am, an, ao, N, ap, aq, O, h, P, Q int32
	var i, R, S, j, T, U, e, k, ar, as, at, l, V, W, n, X int32
	var Y, o, Z, aa, ab int32
	var au, av int64
	_, _ = ah, at
	z = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	A = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == z {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 79599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, g+94797, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	ab = m.G1
	Fn9813(m, ab+79438, 11, ab+1071)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 79599
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24961
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+94797, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + w
	goto a
b:
	ap = m.G24
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn9859(m, aq)
	a = m.M
	O = m.G1
	Fn9813(m, O+79438, 12, O+1071)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if i == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
m:
	K = 3
	L = l2 & K
	if L == K {
		y = l2
		goto t
	}
	v = b + 80 + l2<<2
	w = 0
u:
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if ak == 0 {
		goto s
	}
	x = w + 1
	if L^x != 3 {
		v = v + 4
		w = x
		goto u
	}
	y = l2 + x
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + y<<2
	d = y
v:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al == 0 {
		e = d
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if am != 0 {
		goto w
	}
	e = d + 1
	goto a
n:
	ai = m.G1
	J = 0
	aj = Fn9858(m, l3, B, b+64, b+80, l2, f, ai+79599, J)
	a = m.M
	if aj < J {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	ad = m.G1
	F = 0
	ae = Fn9858(m, l3, B, b+64, b+80, l2, f, ad+79599, F)
	a = m.M
	if ae < F {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	goto k
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	goto l
w:
	an = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ao == 0 {
		goto r
	}
	N = d + 4
	if N != 3 {
		c = c + 16
		d = N
		goto v
	}
	goto b
	goto b
}
func Fn10632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11809
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+94797, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn10582(m, aa+11723, 20, aa+2732)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 11809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+94797, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn10633(m, l3, C, b+64, b+80, l2, g, ah+11809)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn10633(m, l3, C, b+64, b+80, l2, g, ac+11809)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn10789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ah, b, ai, u, v, B, w, aj, ak, h, n, al, am, an, o int32
	var C, c, ao, D, ap, E, aq, p, ar, as, at, F, G, au, d, x int32
	var q, H, av, y, aw, j, I, J, ax, ay, az, K, i, L, N, O int32
	var P, Q, aA, R, aB, S, aC, aD, e, T, aE, U, aF, V, aG, aH int32
	var k, W, X, aI, z, Y, aJ, aK, Z, aa, ab, r, s, t, ac, ad int32
	var f, g, ae, af, ag, l int32
	var aL int64
	_, _ = an, at
	A = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ai = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aL
	if l3 == A {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 20887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 95378
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+94797, b)
	a = m.M
a:
	ag = m.G1
	Fn10677(m, ag+20862, 142, ag+4210)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
h:
	x = 0
	q = 144
	if d == x {
		Z = q
		goto i
	}
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[466])))
	y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[467])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if j == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		i = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	i = j
j:
	L = m.Env.PyObject_IsInstance(m, d, i)
	a = m.M
	if L == -1 {
		r = d
		s = i
		t = q
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if L == 0 {
		goto r
	}
	aA = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[465])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if S == 0 {
		goto s
	}
	aC = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	e = aC
t:
	T = 145
	if e == 0 {
		Z = T
		goto i
	}
	aE = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[468])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aF)+72))
	if V == 0 {
		goto u
	}
	aG = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	k = aG
v:
	if k == 0 {
		aa = e
		ab = T
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W <= 1073741823 {
		goto w
	}
	f = c
	g = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		l = g
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		l = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = g
	goto c
x:
	au = m.Env.PyObject_GetAttr(m, c, D)
	a = m.M
	d = au
	goto h
y:
	if h == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
e:
	ao = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[465])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if E == 0 {
		goto x
	}
	aq = m.T0[E].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	d = aq
	goto h
f:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto e
g:
	w = 0
	aj = m.G1
	ak = Fn10779(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, aj+20887, w)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak < w {
		goto y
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 20887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 95378
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+94797, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
d:
	Fn10648(m, r)
	a = m.M
	Fn10648(m, s)
	a = m.M
	ac = m.G1
	Fn10677(m, ac+20862, t, ac+4210)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad == 0 {
		l = x
		goto c
	}
	f = ad
	g = x
	goto b
m:
	r = 0
	s = aa
	t = ab
	goto d
i:
	aa = 0
	ab = Z
	goto m
q:
	J = m.Env.PyErr_Occurred(m)
	a = m.M
	if J == 0 {
		goto n
	}
	ax = m.G15
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, J, ay)
	a = m.M
	if az != 0 {
		goto B
	}
	r = d
	s = 0
	t = q
	goto d
n:
	K = Fn10680(m, y)
	a = m.M
	if K != 0 {
		i = K
		goto j
	}
	r = d
	s = 0
	t = q
	goto d
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
r:
	aI = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[469])))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		f = c
		g = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[469])))
	f = c
	g = aK
	goto b
s:
	aD = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	e = aD
	goto t
u:
	aH = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	k = aH
	goto v
w:
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		f = c
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = c
	g = k
	goto b
}
func Fn11126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 52723
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+94797, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn11033(m, aa+52693, 96, aa+2830)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 52723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+94797, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn11118(m, l3, C, b+64, b+80, l2, g, ah+52723)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn11118(m, l3, C, b+64, b+80, l2, g, ac+52723)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn11149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, y, ab, l, z, r, A, s, B, ac, ad, t, C, u, D int32
	var n, ae, af, ag, ah, ai, E, v, w, F, aj, G, H, x, d, e int32
	var ak, al, am, an, I, ao, J, h, f, ap, K, aq, ar, c, L, N int32
	var O, as, at, i, P, Q, g, R, S, T, U, j, o, au, av, aw int32
	var p, V, W, q, X, Y, Z, k int32
	var ax int64
	_, _ = ag, aw
	aa = m.G0
	b = aa - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ax = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[473])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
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
	z = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 76461
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+94797, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	Z = m.G1
	Fn11033(m, Z+76322, 268, Z+2830)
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
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 76461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, o+94797, b+32)
	a = m.M
	goto b
q:
	j = d + 2
	goto a
r:
	j = d + 3
	goto a
e:
	ao = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[474])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if K == 0 {
		goto s
	}
	aq = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = aq
t:
	if c == 0 {
		goto i
	}
	L = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if L < 0 {
		goto i
	}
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
	as = m.G11
	at = m.G12
	if L == 1 {
		goto u
	}
	i = as
v:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		g = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 1
	g = i
k:
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if h == 0 {
		k = g
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		k = g
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		k = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	goto d
m:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto x
	}
	x = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak == 0 {
		j = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if al != 0 {
		goto z
	}
	j = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn11118(m, l3, z, b+56, b+72, l2, l, ah+76461)
	a = m.M
	if ai < 0 {
		goto b
	}
	goto m
g:
	if l2 != 2 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ac = m.G1
	ad = Fn11118(m, l3, z, b+56, b+72, l2, l, ac+76461)
	a = m.M
	if ad < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto m
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto h
z:
	am = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if an == 0 {
		goto r
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
s:
	ar = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = ar
	goto t
i:
	Fn11010(m, c)
	a = m.M
	Q = m.G1
	Fn11033(m, Q+76322, 269, Q+2830)
	a = m.M
	g = 0
	goto k
u:
	i = at
	goto v
}
func Fn11150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, l, z, r, A, s, B, ae, af, t, C, u, D int32
	var n, ag, ah, ai, aj, ak, E, v, w, F, al, G, H, x, f, g int32
	var am, an, ao, ap, I, aq, J, d, h, ar, K, as, at, c, L, N int32
	var O, P, au, av, aw, ax, i, Q, R, S, e, T, U, V, W, j int32
	var o, ay, az, aA, p, X, Y, q, Z, aa, ab, k int32
	var aB int64
	_, _ = ai, aA
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[476])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	if l3 == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto h
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto i
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 79931
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, n+94797, b)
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
	Fn11033(m, ab+79793, 271, ab+2830)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 79931
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 24961
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+94797, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[474])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto t
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = as
u:
	if c == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+52))
	O = *(*int32)(unsafe.Add(a, uint32(L)+56))
	if O == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P == 0 {
		goto k
	}
	au = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
l:
	if i == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = i
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if d == 0 {
		k = e
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		k = e
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
n:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		j = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto w
	}
	x = G
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = x
	g = b + 72 + x<<2
x:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if am == 0 {
		j = f
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if an != 0 {
		goto y
	}
	j = f + 1
	goto a
o:
	aj = m.G1
	ak = Fn11118(m, l3, z, b+56, b+72, l2, l, aj+79931)
	a = m.M
	if ak < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	ae = m.G1
	af = Fn11118(m, l3, z, b+56, b+72, l2, l, ae+79931)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	ao = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ao == 0 {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ap == 0 {
		goto s
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
t:
	at = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = at
	goto u
j:
	Fn11010(m, c)
	a = m.M
	S = m.G1
	Fn11033(m, S+79793, 272, S+2830)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn11041(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn11042(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ab, b, B, g, C, q, D, r, E, s, F, ac, ad, t, G int32
	var u, H, v, I, h, ae, af, ag, ah, ai, J, K, w, x, aj, y int32
	var z, c, d, ak, al, am, an, L, ao, N, ap, i, O, P, j, Q int32
	var R, aq, k, S, ar, T, as, at, e, l, au, av, aw, n, U, V int32
	var o, W, X, p, Y, Z, aa, f int32
	var ax, ay int64
	_, _ = ag, aw
	A = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	B = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[471])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ay
	if l3 == A {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	C = l1 + l2<<2
	switch l2 {
	case 0:
		goto n
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 52723
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 24961
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+94797, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn11033(m, aa+52637, 544, aa+2830)
	a = m.M
	f = 0
e:
	m.G0 = b + 96
	return f
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 52723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+94797, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + x
	goto a
b:
	ao = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < N {
		goto t
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = N + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	aq = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = aq
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = m.G5
	if 1073741823 < S {
		f = ar
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	as = m.G5
	if T != 0 {
		f = as
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	at = m.G5
	f = at
	goto e
m:
	J = 3
	K = l2 & J
	if K == J {
		z = l2
		goto u
	}
	w = b + 80 + l2<<2
	x = 0
v:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if aj == 0 {
		goto s
	}
	y = x + 1
	if K^y != 3 {
		w = w + 4
		x = y
		goto v
	}
	z = l2 + y
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + z<<2
	d = z
w:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		e = d
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if al != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	ah = m.G1
	ai = Fn11118(m, l3, C, b+64, b+80, l2, g, ah+52723)
	a = m.M
	if ai < 0 {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	ac = m.G1
	ad = Fn11118(m, l3, C, b+64, b+80, l2, g, ac+52723)
	a = m.M
	if ad < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	am = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if am == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if an == 0 {
		goto r
	}
	L = d + 4
	if L != 3 {
		c = c + 16
		d = L
		goto w
	}
	goto b
	goto b
}
func Fn12000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, j, B, p, C, q, D, r, ae, af, s, E, t int32
	var F, k, ag, ah, ai, u, aj, ak, G, v, w, H, al, I, J, x int32
	var e, f, am, an, ao, ap, K, g, c, L, d, N, aq, O, P, Q int32
	var R, y, z, S, T, U, V, W, h, l, ar, as, at, n, X, Y int32
	var o, Z, aa, ab, i int32
	var au int64
	_, _ = ai, at
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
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
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto i
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 65526
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+94797, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ab = m.G1
	Fn11778(m, ab+65517, 347, ab+2537)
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
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 65526
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+94797, b+32)
	a = m.M
	goto b
p:
	h = e + 2
	goto a
q:
	h = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
r:
	d = Fn11929(m, c, g, 1)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+65517, 349, N+2537)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	y = aq
	z = c
t:
	if 1073741823 < y {
		goto g
	}
	S = y + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if g == 0 {
		i = d
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		i = d
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
k:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto v
	}
	x = I
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 72 + x<<2
w:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am == 0 {
		h = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if an != 0 {
		goto x
	}
	h = e + 1
	goto a
m:
	u = 0
	aj = m.G1
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+65526, u)
	a = m.M
	if ak < u {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ae = m.G1
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+65526, r)
	a = m.M
	if af < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
x:
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ao == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ap == 0 {
		goto q
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto w
	}
	goto e
s:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	y = R
	z = d
	goto t
}
func Fn12009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, A, ad, j, B, p, C, q, D, r, ae, af, s, E, t int32
	var F, k, ag, ah, ai, u, aj, ak, G, v, w, H, al, I, J, x int32
	var e, f, am, an, ao, ap, K, g, c, L, aq, d, N, ar, O, P int32
	var Q, R, y, z, S, T, U, V, W, h, l, as, at, au, n, X int32
	var Y, o, Z, aa, ab, i int32
	var av int64
	_, _ = ai, au
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
	B = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto i
	case 2:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5786
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 24961
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+94797, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ab = m.G1
	Fn11778(m, ab+5777, 395, ab+2537)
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
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5786
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+94797, b+32)
	a = m.M
	goto b
p:
	h = e + 2
	goto a
q:
	h = e + 3
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
r:
	aq = m.G5
	d = m.Env.PyNumber_InPlacePower(m, c, g, aq)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+5777, 397, N+2537)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	y = ar
	z = c
t:
	if 1073741823 < y {
		goto g
	}
	S = y + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	if S != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if g == 0 {
		i = d
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		i = d
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = d
	goto d
k:
	G = (2 - l2) & 3
	if G == 0 {
		x = l2
		goto u
	}
	v = l2
	w = b + 72 + l2<<2
	H = G
v:
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if al == 0 {
		h = v
		goto a
	}
	I = v + 1
	J = H + -1
	if J != 0 {
		v = I
		w = w + 4
		H = J
		goto v
	}
	x = I
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = x
	f = b + 72 + x<<2
w:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am == 0 {
		h = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if an != 0 {
		goto x
	}
	h = e + 1
	goto a
m:
	u = 0
	aj = m.G1
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+5786, u)
	a = m.M
	if ak < u {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	ae = m.G1
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+5786, r)
	a = m.M
	if af < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto i
x:
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ao == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ap == 0 {
		goto q
	}
	K = e + 4
	if K != 2 {
		e = K
		f = f + 16
		goto w
	}
	goto e
s:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	y = R
	z = d
	goto t
}
