//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p104"
	"unsafe"
)

func Fn331(m *base.Module) int32 {
	a := m.M
	var G, b, q, c, l, H, I, J, K, L, r, j, N, O, P, Q int32
	var R, S, s, k, T, U, V, W, X, Y, t, f, Z, aa, ab, ac int32
	var ad, ae, af, ag, u, g, ah, ai, aj, ak, al, am, an, v, h, ao int32
	var ap, aq, ar, as, at, au, w, i, av, aw, ax, ay, az, aA, aB, x int32
	var e, aC, aD, aE, aF, aG, aH, aI, aJ, aK, y, d, aL, aM, aN, aO int32
	var aP, aQ, aR, z, aS, aT, aU, aV, A, B, C, o, D, p, E, F int32
	var n int32
	G = m.G0
	b = G - 96
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	l = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	K = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	r = Fn347(m, b+44, b+48, J, K, L, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	s = Fn347(m, b+40, b+48, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11]))) = s
	if s == 0 {
		goto a
	}
	k = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	t = Fn347(m, b+36, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[16]))) = t
	if t == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	u = Fn347(m, b+32, b+48, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	v = Fn347(m, b+28, b+48, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	w = Fn347(m, b+24, b+48, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	x = Fn347(m, b+20, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = x
	if x == 0 {
		goto a
	}
	e = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	y = Fn347(m, b+16, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aR
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV
	A = Fn347(m, b+12, b+48, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48]))) = A
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		n = 0
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	o = 0
	if C == o {
		F = o
		goto c
	}
	n = o
b:
	m.G0 = b + 96
	return n
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = F
	goto b
a:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		n = q
		goto b
	}
	p = -1
	E = D + p
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		n = p
		goto b
	}
	F = p
	goto c
}
func Fn1457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, f, T, h, U, V, W, X, Y, Z, o, p, aa, q, r, ab int32
	var ac, ad, s, t, ae, u, v, af, ag, w, x, y, ah, ai, aj, ak int32
	var z, al, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, aA, k, aB, aC, aD, aE, aF, l, A, B, aG, aH, aI, aJ int32
	var aK, aL, n, C, D, b, aM, E, aN, aO, aP, aQ, aR, aS, F, G int32
	var aT, H, I, g, J, K, aU, L, aV, N, O, aW, aX, j, P, Q int32
	var R, e, c int32
	_, _ = az, aF
	S = m.G0
	f = S - 32
	m.G0 = f
	T = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[49])))
	if h != U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == 0 {
		goto k
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+5149)
	a = m.M
	c = -1
a:
	m.G0 = f + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	c = 1
	goto a
j:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn1395(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if u == 0 {
		e = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = l1
	goto b
k:
	Z = m.G5
	o = Fn1333(m, l1, Z, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if q == 0 {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = l1
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto e
	}
	ah = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = ah
c:
	if d != 0 {
		goto p
	}
	Fn1461(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn1350(m, af, l2)
	a = m.M
	if ag != 0 {
		goto q
	}
	w = 0
r:
	c = w
	goto a
q:
	w = -1
	goto r
d:
	aM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[49])))
	if E != aN {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto t
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+5149)
	a = m.M
	g = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		R = g
		goto g
	}
	c = g
	goto a
e:
	ai = m.G44
	if h != ai {
		goto h
	}
	aj = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+25)))
	if ak&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= z {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[51])))
	i = m.Env.PyObject_VectorcallMethod(m, am, f+28, int32(-2147483647), int32(0))
	a = m.M
	if i != 0 {
		d = i
		goto c
	}
	an = m.G4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_ExceptionMatches(m, ao)
	a = m.M
	if ap == 0 {
		d = i
		goto c
	}
	aq = m.G1
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[51])))
	at = m.Env.PyObject_HasAttr(m, l1, as)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ar)
	a = m.M
	if at != 0 {
		d = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = m.G1
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+43064, f+16)
	a = m.M
	c = -1
	goto a
p:
	aA = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = m.G1
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, aC+95107, f)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
u:
	aG = m.G45
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[49])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+56438)
	a = m.M
	n = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		c = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = R
	goto a
s:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+112))
	L = m.T0[aU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if N == 0 {
		e = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = b
	goto b
t:
	aS = m.G5
	F = Fn1333(m, b, aS, l2)
	a = m.M
	if F != 1 {
		g = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
w:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = Fn1350(m, aW, l2)
	a = m.M
	if aX != 0 {
		goto y
	}
	j = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = j
		goto a
	}
	R = j
	goto g
y:
	j = -1
	goto z
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, f, T, h, U, V, W, X, Y, Z, o, p, aa, q, r, ab int32
	var ac, ad, s, t, ae, u, v, af, ag, w, x, y, ah, ai, aj, ak int32
	var z, al, am, i, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, d, aA, k, aB, aC, aD, aE, aF, l, A, B, aG, aH, aI, aJ int32
	var aK, aL, n, C, D, b, aM, E, aN, aO, aP, aQ, aR, aS, F, G int32
	var aT, H, I, g, J, K, aU, L, aV, N, O, aW, aX, j, P, Q int32
	var R, e, c int32
	_, _ = az, aF
	S = m.G0
	f = S - 32
	m.G0 = f
	T = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	if h != U {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if V == 0 {
		goto k
	}
	W = m.G1
	X = m.G6
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	m.Env.PyErr_SetString(m, Y, W+5149)
	a = m.M
	c = -1
a:
	m.G0 = f + 32
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	c = 1
	goto a
j:
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53])))
	if h != ac {
		goto l
	}
	ad = m.G5
	s = Fn1886(m, l1, ad, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if s == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if u == 0 {
		e = l1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = v
	e = l1
	goto b
k:
	Z = m.G5
	o = Fn1822(m, l1, Z, l2)
	a = m.M
	if o != 1 {
		c = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if q == 0 {
		e = l1
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r == 0 {
		e = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	e = l1
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto e
	}
	ah = m.T0[y].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	d = ah
c:
	if d != 0 {
		goto p
	}
	Fn2141(m, l1)
	a = m.M
	c = -1
	goto a
m:
	af = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = Fn1839(m, af, l2)
	a = m.M
	if ag != 0 {
		goto q
	}
	w = 0
r:
	c = w
	goto a
q:
	w = -1
	goto r
d:
	aM = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[52])))
	if E != aN {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aO == 0 {
		goto t
	}
	aP = m.G1
	aQ = m.G6
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.Env.PyErr_SetString(m, aR, aP+5149)
	a = m.M
	g = -1
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		c = g
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K == 0 {
		R = g
		goto g
	}
	c = g
	goto a
e:
	ai = m.G44
	if h != ai {
		goto h
	}
	aj = m.Env.PyGen_GetCode(m, l1)
	a = m.M
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+25)))
	if ak&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741824 <= z {
		b = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
	b = l1
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[54])))
	i = m.Env.PyObject_VectorcallMethod(m, am, f+28, int32(-2147483647), int32(0))
	a = m.M
	if i != 0 {
		d = i
		goto c
	}
	an = m.G4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_ExceptionMatches(m, ao)
	a = m.M
	if ap == 0 {
		d = i
		goto c
	}
	aq = m.G1
	ar = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[54])))
	at = m.Env.PyObject_HasAttr(m, l1, as)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, ar)
	a = m.M
	if at != 0 {
		d = i
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aw = m.G1
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, aw+43064, f+16)
	a = m.M
	c = -1
	goto a
p:
	aA = m.Env.PyIter_Check(m, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aA != 0 {
		goto u
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = m.G1
	aD = m.G10
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, aC+95107, f)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		c = l
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
u:
	aG = m.G45
	aH = m.G1
	if k == aG {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[52])))
	if k != aI {
		b = d
		goto d
	}
v:
	aJ = m.G1
	aK = m.G10
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+56438)
	a = m.M
	n = -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		c = n
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = n
	goto a
g:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = R
	goto a
s:
	aU = *(*int32)(unsafe.Add(a, uint32(E)+112))
	L = m.T0[aU].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	if L == 0 {
		goto w
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	if N == 0 {
		e = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if O == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	e = b
	goto b
t:
	aS = m.G5
	F = Fn1822(m, b, aS, l2)
	a = m.M
	if F != 1 {
		g = F
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 1
x:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aT)+40))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	g = 1
	goto f
w:
	aW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aX = Fn1839(m, aW, l2)
	a = m.M
	if aX != 0 {
		goto y
	}
	j = 0
z:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		c = j
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		c = j
		goto a
	}
	R = j
	goto g
y:
	j = -1
	goto z
}
func Fn2171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ad, b, ae, q, r, x, af, ag, d, l, ah, ai, aj, n, y int32
	var s, z, ak, t, al, i, A, o, am, an, ao, B, C, D, ap, aq int32
	var ar, E, c, as, at, u, v, F, G, H, I, f, j, J, K, L int32
	var g, N, O, P, Q, au, R, S, T, U, V, W, X, h, Y, Z int32
	var e, p, aa, ab, ac, k int32
	var av int64
	_, _ = aj, ao
	w = 0
	ad = m.G0
	b = ad - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	ae = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	if l3 == w {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 46099
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+94797, b)
	a = m.M
a:
	ac = m.G1
	Fn1806(m, ac+46072, 1180, ac+2056)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		k = e
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		k = e
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		k = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = e
	goto b
d:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		e = h
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = h
	goto c
k:
	X = m.G1
	Fn1806(m, X+46072, 1182, X+2056)
	a = m.M
	h = 0
	goto d
p:
	V = 0
	W = Fn2111(m, g, V, V)
	a = m.M
	if W != 0 {
		h = W
		goto d
	}
	goto k
e:
	U = m.G1
	Fn1806(m, U+46072, 1181, U+2056)
	a = m.M
	e = 0
	goto c
f:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = m.G21
	if as == at {
		goto q
	}
	f = 0
	j = c
	J = b + 60
	K = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	L = 0
	g = Fn1802(m, j, J, K, L)
	a = m.M
	if f == L {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if g == 0 {
		goto e
	}
	au = m.Env.PyObject_Size(m, g)
	a = m.M
	switch au + 1 {
	case 0:
		goto k
	default:
	case 2:
		goto p
	}
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		h = R
		goto d
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	h = T
	goto d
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
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	E = Fn1813(m, t)
	a = m.M
	if E == 0 {
		goto e
	}
	c = E
	goto f
u:
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
h:
	z = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[57])))
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ak, t, al)
	a = m.M
	if i == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		c = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
	c = i
	goto f
i:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	s = n
	goto h
j:
	af = m.G1
	ag = Fn2072(m, l3, l1+l2<<2, b+56, b+52, l2, q, af+46099)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag < 0 {
		goto u
	}
	if l2 != 0 {
		s = d
		goto h
	}
	if d != 0 {
		s = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46099
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+94797, b+32)
	a = m.M
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto j
q:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
x:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto m
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	f = v
	j = u
	J = b + 56
	K = 2
	goto r
}
func Fn2196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, e, aq, k, i, w, ar, as, at, x, au, av, y, z, l, aw int32
	var A, b, o, B, f, ax, ay, C, az, p, D, q, E, r, F, s int32
	var G, H, aA, aB, aC, I, J, K, L, N, O, P, n, Q, R, aD int32
	var S, t, aE, T, aF, aG, c, u, U, V, aH, aI, d, W, v, X int32
	var Y, Z, aJ, aK, aL, aM, aa, ab, ac, ad, aN, ae, aO, af, aP, ag int32
	var aQ, aR, ah, j, g, ai, aj, ak, al, aS, am, an, h, ao int32
	_ = at
	ap = m.G0
	e = ap - 16
	m.G0 = e
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aq != 0 {
		ao = 0
		goto n
	}
	if l2 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i != 0 {
		goto o
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 85806
	ar = m.G37
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, w+9457, e)
	a = m.M
a:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aS != 0 {
		goto p
	}
	h = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	ao = h
n:
	m.G0 = e + 16
	return ao
o:
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = m.G30
	if x == au {
		goto q
	}
	av = m.G31
	if x != av {
		goto r
	}
q:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		z = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	z = 0
s:
	b = i
	o = z
	B = 0
t:
	f = B
u:
	if o != 0 {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = m.G30
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ax != ay {
		goto w
	}
	if C <= f {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = *(*int32)(unsafe.Add(a, uint32(az+f<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if D < 1073741824 {
		r = p
		F = D
		goto g
	}
	s = p
h:
	O = s
	P = f + 1
x:
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	if n == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	aD = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[58])))
	t = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+72))
	if T == 0 {
		goto y
	}
	aF = m.T0[T].(func(*base.Module, int32, int32) int32)(m, t, S)
	a = m.M
	c = aF
z:
	u = 0
	if c == u {
		j = b
		g = u
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
A:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aI, e+8, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	v = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		Y = v
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto f
	}
	Y = X
B:
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if d == 0 {
		j = b
		g = u
		goto d
	}
	aJ = m.G12
	if d == aJ {
		goto i
	}
	aK = m.G11
	if d == aK {
		goto i
	}
	aL = m.G5
	if d != aL {
		goto C
	}
i:
	aM = m.G12
	ab = base.B2i32(d == aM)
D:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if ab == 0 {
		f = P
		goto u
	}
	aN = m.G12
	ae = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ae {
		goto E
	}
	aO = m.G12
	*(*int32)(unsafe.Add(a, uint32(aO))) = ae + 1
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = m.G12
	if 1073741823 < af {
		h = aP
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	aQ = m.G12
	if ag != 0 {
		h = aQ
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aR = m.G12
	h = aR
	goto b
d:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if g == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
l:
	j = ah
	g = 0
	goto d
r:
	l = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if l == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aw)+112))
	if A == 0 {
		ah = l
		goto l
	}
	b = l
	o = A
	B = -1
	goto t
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	K = m.G11
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		h = K
		goto b
	}
	N = m.G11
	*(*int32)(unsafe.Add(a, uint32(N))) = L + 1
	h = N
	goto b
v:
	G = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if G != 0 {
		O = G
		P = f
		goto x
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto c
	}
	aA = m.G25
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = Fn1841(m, H, aB)
	a = m.M
	if aC == 0 {
		ah = b
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	s = r
	goto h
w:
	if C <= f {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		s = q
		goto h
	}
	r = q
	F = E
	goto g
y:
	aG = m.Env.PyObject_GetAttr(m, t, S)
	a = m.M
	c = aG
	goto z
C:
	aa = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aa {
		ab = aa
		goto D
	}
	j = b
	g = d
	goto d
p:
	am = 0
	Fn2095(m, am)
	a = m.M
	an = m.G1
	Fn1806(m, an+31976, 1536, an+2056)
	a = m.M
	h = am
	goto b
}
func Fn3313(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, h, G, H, I, J, K, L, N, r, i, O, P int32
	var Q, R, S, T, U, s, j, V, W, X, Y, Z, aa, ab, t, d int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, u, l, am, an, ao, ap int32
	var aq, v, k, ar, as, at, au, av, aw, w, e, ax, ay, az, aA, aB int32
	var aC, aD, aE, aF, x, f, aG, aH, aI, aJ, aK, aL, aM, aN, aO, y int32
	var g, aP, aQ, aR, aS, aT, aU, aV, aW, aX, z, A, B, o, C, p int32
	var D, E, n int32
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
	h = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[64])))
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	r = Fn3328(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	s = Fn3328(m, b+40, b+48, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69]))) = s
	if s == 0 {
		goto a
	}
	j = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	t = Fn3328(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))) = t
	if t == 0 {
		goto a
	}
	d = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	u = Fn3328(m, b+32, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = u
	if u == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	v = Fn3328(m, b+28, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	w = Fn3328(m, b+24, b+48, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	x = Fn3328(m, b+20, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))) = x
	if x == 0 {
		goto a
	}
	f = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	y = Fn3328(m, b+16, b+48, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	z = Fn3328(m, b+12, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96]))) = z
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
func Fn4099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, ar, b, as, r, s, G, at, au, f, t, H, u, I, g, av int32
	var J, K, aw, ax, ay, L, N, v, O, w, n, i, P, Q, az, x int32
	var aA, j, R, S, aB, aC, aD, T, c, aE, aF, y, z, U, V, W int32
	var X, h, k, Y, Z, aa, e, ab, ac, ad, ae, aG, aH, af, aI, ag int32
	var aJ, aK, A, ah, ai, B, aj, ak, al, am, C, o, aL, D, p, E int32
	var an, d, q, ao, ap, aq, l int32
	var aM int64
	_ = ay
	F = 0
	ar = m.G0
	b = ar - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	as = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aM
	if l3 == F {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r <= -1 {
		goto a
	}
	if r == 0 {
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67258
	av = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	if -1 < l2 {
		goto p
	}
	J = g + 7675
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if -1 < l2 {
		goto r
	}
	K = g + 24961
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, g+94797, b)
	a = m.M
a:
	aq = m.G1
	Fn4018(m, aq+67235, 146, aq+2956)
	a = m.M
	l = 0
b:
	m.G0 = b + 32
	return l
j:
	Q = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[98])))
	x = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, az, x, aA)
	a = m.M
	if j == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		c = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = R + 1
	c = j
k:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = m.G21
	if aE == aF {
		goto u
	}
	h = 0
	k = c
	Y = b + 28
	Z = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	aa = 0
	e = Fn4012(m, k, Y, Z, aa)
	a = m.M
	if h == aa {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
e:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto l
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if e == 0 {
		goto f
	}
	aG = m.G5
	if e == aG {
		goto w
	}
	aH = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[100])))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if ag == 0 {
		goto x
	}
	aJ = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	A = aJ
y:
	if A != 0 {
		C = A
		o = e
		goto z
	}
	ak = 155
	al = e
A:
	am = m.G1
	Fn4018(m, am+67235, ak, am+2956)
	a = m.M
	C = 0
	o = al
z:
	if o == 0 {
		d = C
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	D = aL
	p = C
	E = o
B:
	if 1073741823 < D {
		d = p
		goto c
	}
	an = D + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	if an != 0 {
		d = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = p
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q == 0 {
		l = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		l = d
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		l = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = d
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	P = i
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
	i = n
	goto d
C:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741824 <= O {
		i = v
		goto d
	}
	w = O
	n = v
	goto g
D:
	if f == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
h:
	switch l2 {
	case 0:
		goto E
	case 1:
		goto C
	default:
		goto o
	}
i:
	at = m.G1
	au = Fn4094(m, l3, l1+l2<<2, b+24, b+20, l2, r, at+67258)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if au < 0 {
		goto D
	}
	if f != 0 {
		P = f
		goto j
	}
	t = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		w = H
		n = t
		goto g
	}
	i = t
	goto d
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	goto i
E:
	u = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I < 1073741824 {
		w = I
		n = u
		goto g
	}
	i = u
	goto d
p:
	J = g + 7248
	goto q
r:
	K = g + 95378
	goto s
f:
	ak = 154
	al = 0
	goto A
t:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto G
	}
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_GivenExceptionMatches(m, S, aC)
	a = m.M
	if aD == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	T = Fn4020(m, x)
	a = m.M
	if T == 0 {
		goto f
	}
	c = T
	goto k
u:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
H:
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = V + 1
I:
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
	h = z
	k = y
	Y = b + 24
	Z = 2
	goto v
w:
	ah = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ai {
		d = ah
		goto c
	}
	B = m.G5
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aj
	D = aj
	p = B
	E = B
	goto B
x:
	aK = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	A = aK
	goto y
}
func Fn4116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G33
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G33
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G34
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G34
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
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
	R = m.G34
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
	W = m.G33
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
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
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
	Y = m.G38
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G38
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G38
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G38
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+95158, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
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
	ax = m.G38
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G38
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G38
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G38
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+95158, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G33
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G34
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn5038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ac, b, z, r, s, A, t, B, u, C, ad, ae, D, af, E int32
	var ag, F, f, ah, v, ai, g, G, w, x, H, y, I, aj, J, ak int32
	var K, c, al, L, N, am, an, ao, d, ap, aq, h, i, O, P, j int32
	var Q, R, k, S, T, U, l, ar, as, at, n, V, W, o, X, Y int32
	var p, Z, aa, ab, e int32
	var au, av int64
	_, _, _ = al, ao, at
	q = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 19430
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 24961
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 7248
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+94797, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn4859(m, ab+19411, 616, ab+1878)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 19430
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+94797, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn4854(m, ap, aq, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		e = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	ad = m.G1
	ae = Fn4959(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+19430)
	a = m.M
	if ae < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		f = D
		goto v
	}
	af = m.G12
	E = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < E {
		goto w
	}
	ag = m.G12
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 1
w:
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	f = F
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		U = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ai == 0 {
		U = v
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	aj = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < J {
		goto C
	}
	ak = m.G12
	*(*int32)(unsafe.Add(a, uint32(ak))) = J + 1
C:
	K = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	d = K
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	w = g
	goto n
q:
	L = c + 7675
	goto r
s:
	N = 2
	goto t
}
func Fn5062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, L, b, N, o, p, s, O, P, d, h, Q, R, S, i, t int32
	var c, T, u, U, v, V, j, W, X, Y, w, x, Z, e, k, aa int32
	var y, ab, z, ac, ad, f, A, B, q, C, D, E, F, G, H, l int32
	var n, I, J, K, g int32
	var ae int64
	_, _ = S, Y
	r = 0
	L = m.G0
	b = L - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	N = m.G1
	ae = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	if l3 == r {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 78086
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	W = m.G10
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, j+94797, b)
	a = m.M
a:
	K = m.G1
	Fn4859(m, K+78044, 961, K+1878)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	k = 0
	if e == k {
		q = k
		goto g
	}
	aa = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[105])))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	if z == 0 {
		goto m
	}
	ac = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	f = ac
n:
	A = 0
	if f == A {
		q = A
		goto g
	}
	B = m.Env.PyNumber_FloorDivide(m, e, f)
	a = m.M
	if B != 0 {
		goto o
	}
	q = f
g:
	Fn4830(m, e)
	a = m.M
	Fn4830(m, q)
	a = m.M
	C = m.G1
	Fn4859(m, C+78044, 963, C+1878)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		l = D
		n = k
		goto h
	}
	g = k
	goto b
p:
	Z = m.Env.PyObject_GetAttr(m, c, u)
	a = m.M
	e = Z
	goto f
q:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	T = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[104])))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if v == 0 {
		goto p
	}
	V = m.T0[v].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	e = V
	goto f
d:
	if l2 != 1 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto c
e:
	O = m.G1
	P = Fn4959(m, l3, l1+l2<<2, b+64, b+76, l2, o, O+78086)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P < 0 {
		goto q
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 78086
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 95378
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, h+94797, b+32)
	a = m.M
	goto a
k:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto e
h:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		g = n
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	if J != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
	goto b
o:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	l = c
	n = B
	goto h
m:
	ad = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	f = ad
	goto n
}
func Fn5097(m *base.Module) int32 {
	a := m.M
	var T, b, f, U, V, W, k, l, X, n, o, Y, p, Z, q, aa int32
	var r, g, ab, s, ac, h, t, u, ad, v, w, ae, x, y, z, af int32
	var A, i, ag, ah, B, C, ai, D, aj, ak, E, F, al, G, H, am int32
	var I, d, an, ao, ap, aq, ar, as, J, K, at, L, c, au, av, aw int32
	var ax, ay, az, aA, N, e, aB, aC, aD, aE, j, O, aF, P, aG, Q int32
	var aH, R, S int32
	var aI int64
	T = m.G0
	b = T - 32
	m.G0 = b
	f = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	k = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112]))) = p
	if p == 0 {
		goto a
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	q = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	aI = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	s = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117]))) = s
	if s == 0 {
		goto a
	}
	ac = m.G1
	h = m.G5
	t = m.Env.PySlice_New(m, h, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[118]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	x = m.G5
	y = m.Env.PySlice_New(m, ae, x, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124]))) = A
	if A == 0 {
		goto a
	}
	i = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129]))) = D
	if D == 0 {
		goto a
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = m.G1
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[130]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = al
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[132]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134]))) = I
	if I == 0 {
		goto a
	}
	d = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = as
	J = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[143]))) = L
	if L == 0 {
		goto a
	}
	c = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	N = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = N
	if N == 0 {
		goto a
	}
	e = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	j = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))) = j
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	O = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[155]))) = P
	if P == 0 {
		goto a
	}
	aG = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	Q = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[157]))) = R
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
func Fn5673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G33
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G33
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G34
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G34
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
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
	R = m.G34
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
	W = m.G33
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
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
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
	Y = m.G38
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G38
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G38
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G38
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+95158, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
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
	ax = m.G38
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G38
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G38
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G38
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+95158, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G33
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G34
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn5949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ac, b, z, r, s, A, t, B, u, C, ad, ae, D, af, E int32
	var ag, F, f, ah, v, ai, g, G, w, x, H, y, I, aj, J, ak int32
	var K, c, al, L, N, am, an, ao, d, ap, aq, h, i, O, P, j int32
	var Q, R, k, S, T, U, l, ar, as, at, n, V, W, o, X, Y int32
	var p, Z, aa, ab, e int32
	var au, av int64
	_, _, _ = al, ao, at
	q = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 7581
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 24961
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 7248
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+94797, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn5816(m, ab+7575, 477, ab+2650)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7581
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+94797, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn5950(m, ap, aq, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		e = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	ad = m.G1
	ae = Fn5894(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+7581)
	a = m.M
	if ae < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		f = D
		goto v
	}
	af = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < E {
		goto w
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 1
w:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	f = F
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		U = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ai == 0 {
		U = v
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	aj = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < J {
		goto C
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = J + 1
C:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	d = K
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	w = g
	goto n
q:
	L = c + 7675
	goto r
s:
	N = 2
	goto t
}
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, ac, b, z, r, s, A, t, B, u, C, ad, ae, D, af, E int32
	var ag, F, f, ah, v, ai, g, G, w, x, H, y, I, aj, J, ak int32
	var K, c, al, L, N, am, an, ao, d, ap, aq, h, i, O, P, j int32
	var Q, R, k, S, T, U, l, ar, as, at, n, V, W, o, X, Y int32
	var p, Z, aa, ab, e int32
	var au, av int64
	_, _, _ = al, ao, at
	q = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	z = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == q {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 7597
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 24961
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	L = c + 7248
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	if l2 < 2 {
		goto s
	}
	N = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+94797, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ab = m.G1
	Fn5816(m, ab+7591, 537, ab+2650)
	a = m.M
	e = 0
c:
	m.G0 = b + 96
	return e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 24961
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, l+94797, b+32)
	a = m.M
	goto d
a:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = Fn5954(m, ap, aq, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		e = h
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		e = h
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		e = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = h
	goto c
i:
	switch l2 + -2 {
	case 0:
		w = q
		goto n
	case 1:
		goto u
	default:
		goto p
	}
j:
	ad = m.G1
	ae = Fn5894(m, l3, l1+l2<<2, b+64, b+80, l2, r, ad+7597)
	a = m.M
	if ae < 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D != 0 {
		f = D
		goto v
	}
	af = m.G5
	E = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < E {
		goto w
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = E + 1
w:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	f = F
v:
	if 1 < uint32(l2) {
		d = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		U = l2
		goto m
	}
	v = l2 + 1
	if v == 2 {
		d = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+v<<2)))
	if ai == 0 {
		U = v
		goto m
	}
	d = f
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	goto k
o:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	goto l
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if w != 0 {
		d = w
		goto a
	}
	aj = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < J {
		goto C
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = J + 1
C:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	d = K
	goto a
u:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	w = g
	goto n
q:
	L = c + 7675
	goto r
s:
	N = 2
	goto t
}
func Fn6473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G33
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G33
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G34
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G34
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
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
	R = m.G34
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
	W = m.G33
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
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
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
	Y = m.G38
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G38
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G38
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G38
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+95158, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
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
	ax = m.G38
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G38
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G38
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G38
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+95158, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G33
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G34
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn6711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, Y, b, Z, t, u, y, aa, ab, e, p, ac, ad, ae, q, z int32
	var c, d, r, af, ag, ah, A, B, ai, C, aj, D, ak, al, f, s int32
	var am, an, ao, E, F, ap, G, aq, H, ar, as, g, at, au, av, I int32
	var J, aw, K, ax, L, ay, az, h, aA, aB, aC, N, O, v, i, j int32
	var P, Q, R, S, n, T, w, U, k, l, V, W, X, o int32
	var aD int64
	_, _ = ae, ah
	x = 0
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	Z = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == x {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
	}
	if t == 0 {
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 83029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, r+94797, b)
	a = m.M
a:
	X = m.G1
	Fn6578(m, X+83009, 368, X+2443)
	a = m.M
	o = 0
c:
	m.G0 = b + 80
	return o
d:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		o = l
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		o = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = l
	goto c
b:
	T = m.G1
	Fn6578(m, T+83009, n, T+2443)
	a = m.M
	w = 0
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == w {
		o = w
		goto c
	}
	k = U
	l = w
	goto d
o:
	ai = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[161])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if D == 0 {
		goto p
	}
	ak = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	f = ak
q:
	s = 370
	if f == 0 {
		v = s
		goto i
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[162])))
	ao = m.Env.PyDict_SetItem(m, d, an, f)
	a = m.M
	if ao < 0 {
		i = f
		j = s
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ap = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[163])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if H == 0 {
		goto r
	}
	ar = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	g = ar
s:
	if g != 0 {
		goto t
	}
	v = 371
i:
	i = 0
	j = v
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if i == 0 {
		n = j
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		n = j
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		n = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = j
	goto b
u:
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
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto o
	}
	n = 370
	goto b
g:
	if l2 != 1 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	c = q
	goto f
h:
	aa = m.G1
	ab = Fn6669(m, l3, l1+l2<<2, b+64, b+76, l2, t, aa+83029)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab < 0 {
		goto u
	}
	if l2 != 0 {
		c = e
		goto f
	}
	if e != 0 {
		c = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 83029
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 95378
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, p+94797, b+32)
	a = m.M
	goto a
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = y + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto h
p:
	al = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	f = al
	goto q
r:
	as = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	g = as
	goto s
t:
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[164])))
	av = m.Env.PyDict_SetItem(m, d, au, g)
	a = m.M
	if av < 0 {
		i = g
		j = s
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aw = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[165])))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(ax)+72))
	if L == 0 {
		goto x
	}
	ay = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	h = ay
y:
	if h != 0 {
		goto z
	}
	v = 372
	goto i
x:
	az = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	h = az
	goto y
z:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[166])))
	aC = m.Env.PyDict_SetItem(m, d, aB, h)
	a = m.M
	if aC < 0 {
		i = h
		j = s
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		k = c
		l = d
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	if O != 0 {
		k = c
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = c
	l = d
	goto d
}
func Fn7333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, Z, b, aa, h, w, p, x, q, ab, ac, r, ad, ae, af, i int32
	var ag, ah, ai, s, y, z, aj, t, ak, f, A, j, al, am, an, B int32
	var ao, ap, aq, C, d, ar, D, as, E, at, au, c, k, F, G, H int32
	var av, aw, l, I, u, J, K, L, N, O, P, Q, R, S, T, e int32
	var n, U, V, o, W, X, Y, g int32
	var ax int64
	_, _ = ai, an
	v = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	aa = m.G1
	ax = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == v {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto h
	}
	w = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 23277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 95378
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, j+94797, b)
	a = m.M
a:
	Y = m.G1
	Fn7008(m, Y+23211, 1007, Y+4278)
	a = m.M
	g = 0
c:
	m.G0 = b + 64
	return g
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		g = e
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		g = e
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = e
	goto c
b:
	T = m.G1
	Fn7008(m, T+23211, 1009, T+4278)
	a = m.M
	e = 0
	goto d
e:
	ar = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[170])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if E == 0 {
		goto o
	}
	at = m.T0[E].(func(*base.Module, int32, int32) int32)(m, d, D)
	a = m.M
	c = at
p:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto q
	}
	if 1073741823 < k {
		goto j
	}
	F = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
r:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483647), H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto f
	}
	u = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		K = u
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto f
	}
	K = J
s:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if l == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	if O != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		e = P
		goto d
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	e = R
	goto d
t:
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B == 0 {
		goto u
	}
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_GivenExceptionMatches(m, B, ap)
	a = m.M
	if aq == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	C = Fn7015(m, t)
	a = m.M
	if C == 0 {
		goto b
	}
	d = C
	goto e
g:
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[168])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[169])))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aj, t, ak)
	a = m.M
	if f == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		d = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	d = f
	goto e
h:
	if l2 != 1 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < y {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto g
l:
	r = 0
	ad = m.G1
	ae = Fn7196(m, l3, w, b+56, r, b+52, l2, h, ad+23277, r)
	a = m.M
	if ae < r {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 23277
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 95378
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, i+94797, b+32)
	a = m.M
	goto a
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	q = 0
	ab = m.G1
	ac = Fn7196(m, l3, w, b+56, q, b+52, l2, h, ab+23277, q)
	a = m.M
	if q <= ac {
		goto g
	}
	goto i
o:
	au = m.Env.PyObject_GetAttr(m, d, D)
	a = m.M
	c = au
	goto p
q:
	if 1073741823 < k {
		goto b
	}
	S = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn7342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ab, b, ac, r, s, z, t, ad, ae, e, l, af, ag, ah, n int32
	var A, u, B, ai, v, aj, h, C, o, ak, al, am, D, E, F, an int32
	var ao, ap, G, c, aq, ar, w, x, H, I, J, K, g, i, L, N int32
	var O, d, P, Q, R, S, as, T, at, U, au, av, j, p, V, W int32
	var X, f, q, Y, Z, aa, k int32
	var aw int64
	_, _ = ah, am
	y = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ac = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 43219
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+94797, b)
	a = m.M
a:
	aa = m.G1
	Fn7008(m, aa+43200, 1094, aa+4278)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		k = f
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto c
b:
	X = m.G1
	Fn7008(m, X+43200, 1101, X+4278)
	a = m.M
	f = 0
	goto d
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = m.G21
	if aq == ar {
		goto n
	}
	g = 0
	i = c
	L = b + 60
	N = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	O = 0
	d = Fn7000(m, i, L, N, O)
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
	if d == 0 {
		goto b
	}
	as = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[174])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if U == 0 {
		goto p
	}
	au = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	j = au
q:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto r
	}
	if 1073741823 < p {
		f = j
		goto d
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto d
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto t
	}
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, F, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	G = Fn7015(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
u:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[168])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ai, v, aj)
	a = m.M
	if h == 0 {
		goto s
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
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	u = n
	goto g
i:
	t = 0
	ad = m.G1
	ae = Fn7196(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ad+43219, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < t {
		goto u
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 43219
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+94797, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
y:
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
	g = x
	i = w
	L = b + 56
	N = 2
	goto o
p:
	av = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	j = av
	goto q
r:
	if 1073741823 < p {
		goto b
	}
	W = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn7345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ab, b, ac, r, s, z, t, ad, ae, e, l, af, ag, ah, n int32
	var A, u, B, ai, v, aj, h, C, o, ak, al, am, D, E, F, an int32
	var ao, ap, G, c, aq, ar, w, x, H, I, J, K, g, i, L, N int32
	var O, d, P, Q, R, S, as, T, at, U, au, av, j, p, V, W int32
	var X, f, q, Y, Z, aa, k int32
	var aw int64
	_, _ = ah, am
	y = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ac = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 22468
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+94797, b)
	a = m.M
a:
	aa = m.G1
	Fn7008(m, aa+22449, 1128, aa+4278)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		k = f
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto c
b:
	X = m.G1
	Fn7008(m, X+22449, 1134, X+4278)
	a = m.M
	f = 0
	goto d
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = m.G21
	if aq == ar {
		goto n
	}
	g = 0
	i = c
	L = b + 60
	N = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	O = 0
	d = Fn7000(m, i, L, N, O)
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
	if d == 0 {
		goto b
	}
	as = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[175])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if U == 0 {
		goto p
	}
	au = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	j = au
q:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto r
	}
	if 1073741823 < p {
		f = j
		goto d
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto d
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto t
	}
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, F, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	G = Fn7015(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
u:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[168])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ai, v, aj)
	a = m.M
	if h == 0 {
		goto s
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
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	u = n
	goto g
i:
	t = 0
	ad = m.G1
	ae = Fn7196(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ad+22468, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < t {
		goto u
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 22468
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+94797, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
y:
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
	g = x
	i = w
	L = b + 56
	N = 2
	goto o
p:
	av = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	j = av
	goto q
r:
	if 1073741823 < p {
		goto b
	}
	W = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn7346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ab, b, ac, r, s, z, t, ad, ae, e, l, af, ag, ah, n int32
	var A, u, B, ai, v, aj, h, C, o, ak, al, am, D, E, F, an int32
	var ao, ap, G, c, aq, ar, w, x, H, I, J, K, g, i, L, N int32
	var O, d, P, Q, R, S, as, T, at, U, au, av, j, p, V, W int32
	var X, f, q, Y, Z, aa, k int32
	var aw int64
	_, _ = ah, am
	y = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ac = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 21665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+94797, b)
	a = m.M
a:
	aa = m.G1
	Fn7008(m, aa+21646, 1137, aa+4278)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		k = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		k = f
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	k = f
	goto c
b:
	X = m.G1
	Fn7008(m, X+21646, 1144, X+4278)
	a = m.M
	f = 0
	goto d
e:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = m.G21
	if aq == ar {
		goto n
	}
	g = 0
	i = c
	L = b + 60
	N = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	O = 0
	d = Fn7000(m, i, L, N, O)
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
	if d == 0 {
		goto b
	}
	as = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[176])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if U == 0 {
		goto p
	}
	au = m.T0[U].(func(*base.Module, int32, int32) int32)(m, d, T)
	a = m.M
	j = au
q:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto r
	}
	if 1073741823 < p {
		f = j
		goto d
	}
	V = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	goto d
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto t
	}
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, F, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	G = Fn7015(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
u:
	if e == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
g:
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[168])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ai, v, aj)
	a = m.M
	if h == 0 {
		goto s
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
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	u = n
	goto g
i:
	t = 0
	ad = m.G1
	ae = Fn7196(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ad+21665, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < t {
		goto u
	}
	if l2 != 0 {
		u = e
		goto g
	}
	if e != 0 {
		u = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 21665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+94797, b+32)
	a = m.M
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
y:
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
	g = x
	i = w
	L = b + 56
	N = 2
	goto o
p:
	av = m.Env.PyObject_GetAttr(m, d, T)
	a = m.M
	j = av
	goto q
r:
	if 1073741823 < p {
		goto b
	}
	W = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn7348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, Y, b, Z, p, q, w, r, aa, ab, f, j, ac, ad, ae, k int32
	var x, e, y, z, af, ag, c, A, B, ah, ai, aj, ak, l, al, am int32
	var an, C, D, E, F, g, G, ao, s, H, ap, aq, I, n, J, K int32
	var t, d, L, ar, as, N, O, u, P, Q, R, S, T, U, h, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, an
	v = 0
	Y = m.G0
	b = Y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	Z = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	if l3 == v {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 64086
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 95378
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+94797, b)
	a = m.M
a:
	X = m.G1
	Fn7008(m, X+64067, 1164, X+4278)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		i = h
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		i = h
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		i = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = h
	goto c
b:
	U = m.G1
	Fn7008(m, U+64067, 1165, U+4278)
	a = m.M
	h = 0
	goto i
p:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
j:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if F != 0 {
		goto q
	}
	if 1073741823 < g {
		goto k
	}
	G = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	ao = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[180])))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		d = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[180])))
	n = aq
r:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		d = n
		goto d
	}
	K = J + 1
	t = n
s:
	*(*int32)(unsafe.Add(a, uint32(t))) = K
	d = t
d:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	N = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483647), L)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto e
	}
	u = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		Q = u
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto e
	}
	Q = P
t:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if N == 0 {
		goto b
	}
	h = N
	goto i
u:
	E = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if E < 0 {
		goto p
	}
	F = E
	goto j
v:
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
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
w:
	z = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ag, b+56, int32(-2147483646), int32(0))
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto l
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if c == 0 {
		goto b
	}
	ah = m.G12
	if c == ah {
		goto m
	}
	ai = m.G11
	if c == ai {
		goto m
	}
	aj = m.G5
	if c != aj {
		goto u
	}
m:
	ak = m.G12
	F = base.B2i32(c == ak)
	goto j
g:
	if l2 != 1 {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	e = k
	goto f
h:
	r = 0
	aa = m.G1
	ab = Fn7196(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, aa+64086, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab < r {
		goto v
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 64086
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 95378
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, j+94797, b+32)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < w {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto h
q:
	if 1073741823 < g {
		d = c
		goto d
	}
	I = g + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if g == 1073741823 {
		d = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		K = I
		t = c
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = c
	goto r
}
func Fn7911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, ab, b, x, p, q, y, r, z, s, A, ac, ad, B, ae, C int32
	var af, D, e, ag, t, ah, f, E, u, v, F, w, G, ai, H, aj int32
	var I, d, ak, J, K, al, am, an, c, ao, L, ap, g, N, O, h int32
	var P, Q, R, aq, S, ar, as, T, i, at, au, av, j, U, V, k int32
	var W, X, l, Y, Z, aa, n int32
	var aw, ax int64
	_, _, _ = ak, an, av
	o = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	x = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == o {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 11809
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 24961
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	J = d + 7248
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto s
	}
	K = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, d+94797, b)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aa = m.G1
	Fn7863(m, aa+11768, 24, aa+3424)
	a = m.M
	n = 0
f:
	m.G0 = b + 96
	return n
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 11809
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 24961
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, i+94797, b+32)
	a = m.M
	goto c
a:
	ao = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < L {
		goto u
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = L + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = m.G5
	if 1073741823 < R {
		n = aq
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	ar = m.G5
	if S != 0 {
		n = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = m.G5
	n = as
	goto f
i:
	switch l2 + -2 {
	case 0:
		u = o
		goto n
	case 1:
		goto v
	default:
		goto p
	}
j:
	ac = m.G1
	ad = Fn7903(m, l3, l1+l2<<2, b+64, b+80, l2, p, ac+11809)
	a = m.M
	if ad < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		e = B
		goto w
	}
	ae = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < C {
		goto x
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = C + 1
x:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	e = D
w:
	if 1 < uint32(l2) {
		c = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ag == 0 {
		T = l2
		goto m
	}
	t = l2 + 1
	if t == 2 {
		c = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+t<<2)))
	if ah == 0 {
		T = t
		goto m
	}
	c = e
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	goto j
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if u != 0 {
		c = u
		goto a
	}
	ai = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < H {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = H + 1
D:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	c = I
	goto a
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	u = f
	goto n
q:
	J = d + 7675
	goto r
s:
	K = 2
	goto t
}
func Fn7913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, ab, b, x, p, q, y, r, z, s, A, ac, ad, B, ae, C int32
	var af, D, e, ag, t, ah, f, E, u, v, F, w, G, ai, H, aj int32
	var I, d, ak, J, K, al, am, an, c, ao, L, ap, g, N, O, h int32
	var P, Q, R, aq, S, ar, as, T, i, at, au, av, j, U, V, k int32
	var W, X, l, Y, Z, aa, n int32
	var aw, ax int64
	_, _, _ = ak, an, av
	o = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	x = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == o {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 45823
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 24961
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	J = d + 7248
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto s
	}
	K = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, d+94797, b)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aa = m.G1
	Fn7863(m, aa+45782, 33, aa+3424)
	a = m.M
	n = 0
f:
	m.G0 = b + 96
	return n
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 45823
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 24961
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, i+94797, b+32)
	a = m.M
	goto c
a:
	ao = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < L {
		goto u
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = L + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = m.G5
	if 1073741823 < R {
		n = aq
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	ar = m.G5
	if S != 0 {
		n = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = m.G5
	n = as
	goto f
i:
	switch l2 + -2 {
	case 0:
		u = o
		goto n
	case 1:
		goto v
	default:
		goto p
	}
j:
	ac = m.G1
	ad = Fn7903(m, l3, l1+l2<<2, b+64, b+80, l2, p, ac+45823)
	a = m.M
	if ad < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		e = B
		goto w
	}
	ae = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < C {
		goto x
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = C + 1
x:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	e = D
w:
	if 1 < uint32(l2) {
		c = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ag == 0 {
		T = l2
		goto m
	}
	t = l2 + 1
	if t == 2 {
		c = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+t<<2)))
	if ah == 0 {
		T = t
		goto m
	}
	c = e
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	goto j
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if u != 0 {
		c = u
		goto a
	}
	ai = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < H {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = H + 1
D:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	c = I
	goto a
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	u = f
	goto n
q:
	J = d + 7675
	goto r
s:
	K = 2
	goto t
}
func Fn8384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, ag, b, ah, u, v, B, ai, aj, g, o, ak, al, am, p, C int32
	var e, an, D, ao, E, ap, q, aq, ar, as, F, G, at, c, l, au int32
	var av, H, I, J, K, aw, w, r, L, h, ax, N, ay, O, az, aA int32
	var d, P, aB, aC, Q, R, S, aD, x, s, T, n, f, U, V, W int32
	var X, y, Y, i, j, k, Z, aa, ab, t, ac, ad, ae, af, z int32
	var aE int64
	_, _ = am, as
	A = 0
	ag = m.G0
	b = ag - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	ah = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 82810
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, q+94797, b)
	a = m.M
a:
	af = m.G1
	Fn8063(m, af+82637, 728, af+1558)
	a = m.M
	z = 0
h:
	m.G0 = b + 80
	return z
i:
	l = 0
	if c == l {
		i = l
		j = l
		k = l
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = m.G34
	if au != av {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H <= 1073741823 {
		goto q
	}
	h = c
c:
	ax = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[186])))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if O == 0 {
		goto r
	}
	az = m.T0[O].(func(*base.Module, int32, int32) int32)(m, e, N)
	a = m.M
	d = az
s:
	if d != 0 {
		goto t
	}
	P = 0
	i = P
	j = h
	k = P
b:
	Fn8022(m, i)
	a = m.M
	Fn8022(m, j)
	a = m.M
	Fn8022(m, k)
	a = m.M
	Z = m.G1
	Fn8063(m, Z+82637, 729, Z+1558)
	a = m.M
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == aa {
		z = l
		goto h
	}
	t = ab
	ac = aa
u:
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	z = ac
	goto h
v:
	at = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	c = at
	goto i
w:
	if g == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
d:
	an = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[185])))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if E == 0 {
		goto v
	}
	ap = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	c = ap
	goto i
f:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	e = p
	goto d
g:
	ai = m.G1
	aj = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, u, ai+82810)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj < 0 {
		goto w
	}
	if l2 != 0 {
		e = g
		goto d
	}
	if g != 0 {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 82810
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+94797, b+32)
	a = m.M
	goto a
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto g
k:
	if 1073741823 < w {
		h = r
		goto c
	}
	L = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = r
	goto c
p:
	J = m.Env.PyNumber_Long(m, c)
	a = m.M
	if J != 0 {
		goto z
	}
	K = 0
	i = c
	j = K
	k = K
	goto b
q:
	I = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	w = I
	r = c
	goto k
z:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	w = aw
	r = J
	goto k
r:
	aA = m.Env.PyObject_GetAttr(m, e, N)
	a = m.M
	d = aA
	goto s
t:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = m.G34
	if aB != aC {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q <= 1073741823 {
		goto B
	}
	n = d
e:
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f != 0 {
		goto C
	}
	i = 0
	j = h
	k = n
	goto b
l:
	if 1073741823 < x {
		n = s
		goto e
	}
	T = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		n = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = s
	goto e
A:
	S = m.Env.PyNumber_Long(m, d)
	a = m.M
	if S != 0 {
		goto D
	}
	i = d
	j = h
	k = 0
	goto b
B:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	x = R
	s = d
	goto l
D:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aD
	s = S
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	U = m.Env.PyObject_Hash(m, f)
	a = m.M
	if U == -1 {
		V = 0
		i = f
		j = V
		k = V
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	y = 0
	Y = m.Env.PyLong_FromSsize_t(m, U)
	a = m.M
	if Y != 0 {
		t = e
		ac = Y
		goto u
	}
	i = y
	j = y
	k = y
	goto b
}
func Fn8433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aa, b, ab, q, r, w, ac, ad, d, l, ae, af, ag, n, x int32
	var g, y, ah, s, ai, h, z, o, aj, ak, al, A, B, C, am, an int32
	var ao, D, c, ap, E, aq, F, ar, as, e, at, au, t, u, G, H int32
	var I, J, f, i, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var j, p, X, Y, Z, k int32
	var av int64
	_, _ = ag, al
	v = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ab = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+94797, b)
	a = m.M
a:
	Z = m.G1
	Fn8063(m, Z+65039, 1304, Z+1558)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		k = j
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		k = j
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto c
b:
	W = m.G1
	Fn8063(m, W+65039, 1307, W+1558)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[189])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if F == 0 {
		goto o
	}
	ar = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, E)
	a = m.M
	e = ar
p:
	if e == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G21
	if at == au {
		goto r
	}
	f = 0
	i = c
	K = b + 60
	L = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn8056(m, i, K, L)
	a = m.M
	if f == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if N == 0 {
		goto b
	}
	j = N
	goto i
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn8070(m, s)
	a = m.M
	if D == 0 {
		goto b
	}
	c = D
	goto d
v:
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
f:
	y = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[188])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, s, ai)
	a = m.M
	if h == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	ac = m.G1
	ad = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+65061)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad < 0 {
		goto v
	}
	if l2 != 0 {
		g = d
		goto f
	}
	if d != 0 {
		g = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 65061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+94797, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	as = m.Env.PyObject_GetAttr(m, g, E)
	a = m.M
	e = as
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = u
	i = t
	K = b + 56
	L = 2
	goto s
}
func Fn8438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, ac, b, ad, s, t, x, ae, af, f, o, ag, ah, ai, p, y int32
	var c, aj, z, ak, A, al, q, am, an, ao, B, C, ap, e, j, aq int32
	var D, ar, E, as, at, g, F, G, H, I, J, K, u, L, au, N int32
	var av, O, aw, ax, d, P, ay, az, aA, aB, Q, R, S, T, U, aC int32
	var aD, r, V, W, v, k, l, X, Y, h, i, Z, aa, ab, n int32
	var aE int64
	_, _ = ai, ao
	w = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	ad = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == w {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 47144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 95378
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, q+94797, b)
	a = m.M
a:
	ab = m.G1
	Fn8063(m, ab+47057, 1342, ab+1558)
	a = m.M
	n = 0
b:
	m.G0 = b + 80
	return n
h:
	j = 0
	if e == j {
		k = j
		l = j
		goto c
	}
	aq = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[191])))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if E == 0 {
		goto p
	}
	as = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	g = as
q:
	if g != 0 {
		goto r
	}
	k = 0
	l = e
c:
	Fn8022(m, l)
	a = m.M
	Fn8022(m, k)
	a = m.M
	X = m.G1
	Fn8063(m, X+47057, 1358, X+1558)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		n = j
		goto b
	}
	h = Y
	i = j
d:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		n = i
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		n = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = i
	goto b
s:
	ap = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	e = ap
	goto h
t:
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aj = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[190])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if A == 0 {
		goto s
	}
	al = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	e = al
	goto h
f:
	if l2 != 1 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	c = p
	goto e
g:
	ae = m.G1
	af = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, s, ae+47144)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto t
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 47144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, o+94797, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto g
p:
	at = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	g = at
	goto q
r:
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
	H = 0
	I = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if I < H {
		k = g
		l = H
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	if I == 0 {
		goto w
	}
	u = m.G11
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L < 1073741824 {
		W = L
		v = u
		goto k
	}
	h = c
	i = u
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	h = c
	i = v
	goto d
w:
	au = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[192])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if O == 0 {
		goto x
	}
	aw = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, N)
	a = m.M
	d = aw
y:
	if d != 0 {
		goto z
	}
	P = 0
	k = P
	l = P
	goto c
x:
	ax = m.Env.PyObject_GetAttr(m, c, N)
	a = m.M
	d = ax
	goto y
z:
	ay = m.G12
	if d == ay {
		goto l
	}
	az = m.G11
	if d == az {
		goto l
	}
	aA = m.G5
	if d != aA {
		goto A
	}
l:
	aB = m.G12
	S = base.B2i32(d == aB)
B:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aC = m.G12
	aD = m.G11
	if S != 0 {
		goto C
	}
	r = aC
D:
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= V {
		h = c
		i = r
		goto d
	}
	W = V
	v = r
	goto k
A:
	Q = 0
	R = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if R < Q {
		k = d
		l = Q
		goto c
	}
	S = R
	goto B
C:
	r = aD
	goto D
}
func Fn8450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aa, b, ab, q, r, w, ac, ad, d, l, ae, af, ag, n, x int32
	var g, y, ah, s, ai, h, z, o, aj, ak, al, A, B, C, am, an int32
	var ao, D, c, ap, E, aq, F, ar, as, e, at, au, t, u, G, H int32
	var I, J, f, i, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var j, p, X, Y, Z, k int32
	var av int64
	_, _ = ag, al
	v = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ab = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 40054
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+94797, b)
	a = m.M
a:
	Z = m.G1
	Fn8063(m, Z+40030, 1460, Z+1558)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		k = j
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		k = j
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto c
b:
	W = m.G1
	Fn8063(m, W+40030, 1462, W+1558)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[189])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if F == 0 {
		goto o
	}
	ar = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, E)
	a = m.M
	e = ar
p:
	if e == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G21
	if at == au {
		goto r
	}
	f = 0
	i = c
	K = b + 60
	L = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn8056(m, i, K, L)
	a = m.M
	if f == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if N == 0 {
		goto b
	}
	j = N
	goto i
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn8070(m, s)
	a = m.M
	if D == 0 {
		goto b
	}
	c = D
	goto d
v:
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
f:
	y = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[193])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, s, ai)
	a = m.M
	if h == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	ac = m.G1
	ad = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+40054)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad < 0 {
		goto v
	}
	if l2 != 0 {
		g = d
		goto f
	}
	if d != 0 {
		g = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 40054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+94797, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	as = m.Env.PyObject_GetAttr(m, g, E)
	a = m.M
	e = as
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = u
	i = t
	K = b + 56
	L = 2
	goto s
}
func Fn8482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aa, b, ab, q, r, w, ac, ad, d, l, ae, af, ag, n, x int32
	var g, y, ah, s, ai, h, z, o, aj, ak, al, A, B, C, am, an int32
	var ao, D, c, ap, E, aq, F, ar, as, e, at, au, t, u, G, H int32
	var I, J, f, i, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var j, p, X, Y, Z, k int32
	var av int64
	_, _ = ag, al
	v = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ab = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+94797, b)
	a = m.M
a:
	Z = m.G1
	Fn8063(m, Z+65010, 2032, Z+1558)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		k = j
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		k = j
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto c
b:
	W = m.G1
	Fn8063(m, W+65010, 2035, W+1558)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[189])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if F == 0 {
		goto o
	}
	ar = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, E)
	a = m.M
	e = ar
p:
	if e == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G21
	if at == au {
		goto r
	}
	f = 0
	i = c
	K = b + 60
	L = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn8056(m, i, K, L)
	a = m.M
	if f == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if N == 0 {
		goto b
	}
	j = N
	goto i
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn8070(m, s)
	a = m.M
	if D == 0 {
		goto b
	}
	c = D
	goto d
v:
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
f:
	y = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[194])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, s, ai)
	a = m.M
	if h == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	ac = m.G1
	ad = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+65061)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad < 0 {
		goto v
	}
	if l2 != 0 {
		g = d
		goto f
	}
	if d != 0 {
		g = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 65061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+94797, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	as = m.Env.PyObject_GetAttr(m, g, E)
	a = m.M
	e = as
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = u
	i = t
	K = b + 56
	L = 2
	goto s
}
func Fn8483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ac, b, ad, q, r, z, ae, af, f, l, ag, ah, ai, n, A int32
	var c, aj, B, ak, C, al, o, am, an, ao, D, E, ap, d, aq, ar int32
	var F, as, G, at, au, s, av, H, aw, I, ax, ay, e, t, u, az int32
	var J, aA, K, aB, aC, g, L, N, O, P, Q, R, aD, aE, j, S int32
	var T, U, V, v, w, x, W, i, X, Y, h, p, Z, aa, ab, k int32
	var aF int64
	_, _ = ai, ao
	y = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ad = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == y {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+94797, b)
	a = m.M
a:
	ab = m.G1
	Fn8063(m, ab+7684, 2037, ab+1558)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	if d == 0 {
		goto n
	}
	aq = m.G5
	if d == aq {
		goto o
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[197])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto p
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	s = at
q:
	if s != 0 {
		i = s
		goto c
	}
	U = 0
	V = 2048
r:
	v = 0
	w = U
	x = V
i:
	Fn8022(m, v)
	a = m.M
	Fn8022(m, w)
	a = m.M
	W = m.G1
	Fn8063(m, W+7684, x, W+1558)
	a = m.M
	i = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		h = i
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		h = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = i
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		k = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		k = h
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = h
	goto b
s:
	ap = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = ap
	goto h
t:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aj = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[195])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if C == 0 {
		goto s
	}
	al = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = al
	goto h
f:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto e
g:
	ae = m.G1
	af = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, q, ae+7777)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto t
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 7777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+94797, b+32)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
n:
	T = m.G1
	Fn8063(m, T+7684, 2046, T+1558)
	a = m.M
	h = 0
	goto d
o:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[190])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto w
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = ax
x:
	t = 2049
	u = 0
	if e == u {
		U = u
		V = t
		goto r
	}
	az = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[196])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if K == 0 {
		goto y
	}
	aB = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	g = aB
z:
	if g == 0 {
		v = e
		w = u
		x = t
		goto i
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
	P = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if O <= P {
		goto A
	}
	v = O
	w = g
	x = t
	goto i
p:
	au = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	s = au
	goto q
w:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = ay
	goto x
y:
	aC = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	g = aC
	goto z
A:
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
	aD = m.G11
	aE = m.G12
	if P == 1 {
		goto B
	}
	j = aD
C:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		i = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	i = j
	goto c
B:
	j = aE
	goto C
}
func Fn8486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ac, b, ad, q, r, z, ae, af, f, l, ag, ah, ai, n, A int32
	var c, aj, B, ak, C, al, o, am, an, ao, D, E, ap, d, aq, ar int32
	var F, as, G, at, au, s, av, H, aw, I, ax, ay, e, t, u, az int32
	var J, aA, K, aB, aC, g, L, N, O, P, Q, R, aD, aE, j, S int32
	var T, U, V, v, w, x, W, i, X, Y, h, p, Z, aa, ab, k int32
	var aF int64
	_, _ = ai, ao
	y = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ad = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == y {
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
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 46939
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, o+94797, b)
	a = m.M
a:
	ab = m.G1
	Fn8063(m, ab+46844, 2065, ab+1558)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	if d == 0 {
		goto n
	}
	aq = m.G5
	if d == aq {
		goto o
	}
	ar = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[199])))
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = *(*int32)(unsafe.Add(a, uint32(as)+72))
	if G == 0 {
		goto p
	}
	at = m.T0[G].(func(*base.Module, int32, int32) int32)(m, d, F)
	a = m.M
	s = at
q:
	if s != 0 {
		i = s
		goto c
	}
	U = 0
	V = 2075
r:
	v = 0
	w = U
	x = V
i:
	Fn8022(m, v)
	a = m.M
	Fn8022(m, w)
	a = m.M
	W = m.G1
	Fn8063(m, W+46844, x, W+1558)
	a = m.M
	i = 0
c:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		h = i
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		h = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = i
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		k = h
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		k = h
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		k = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = h
	goto b
s:
	ap = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	d = ap
	goto h
t:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
e:
	aj = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[195])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if C == 0 {
		goto s
	}
	al = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	d = al
	goto h
f:
	if l2 != 1 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto e
g:
	ae = m.G1
	af = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, q, ae+46939)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto t
	}
	if l2 != 0 {
		c = f
		goto e
	}
	if f != 0 {
		c = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 46939
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+94797, b+32)
	a = m.M
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
n:
	T = m.G1
	Fn8063(m, T+46844, 2073, T+1558)
	a = m.M
	h = 0
	goto d
o:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[190])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto w
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = ax
x:
	t = 2076
	u = 0
	if e == u {
		U = u
		V = t
		goto r
	}
	az = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[198])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if K == 0 {
		goto y
	}
	aB = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	g = aB
z:
	if g == 0 {
		v = e
		w = u
		x = t
		goto i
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
	P = m.Env.PySequence_Contains(m, g, c)
	a = m.M
	if O <= P {
		goto A
	}
	v = O
	w = g
	x = t
	goto i
p:
	au = m.Env.PyObject_GetAttr(m, d, F)
	a = m.M
	s = au
	goto q
w:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = ay
	goto x
y:
	aC = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	g = aC
	goto z
A:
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
	aD = m.G11
	aE = m.G12
	if P == 1 {
		goto B
	}
	j = aD
C:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		i = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = S + 1
	i = j
	goto c
B:
	j = aE
	goto C
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, V, b, W, p, q, v, X, Y, f, k, Z, aa, ab, l, w int32
	var e, ac, x, ad, y, ae, n, af, ag, ah, z, A, ai, d, aj, ak int32
	var B, al, C, am, an, r, ao, D, ap, E, aq, ar, c, F, as, G int32
	var at, H, au, av, aw, ax, ay, az, I, aA, aB, aC, J, K, g, L int32
	var N, O, s, t, P, h, Q, R, i, o, S, T, U, j int32
	var aD int64
	var aE float64
	_, _ = ab, ah
	u = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	W = m.G1
	aD = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == u {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 48223
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+94797, b)
	a = m.M
a:
	U = m.G1
	Fn8063(m, U+48096, 2151, U+1558)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
i:
	if d == 0 {
		goto m
	}
	aj = m.G5
	if d == aj {
		goto n
	}
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[201])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto o
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	r = am
p:
	if r != 0 {
		h = r
		goto c
	}
	s = 0
	t = 2162
j:
	Fn8022(m, s)
	a = m.M
	P = m.G1
	Fn8063(m, P+48096, t, P+1558)
	a = m.M
	h = 0
c:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		i = h
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		i = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = h
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		j = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		j = i
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = i
	goto b
q:
	ai = m.Env.PyObject_GetAttr(m, e, x)
	a = m.M
	d = ai
	goto i
r:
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
f:
	ac = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[195])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	if y == 0 {
		goto q
	}
	ae = m.T0[y].(func(*base.Module, int32, int32) int32)(m, e, x)
	a = m.M
	d = ae
	goto i
g:
	if l2 != 1 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	e = l
	goto f
h:
	X = m.G1
	Y = Fn8248(m, l3, l1+l2<<2, b+64, b+76, l2, p, X+48223)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto r
	}
	if l2 != 0 {
		e = f
		goto f
	}
	if f != 0 {
		e = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48223
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, k+94797, b+32)
	a = m.M
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
m:
	O = m.G1
	Fn8063(m, O+48096, 2160, O+1558)
	a = m.M
	i = 0
	goto e
n:
	ao = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[189])))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if E == 0 {
		goto u
	}
	aq = m.T0[E].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	c = aq
v:
	F = 2163
	if c != 0 {
		goto w
	}
	s = 0
	t = F
	goto j
o:
	an = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	r = an
	goto p
u:
	ar = m.Env.PyObject_GetAttr(m, e, D)
	a = m.M
	c = ar
	goto v
w:
	as = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[200])))
	at = m.G12
	if c == G {
		g = at
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G34
	if H != au {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = m.G11
	if av&-6 != 8 {
		g = aw
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = m.G11
	az = m.G12
	if ax == 1 {
		goto y
	}
	I = ay
z:
	g = I
d:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		h = g
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		h = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
	goto c
x:
	aA = m.G33
	if H != aA {
		goto A
	}
	aE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aB = m.G11
	aC = m.G12
	if base.F64_eq(aE, float64(1)) != 0 {
		goto B
	}
	J = aB
C:
	g = J
	goto d
y:
	I = az
	goto z
A:
	K = m.Env.PyObject_RichCompare(m, c, G, int32(2))
	a = m.M
	if K == 0 {
		s = c
		t = F
		goto j
	}
	g = K
	goto d
B:
	J = aC
	goto C
}
func Fn8504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aa, b, ab, q, r, w, ac, ad, d, l, ae, af, ag, n, x int32
	var g, y, ah, s, ai, h, z, o, aj, ak, al, A, B, C, am, an int32
	var ao, D, c, ap, E, aq, F, ar, as, e, at, au, t, u, G, H int32
	var I, J, f, i, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var j, p, X, Y, Z, k int32
	var av int64
	_, _ = ag, al
	v = 0
	aa = m.G0
	b = aa - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	ab = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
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
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 40054
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 95378
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+94797, b)
	a = m.M
a:
	Z = m.G1
	Fn8063(m, Z+40003, 2254, Z+1558)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		k = j
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		k = j
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = j
	goto c
b:
	W = m.G1
	Fn8063(m, W+40003, 2256, W+1558)
	a = m.M
	j = 0
	goto i
d:
	ap = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[189])))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if F == 0 {
		goto o
	}
	ar = m.T0[F].(func(*base.Module, int32, int32) int32)(m, g, E)
	a = m.M
	e = ar
p:
	if e == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = m.G21
	if at == au {
		goto r
	}
	f = 0
	i = c
	K = b + 60
	L = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	N = Fn8056(m, i, K, L)
	a = m.M
	if f == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if N == 0 {
		goto b
	}
	j = N
	goto i
t:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		goto u
	}
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, C, an)
	a = m.M
	if ao == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn8070(m, s)
	a = m.M
	if D == 0 {
		goto b
	}
	c = D
	goto d
v:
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
f:
	y = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[187])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[202])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, s, ai)
	a = m.M
	if h == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	c = h
	goto d
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	g = n
	goto f
h:
	ac = m.G1
	ad = Fn8248(m, l3, l1+l2<<2, b+56, b+52, l2, q, ac+40054)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad < 0 {
		goto v
	}
	if l2 != 0 {
		g = d
		goto f
	}
	if d != 0 {
		g = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 40054
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 95378
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+94797, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = w + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	as = m.Env.PyObject_GetAttr(m, g, E)
	a = m.M
	e = as
	goto p
q:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
r:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
z:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto l
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	f = u
	i = t
	K = b + 56
	L = 2
	goto s
}
func Fn8967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G33
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G33
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G34
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G34
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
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
	R = m.G34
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
	W = m.G33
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
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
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
	Y = m.G38
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G38
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G38
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G38
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+95158, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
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
	ax = m.G38
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G38
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G38
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G38
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+95158, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G33
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G34
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn8986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ab, b, ac, q, r, z, ad, ae, f, k, af, ag, ah, l, A int32
	var s, B, ai, t, aj, h, C, n, ak, al, am, D, E, F, an, ao int32
	var ap, G, d, aq, ar, u, v, H, I, J, K, g, i, L, N, c int32
	var O, P, Q, R, as, at, S, T, U, w, x, o, V, W, X, e int32
	var p, Y, Z, aa, j int32
	var au int64
	_, _ = ah, am
	y = 0
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ac = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	if l3 == y {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 48400
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 95378
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, n+94797, b)
	a = m.M
a:
	aa = m.G1
	Fn8838(m, aa+48393, 330, aa+3178)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		j = e
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = e
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = e
	goto d
b:
	X = m.G1
	Fn8838(m, X+48393, 332, X+3178)
	a = m.M
	e = 0
	goto c
e:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = m.G21
	if aq == ar {
		goto o
	}
	g = 0
	i = d
	L = b + 60
	N = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	c = Fn8842(m, i, L, N)
	a = m.M
	if g == 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if c == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = m.G34
	if as != at {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 1073741823 {
		goto r
	}
	e = c
	goto c
s:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto t
	}
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_GivenExceptionMatches(m, F, ao)
	a = m.M
	if ap == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	G = Fn8858(m, t)
	a = m.M
	if G == 0 {
		goto b
	}
	d = G
	goto e
u:
	if f == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	B = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[204])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[205])))
	aj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ai, t, aj)
	a = m.M
	if h == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		d = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = C + 1
	d = h
	goto e
h:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	s = l
	goto g
i:
	ad = m.G1
	ae = Fn8934(m, l3, l1+l2<<2, b+56, b+52, l2, q, ad+48400)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae < 0 {
		goto u
	}
	if l2 != 0 {
		s = f
		goto g
	}
	if f != 0 {
		s = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 48400
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, k+94797, b+32)
	a = m.M
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto i
o:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	g = v
	i = u
	L = b + 56
	N = 2
	goto p
z:
	if 1073741823 < w {
		goto b
	}
	W = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
l:
	if 1073741823 < x {
		e = o
		goto c
	}
	V = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		e = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = o
	goto c
q:
	U = m.Env.PyNumber_Long(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 0 {
		goto z
	}
	x = w
	o = U
	goto l
r:
	T = S + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	x = T
	o = c
	goto l
}
func Fn9288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, ab, b, x, q, r, y, s, z, t, A, ac, ad, B, ae, C int32
	var af, D, e, ag, u, ah, f, E, v, w, F, g, G, ai, H, aj int32
	var I, c, ak, J, K, al, am, an, h, ao, d, i, ap, aq, L, N int32
	var O, j, P, Q, R, S, T, k, ar, as, at, l, U, V, n, W int32
	var X, o, Y, Z, aa int32
	var au, av int64
	_, _, _ = ak, an, at
	p = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	x = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	if l3 == p {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 68294
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 24961
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	J = c + 7248
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto t
	}
	K = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, c+94797, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	aa = m.G1
	Fn9196(m, aa+68277, 346, aa+1755)
	a = m.M
f:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 68294
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24961
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+94797, b+32)
	a = m.M
	goto c
n:
	ap = m.G68
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn9243(m, aq)
	a = m.M
	L = m.G1
	Fn9196(m, L+68277, 355, L+1755)
	a = m.M
	if d == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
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
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = ao
	i = h
	goto n
i:
	switch l2 + -2 {
	case 0:
		v = p
		goto o
	case 1:
		goto v
	default:
		goto q
	}
j:
	ac = m.G1
	ad = Fn9236(m, l3, l1+l2<<2, b+64, b+80, l2, q, ac+68294)
	a = m.M
	if ad < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		e = B
		goto w
	}
	ae = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < C {
		goto x
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = C + 1
x:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	e = D
w:
	if 1 < uint32(l2) {
		h = e
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ag == 0 {
		T = l2
		goto m
	}
	u = l2 + 1
	if u == 2 {
		h = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+u<<2)))
	if ah == 0 {
		T = u
		goto m
	}
	h = e
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	goto j
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if v != 0 {
		d = g
		i = v
		goto n
	}
	ai = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < H {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = H + 1
D:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	h = I
	goto b
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	v = f
	goto o
r:
	J = c + 7675
	goto s
t:
	K = 2
	goto u
}
func Fn9792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, Z, b, aa, q, r, x, ab, ac, e, k, ad, ae, af, l, y int32
	var s, z, ag, t, ah, g, A, n, ai, aj, ak, B, C, D, al, am int32
	var an, E, c, ao, F, ap, G, aq, ar, d, o, H, as, at, u, v int32
	var I, J, K, L, h, f, N, O, P, Q, R, S, T, U, V, i int32
	var p, W, X, Y, j int32
	var au int64
	_, _ = af, ak
	w = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aa = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 49562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 95378
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+94797, b)
	a = m.M
a:
	Y = m.G1
	Fn9738(m, Y+49412, 106, Y+3532)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		j = i
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		j = i
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = i
	goto c
b:
	V = m.G1
	Fn9738(m, V+49412, 116, V+3532)
	a = m.M
	i = 0
	goto i
d:
	ao = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[211])))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ap)+72))
	if G == 0 {
		goto o
	}
	aq = m.T0[G].(func(*base.Module, int32, int32) int32)(m, c, F)
	a = m.M
	d = aq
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
	as = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = m.G21
	if as == at {
		goto r
	}
	h = d
	f = 0
	N = b + 60
	O = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	P = Fn9735(m, h, N, O)
	a = m.M
	if f == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	if R != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if P == 0 {
		goto b
	}
	i = P
	goto i
t:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto u
	}
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_GivenExceptionMatches(m, D, am)
	a = m.M
	if an == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	E = Fn9740(m, t)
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[209])))
	t = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[210])))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, ag, t, ah)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	s = l
	goto f
h:
	ab = m.G1
	ac = Fn9784(m, l3, l1+l2<<2, b+56, b+52, l2, q, ab+49562)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 49562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 95378
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+94797, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	ar = m.Env.PyObject_GetAttr(m, c, F)
	a = m.M
	d = ar
	goto p
q:
	if 1073741823 < o {
		goto b
	}
	U = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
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
	N = b + 56
	O = 2
	goto s
}
func Fn9865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, ac, b, x, q, r, y, s, z, t, A, ad, B, ae, C, af int32
	var D, ag, E, e, ah, u, ai, f, F, v, w, G, g, H, aj, I int32
	var ak, J, c, al, K, L, am, an, ao, h, ap, d, i, aq, ar, N int32
	var O, P, j, Q, R, S, T, U, k, as, at, au, l, V, W, n int32
	var X, Y, o, Z, aa, ab int32
	var av, aw int64
	_, _, _ = al, ao, au
	p = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	x = m.G1
	av = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aw
	if l3 == p {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 9824
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 24961
	al = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto r
	}
	K = c + 7248
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if l2 < 2 {
		goto t
	}
	L = 3
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, c+94797, b)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if n == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	if Y != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if o == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto e
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	ab = m.G1
	Fn9813(m, ab+9755, 17, ab+1071)
	a = m.M
f:
	m.G0 = b + 96
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if l == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 9824
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 24961
	as = m.G10
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, k+94797, b+32)
	a = m.M
	goto c
n:
	aq = m.G24
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	Fn9859(m, ar)
	a = m.M
	N = m.G1
	Fn9813(m, N+9755, 18, N+1071)
	a = m.M
	if d == 0 {
		goto g
	}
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
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
b:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = ap
	i = h
	goto n
i:
	switch l2 + -2 {
	case 0:
		v = p
		goto o
	case 1:
		goto v
	default:
		goto q
	}
j:
	ad = m.G1
	B = 0
	ae = Fn9858(m, l3, l1+l2<<2, b+64, b+80, l2, q, ad+9824, B)
	a = m.M
	if ae < B {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C != 0 {
		e = C
		goto w
	}
	af = m.G5
	D = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < D {
		goto x
	}
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag))) = D + 1
x:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	e = E
w:
	if 1 < uint32(l2) {
		h = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ah == 0 {
		U = l2
		goto m
	}
	u = l2 + 1
	if u == 2 {
		h = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+80+u<<2)))
	if ai == 0 {
		U = u
		goto m
	}
	h = e
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	goto j
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	if v != 0 {
		d = g
		i = v
		goto n
	}
	aj = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < I {
		goto D
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = I + 1
D:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	h = J
	goto b
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	v = f
	goto o
r:
	K = c + 7675
	goto s
t:
	L = 2
	goto u
}
func Fn11131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, ab, b, x, p, q, y, r, z, s, A, ac, ad, B, ae, C int32
	var af, D, e, ag, t, ah, f, E, u, v, F, w, G, ai, H, aj int32
	var I, d, ak, J, K, al, am, an, c, ao, L, ap, g, N, O, h int32
	var P, Q, R, aq, S, ar, as, T, i, at, au, av, j, U, V, k int32
	var W, X, l, Y, Z, aa, n int32
	var aw, ax int64
	_, _, _ = ak, an, av
	o = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	x = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == o {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 13758
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 24961
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	J = d + 7248
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto s
	}
	K = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, d+94797, b)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aa = m.G1
	Fn11033(m, aa+13728, 161, aa+2830)
	a = m.M
	n = 0
f:
	m.G0 = b + 96
	return n
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 13758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 24961
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, i+94797, b+32)
	a = m.M
	goto c
a:
	ao = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < L {
		goto u
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = L + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = m.G5
	if 1073741823 < R {
		n = aq
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	ar = m.G5
	if S != 0 {
		n = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = m.G5
	n = as
	goto f
i:
	switch l2 + -2 {
	case 0:
		u = o
		goto n
	case 1:
		goto v
	default:
		goto p
	}
j:
	ac = m.G1
	ad = Fn11118(m, l3, l1+l2<<2, b+64, b+80, l2, p, ac+13758)
	a = m.M
	if ad < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		e = B
		goto w
	}
	ae = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < C {
		goto x
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = C + 1
x:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	e = D
w:
	if 1 < uint32(l2) {
		c = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ag == 0 {
		T = l2
		goto m
	}
	t = l2 + 1
	if t == 2 {
		c = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+t<<2)))
	if ah == 0 {
		T = t
		goto m
	}
	c = e
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	goto j
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if u != 0 {
		c = u
		goto a
	}
	ai = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < H {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = H + 1
D:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	c = I
	goto a
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	u = f
	goto n
q:
	J = d + 7675
	goto r
s:
	K = 2
	goto t
}
func Fn11201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, ab, b, x, p, q, y, r, z, s, A, ac, ad, B, ae, C int32
	var af, D, e, ag, t, ah, f, E, u, v, F, w, G, ai, H, aj int32
	var I, d, ak, J, K, al, am, an, c, ao, L, ap, g, N, O, h int32
	var P, Q, R, aq, S, ar, as, T, i, at, au, av, j, U, V, k int32
	var W, X, l, Y, Z, aa, n int32
	var aw, ax int64
	_, _, _ = ak, an, av
	o = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	x = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == o {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 47886
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 24961
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	J = d + 7248
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto s
	}
	K = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, d+94797, b)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aa = m.G1
	Fn11033(m, aa+47805, 555, aa+2830)
	a = m.M
	n = 0
f:
	m.G0 = b + 96
	return n
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 47886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 24961
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, i+94797, b+32)
	a = m.M
	goto c
a:
	ao = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < L {
		goto u
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = L + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = m.G5
	if 1073741823 < R {
		n = aq
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	ar = m.G5
	if S != 0 {
		n = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = m.G5
	n = as
	goto f
i:
	switch l2 + -2 {
	case 0:
		u = o
		goto n
	case 1:
		goto v
	default:
		goto p
	}
j:
	ac = m.G1
	ad = Fn11118(m, l3, l1+l2<<2, b+64, b+80, l2, p, ac+47886)
	a = m.M
	if ad < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		e = B
		goto w
	}
	ae = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < C {
		goto x
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = C + 1
x:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	e = D
w:
	if 1 < uint32(l2) {
		c = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ag == 0 {
		T = l2
		goto m
	}
	t = l2 + 1
	if t == 2 {
		c = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+t<<2)))
	if ah == 0 {
		T = t
		goto m
	}
	c = e
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	goto j
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if u != 0 {
		c = u
		goto a
	}
	ai = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < H {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = H + 1
D:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	c = I
	goto a
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	u = f
	goto n
q:
	J = d + 7675
	goto r
s:
	K = 2
	goto t
}
func Fn11203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, ab, b, x, p, q, y, r, z, s, A, ac, ad, B, ae, C int32
	var af, D, e, ag, t, ah, f, E, u, v, F, w, G, ai, H, aj int32
	var I, d, ak, J, K, al, am, an, c, ao, L, ap, g, N, O, h int32
	var P, Q, R, aq, S, ar, as, T, i, at, au, av, j, U, V, k int32
	var W, X, l, Y, Z, aa, n int32
	var aw, ax int64
	_, _, _ = ak, an, av
	o = 0
	ab = m.G0
	b = ab - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	x = m.G1
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	if l3 == o {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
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
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 13758
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 24961
	ak = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto q
	}
	J = d + 7248
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	if l2 < 2 {
		goto s
	}
	K = 3
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, d+94797, b)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	aa = m.G1
	Fn11033(m, aa+13675, 565, aa+2830)
	a = m.M
	n = 0
f:
	m.G0 = b + 96
	return n
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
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
m:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 13758
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 24961
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, i+94797, b+32)
	a = m.M
	goto c
a:
	ao = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < L {
		goto u
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = L + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = m.G5
	if 1073741823 < R {
		n = aq
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	ar = m.G5
	if S != 0 {
		n = ar
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	as = m.G5
	n = as
	goto f
i:
	switch l2 + -2 {
	case 0:
		u = o
		goto n
	case 1:
		goto v
	default:
		goto p
	}
j:
	ac = m.G1
	ad = Fn11118(m, l3, l1+l2<<2, b+64, b+80, l2, p, ac+13758)
	a = m.M
	if ad < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		e = B
		goto w
	}
	ae = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < C {
		goto x
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = C + 1
x:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	e = D
w:
	if 1 < uint32(l2) {
		c = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if ag == 0 {
		T = l2
		goto m
	}
	t = l2 + 1
	if t == 2 {
		c = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b+80+t<<2)))
	if ah == 0 {
		T = t
		goto m
	}
	c = e
	goto a
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	goto j
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if u != 0 {
		c = u
		goto a
	}
	ai = m.G5
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < H {
		goto D
	}
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = H + 1
D:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	c = I
	goto a
v:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	u = f
	goto n
q:
	J = d + 7675
	goto r
s:
	K = 2
	goto t
}
func Fn11929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G33
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G33
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G34
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G34
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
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
	R = m.G34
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
	W = m.G33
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
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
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
	Y = m.G38
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G38
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G38
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G38
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+95158, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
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
	ax = m.G38
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G38
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G38
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G38
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+95158, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G33
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G34
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn11939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, c, i, R, d, S, T, U, j, V, W, X, Y, k, l, Z int32
	var n, o, aa, p, ab, q, ac, r, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, e, ao, s, ap, t, u, v, aq, w, x, ar, as, y int32
	var at, z, A, au, av, B, aw, ax, C, D, ay, E, az, F, aA, G int32
	var aB, H, I, J, aC, K, aD, aE, aF, aG, f, aH, aI, L, aJ, b int32
	var aK, aL, N, O, g, aM, h, P float64
	_ = am
	Q = m.G0
	c = Q - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G33
	if i != R {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G33
	if d != S {
		goto l
	}
	aK = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	T = m.Env.PyFloat_FromDouble(m, base.F64_mul(aK, aL))
	a = m.M
	b = T
a:
	m.G0 = c + 16
	return b
d:
	P = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(P, float64(0)) != 0 {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L <= 1073741823 {
		goto n
	}
	b = l0
	goto a
k:
	an = m.G34
	if i != an {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = m.G34
	if e != ao {
		goto p
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(s) {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = ap * (1 - s&3)
	if t != 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto s
	}
	b = l0
	goto a
l:
	U = m.G34
	if d != U {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = base.F64_convert_i32_s(V * (1 - j&3))
	goto d
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if X&1 == 0 {
		goto e
	}
	Y = m.G33
	k = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto e
	}
	Z = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = Z
	goto a
u:
	N = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(N, float64(-1)) != 0 {
		h = N
		goto d
	}
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		h = float64(-1)
		goto d
	}
	b = 0
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o == 0 {
		goto b
	}
	aa = m.G38
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aa != p {
		b = p
		goto a
	}
	ab = m.G38
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < q {
		goto b
	}
	ac = m.G38
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = r
	if r != 0 {
		goto b
	}
	ad = m.G38
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 42
	if l2 == 0 {
		goto v
	}
	ae = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ae)
v:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ag
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, aj+95158, c)
	a = m.M
	b = 0
	goto a
f:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aI = m.Env.PyFloat_FromDouble(m, base.F64_mul(g, aM))
	a = m.M
	b = aI
	goto a
g:
	aH = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l1, f)
	a = m.M
	b = aH
	goto a
o:
	if l2 == 0 {
		goto w
	}
	aF = m.Env.PyNumber_InPlaceMultiply(m, l0, l1)
	a = m.M
	b = aF
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		goto c
	}
	ay = m.G38
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ay != E {
		b = E
		goto a
	}
	az = m.G38
	F = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < F {
		goto c
	}
	aA = m.G38
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = G
	if G != 0 {
		goto c
	}
	aB = m.G38
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if H == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if I == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(J) {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = aC * (1 - J&3)
	goto g
p:
	av = m.G33
	if e != av {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(B) {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = base.F64_convert_i32_s(aw * (1 - B&3))
	goto f
j:
	at = m.G34
	z = *(*int32)(unsafe.Add(a, uint32(at)+48))
	if z == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto h
	}
	au = m.T0[A].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = au
	goto a
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if as&1 == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y <= 1073741823 {
		goto z
	}
	b = l1
	goto a
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(v) {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = aq * (1 - v&3)
	if w != 0 {
		goto A
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= 1073741823 {
		goto B
	}
	b = l1
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
A:
	ar = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(w)*base.I64_extend_i32_s(t))
	a = m.M
	b = ar
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
	b = l1
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
	b = l1
	goto a
y:
	O = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(O, float64(-1)) != 0 {
		g = O
		goto f
	}
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		g = float64(-1)
		goto f
	}
	b = 0
	goto a
i:
	aE = m.G1
	Fn11930(m, l0, l1, aE+94713, l2)
	a = m.M
	b = 0
	goto a
x:
	K = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if K != -1 {
		f = K
		goto g
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		f = -1
		goto g
	}
	b = 0
	goto a
w:
	aG = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = aG
	goto a
m:
	aJ = m.Env.PyFloat_FromDouble(m, base.F64_mul(h, P))
	a = m.M
	b = aJ
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 1
	b = l0
	goto a
}
func Fn12001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 62499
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
	Fn11778(m, ab+62490, 352, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 62499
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
	d = Fn11932(m, c, g, 1)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+62490, 354, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+62499, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+62499, r)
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
func Fn12003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5912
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
	Fn11778(m, ab+5903, 365, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5912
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
	d = m.Env.PyNumber_InPlaceFloorDivide(m, c, g)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+5903, 367, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+5912, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+5912, r)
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
func Fn12004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 11009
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
	Fn11778(m, ab+11000, 370, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 11009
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
	d = m.Env.PyNumber_InPlaceLshift(m, c, g)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+11000, 372, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+11009, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+11009, r)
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
func Fn12005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 61594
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
	Fn11778(m, ab+61585, 375, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 61594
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
	d = m.Env.PyNumber_InPlaceRemainder(m, c, g)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+61585, 377, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+61594, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+61594, r)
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
func Fn12006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 45195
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
	Fn11778(m, ab+45186, 380, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 45195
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
	d = Fn11939(m, c, g, 1)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+45186, 382, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+45195, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+45195, r)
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
func Fn12007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 45162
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
	Fn11778(m, ab+45153, 385, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 45162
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
	d = m.Env.PyNumber_InPlaceMatrixMultiply(m, c, g)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+45153, 387, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+45162, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+45162, r)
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
func Fn12008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 33717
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
	Fn11778(m, ab+33708, 390, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 33717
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
	d = Fn11943(m, c, g, 1)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+33708, 392, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+33717, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+33717, r)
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
func Fn12010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10976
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
	Fn11778(m, ab+10967, 400, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 10976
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
	d = m.Env.PyNumber_InPlaceRshift(m, c, g)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+10967, 402, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+10976, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+10976, r)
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
func Fn12011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 66869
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
	Fn11778(m, ab+66860, 405, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 66869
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
	d = Fn11948(m, c, g, 1)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+66860, 407, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+66869, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+66869, r)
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
func Fn12012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5978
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
	Fn11778(m, ab+5969, 410, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 5978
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
	d = m.Env.PyNumber_InPlaceTrueDivide(m, c, g)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+5969, 412, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+5978, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+5978, r)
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
func Fn12013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 32017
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
	Fn11778(m, ab+32008, 415, ab+2537)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 32017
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
	d = Fn11951(m, c, g, 1)
	a = m.M
	if d != 0 {
		goto s
	}
	N = m.G1
	Fn11778(m, N+32008, 417, N+2537)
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
	ak = Fn11892(m, l3, B, b+56, u, b+72, l2, j, aj+32017, u)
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
	af = Fn11892(m, l3, B, b+56, r, b+72, l2, j, ae+32017, r)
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
