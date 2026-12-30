//go:build !arm64 && !amd64

package p132

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p131"
	"unsafe"
)

func Fn605(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, i, u, v, w, b, g, n, X, Y, Z, aa, ab, k, ac, ad int32
	var x, e, y, z, ae, af, ag, ah, ai, A, B, h, C, l, D, aj int32
	var E, o, F, ak, p, G, q, H, al, I, r, J, d, K, am, L int32
	var N, an, j, s, O, P, c, Q, R, t, S, T, U, V, f int32
	_ = ab
	W = m.G0
	i = W - 16
	m.G0 = i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u < 1 {
		goto h
	}
	v = l0 + 16
	w = 0
	b = w
	g = w
i:
	n = *(*int32)(unsafe.Add(a, uint32(v+g<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < Y {
		goto j
	}
	if b != 0 {
		goto k
	}
	c = 0
b:
	Q = g + 1
	if Q != u {
		b = c
		g = Q
		goto i
	}
	if c != 0 {
		goto l
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < R {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	f = l0
a:
	m.G0 = i + 16
	return f
f:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	f = U
	goto a
l:
	t = m.Env.PyList_AsTuple(m, c)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		f = t
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		f = t
		goto a
	}
	U = t
	V = c
	goto f
e:
	s = 0
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		f = s
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		f = s
		goto a
	}
	U = s
	V = j
	goto f
k:
	an = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= an {
		c = b
		goto b
	}
	j = b
	goto e
j:
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	ab = m.Env.PyObject_GetOptionalAttr(m, n, aa, i+4)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k != 0 {
		goto m
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto c
	}
	if b != 0 {
		goto n
	}
	c = 0
	goto b
o:
	if b != 0 {
		d = b
		goto d
	}
	h = m.Env.PyList_New(m, g)
	a = m.M
	if h != 0 {
		goto p
	}
	f = 0
	goto a
c:
	if b != 0 {
		j = b
		goto e
	}
	f = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l0
	x = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	e = Fn608(m, k, i+12, -2147483647, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if af&4 != 0 {
		goto o
	}
	ag = m.G1
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.Env.PyErr_SetString(m, ai, ag+65292)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
n:
	ad = m.Env.PyList_Append(m, b, n)
	a = m.M
	if 0 <= ad {
		c = b
		goto b
	}
	j = b
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = m.Env.PyList_SetSlice(m, d, K, K, e)
	a = m.M
	if am < 0 {
		j = d
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		c = d
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		c = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = d
	goto b
p:
	if g == 0 {
		d = h
		goto d
	}
	if g == 1 {
		H = 0
		goto q
	}
	C = 0
	l = C
	D = C
r:
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = l0 + l
	o = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int32)(unsafe.Add(a, uint32(aj+l))) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
s:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = *(*int32)(unsafe.Add(a, uint32(E+20)))
	*(*int32)(unsafe.Add(a, uint32(ak+l+4))) = p
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
t:
	q = D + 2
	if g&-2 != q {
		l = l + 8
		D = q
		goto r
	}
	if g&1 == 0 {
		d = h
		goto d
	}
	H = q
q:
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	I = H << 2
	r = *(*int32)(unsafe.Add(a, uint32(v+I)))
	*(*int32)(unsafe.Add(a, uint32(al+I))) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = J + 1
	d = h
	goto d
}
func Fn976(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, g, I, J, K, L, N, O, P, Q, s, e, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, t, h, ad, ae, af int32
	var ag, ah, ai, aj, ak, u, j, al, am, an, ao, ap, aq, ar, v, l int32
	var as, at, au, av, aw, ax, w, k, ay, az, aA, aB, aC, aD, aE, x int32
	var i, aF, aG, aH, aI, aJ, aK, aL, aM, y, d, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, z, f, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, A, n, a8, a9, ba, bb, bc, B, C, D, p, E, q, F int32
	var G, o int32
	var bd int64
	H = m.G0
	b = H - 96
	m.G0 = b
	r = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		o = r
		goto b
	}
	g = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	s = Fn997(m, b+44, b+48, O, P, Q, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = s
	if s == 0 {
		goto a
	}
	e = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ac
	t = Fn997(m, b+40, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	u = Fn997(m, b+36, b+48, ai, aj, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25]))) = u
	if u == 0 {
		goto a
	}
	j = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	v = Fn997(m, b+32, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))) = v
	if v == 0 {
		goto a
	}
	l = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	w = Fn997(m, b+28, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	x = Fn997(m, b+24, b+48, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[47])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	y = Fn997(m, b+20, b+48, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49]))) = y
	if y == 0 {
		goto a
	}
	d = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	z = Fn997(m, b+16, b+48, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))) = z
	if z == 0 {
		goto a
	}
	f = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	bd = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	A = Fn997(m, b+12, b+48, a5, a6, a7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	B = Fn997(m, b+8, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67]))) = B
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
	m.G0 = b + 96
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
func Fn2698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, af, b, ag, v, w, z, ah, ai, i, s, aj, ak, al, t, A int32
	var d, am, B, an, C, ao, u, ap, aq, ar, D, E, as, c, l, at int32
	var au, av, aw, F, G, H, j, I, ax, J, ay, K, az, aA, h, L int32
	var N, aB, x, aC, n, O, P, aD, aE, aF, Q, e, aG, R, aH, S int32
	var aI, aJ, k, T, U, V, W, X, Y, aK, aL, o, Z, p, q, aa int32
	var ab, f, g, ac, ad, ae, r int32
	var aM int64
	_, _ = al, ar
	y = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ag = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aM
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 52572
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 125320
	ap = m.G15
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, u+124861, b)
	a = m.M
a:
	ae = m.G1
	Fn2645(m, ae+52538, 60, ae+1518)
	a = m.M
	r = 0
c:
	m.G0 = b + 80
	return r
h:
	l = 0
	if c == l {
		p = l
		q = l
		goto d
	}
	at = m.G18
	if c == at {
		goto i
	}
	au = m.G17
	if c == au {
		goto i
	}
	av = m.G5
	if c != av {
		goto r
	}
i:
	aw = m.G18
	H = base.B2i32(c == aw)
s:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto t
	}
	if 1073741823 < j {
		goto j
	}
	I = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ax = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[70])))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	if K == 0 {
		goto u
	}
	az = m.T0[K].(func(*base.Module, int32, int32) int32)(m, d, J)
	a = m.M
	h = az
v:
	L = 0
	if h != 0 {
		goto w
	}
	p = L
	q = L
d:
	Fn2629(m, q)
	a = m.M
	Fn2629(m, p)
	a = m.M
	aa = m.G1
	Fn2645(m, aa+52538, 63, aa+1518)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		r = l
		goto c
	}
	f = ab
	g = l
b:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = g
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		r = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = g
	goto c
x:
	as = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	c = as
	goto h
y:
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
	am = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[69])))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if C == 0 {
		goto x
	}
	ao = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	c = ao
	goto h
f:
	if l2 != 1 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	d = t
	goto e
g:
	ah = m.G1
	ai = Fn2691(m, l3, l1+l2<<2, b+64, b+76, l2, v, ah+52572)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < 0 {
		goto y
	}
	if l2 != 0 {
		d = i
		goto e
	}
	if i != 0 {
		d = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 52572
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 125320
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, s+124861, b+32)
	a = m.M
	goto a
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto g
r:
	F = 0
	G = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if F <= G {
		H = G
		goto s
	}
	p = F
	q = c
	goto d
w:
	N = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	x = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[72])))
	aC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aB, x, aC)
	a = m.M
	if n == 0 {
		goto B
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < O {
		e = n
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = O + 1
	e = n
k:
	aG = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[73])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if S == 0 {
		goto C
	}
	aI = m.T0[S].(func(*base.Module, int32, int32) int32)(m, e, R)
	a = m.M
	k = aI
D:
	if k != 0 {
		goto E
	}
	p = e
	q = h
	goto d
t:
	if j <= 1073741823 {
		goto F
	}
	f = d
	g = c
	goto b
u:
	aA = m.Env.PyObject_GetAttr(m, d, J)
	a = m.M
	h = aA
	goto v
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = d
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = d
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = d
	g = c
	goto b
l:
	p = 0
	q = h
	goto d
B:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto G
	}
	aD = m.G22
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_GivenExceptionMatches(m, P, aE)
	a = m.M
	if aF == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	Q = Fn2647(m, x)
	a = m.M
	if Q == 0 {
		goto l
	}
	e = Q
	goto k
C:
	aJ = m.Env.PyObject_GetAttr(m, e, R)
	a = m.M
	k = aJ
	goto D
E:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < V {
		goto n
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	aK = m.G17
	aL = m.G18
	if h == k {
		goto H
	}
	o = aK
I:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		f = d
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = Z + 1
	f = d
	g = o
	goto b
H:
	o = aL
	goto I
}
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, C, al, k, D, r, E, s, F, t, am, an, u, G, v int32
	var H, l, ao, ap, aq, w, ar, as, I, x, y, J, at, K, L, z int32
	var e, f, au, av, aw, ax, N, h, c, A, O, B, ay, az, d, P int32
	var aA, aB, n, Q, R, S, T, U, V, W, X, Y, Z, aa, g, ab int32
	var ac, ad, ae, i, o, aC, aD, aE, p, af, ag, q, ah, ai, aj, j int32
	var aF int64
	_, _ = aq, aE
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	C = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	aF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	D = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 69039
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aj = m.G1
	Fn3457(m, aj+69026, 1232, aj+4472)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 69039
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	i = e + 2
	goto a
t:
	i = e + 3
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	O = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	B = O
u:
	ay = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	az = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[76])))
	if d == 0 {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
w:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[77])))
	n = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483646), d)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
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
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		g = W
		goto m
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	g = Y
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if h == 0 {
		j = g
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		j = g
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		j = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = g
	goto d
o:
	I = (2 - l2) & 3
	if I == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	J = I
y:
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at == 0 {
		i = x
		goto a
	}
	K = x + 1
	L = J + -1
	if L != 0 {
		x = K
		y = y + 4
		J = L
		goto y
	}
	z = K
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = z
	f = b + 56 + z<<2
z:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au == 0 {
		i = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if av != 0 {
		goto A
	}
	i = e + 1
	goto a
p:
	w = 0
	ar = m.G1
	as = Fn3584(m, l3, D, b+64, w, b+56, l2, k, ar+69039, w)
	a = m.M
	if as < w {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	am = m.G1
	an = Fn3584(m, l3, D, b+64, t, b+56, l2, k, am+69039, t)
	a = m.M
	if an < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	aw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aw == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ax == 0 {
		goto t
	}
	N = e + 4
	if N != 2 {
		e = N
		f = f + 16
		goto z
	}
	goto e
f:
	aa = m.G1
	Fn3457(m, aa+69026, 1237, aa+4472)
	a = m.M
	g = 0
	goto m
v:
	if 1073741823 < B {
		goto f
	}
	Z = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn4220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ak, b, al, t, u, z, am, an, f, n, ao, ap, aq, o, A int32
	var i, B, ar, v, as, j, C, p, at, au, av, D, E, F, aw, ax int32
	var ay, G, c, az, H, aA, I, aB, aC, d, q, J, aD, aE, w, x int32
	var K, L, N, O, g, k, P, Q, R, e, S, T, U, V, aF, W int32
	var aG, X, aH, aI, Y, r, Z, aa, ab, ac, ad, ae, af, ag, h, s int32
	var ah, ai, aj, l int32
	var aJ int64
	_, _ = aq, av
	y = 0
	ak = m.G0
	b = ak - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	al = m.G1
	aJ = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aJ
	if l3 == y {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 55680
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	at = m.G15
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, p+124861, b)
	a = m.M
b:
	aj = m.G1
	Fn4121(m, aj+55665, 206, aj+3506)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		l = h
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		l = h
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		l = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = h
	goto c
a:
	ag = m.G1
	Fn4121(m, ag+55665, 207, ag+3506)
	a = m.M
	h = 0
	goto d
e:
	az = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[81])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aA)+72))
	if I == 0 {
		goto q
	}
	aB = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = aB
r:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto s
	}
	if 1073741823 < q {
		goto j
	}
	J = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = m.G12
	if aD == aE {
		goto t
	}
	g = 0
	k = d
	P = b + 60
	Q = -2147483648
u:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = Fn4130(m, k, P, Q)
	a = m.M
	if g == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if e == 0 {
		goto a
	}
	aF = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[82])))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if X == 0 {
		goto v
	}
	aH = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, i, W, e)
	a = m.M
	Y = aH
w:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y < 0 {
		goto x
	}
	if 1073741823 < r {
		goto l
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto d
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
	goto d
y:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto z
	}
	aw = m.G22
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_GivenExceptionMatches(m, F, ax)
	a = m.M
	if ay == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
z:
	G = Fn4134(m, v)
	a = m.M
	if G == 0 {
		goto a
	}
	c = G
	goto e
A:
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
g:
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	as = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ar, v, as)
	a = m.M
	if j == 0 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		c = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	c = j
	goto e
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	i = o
	goto g
i:
	am = m.G1
	an = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, t, am+55680)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if an < 0 {
		goto A
	}
	if l2 != 0 {
		i = f
		goto g
	}
	if f != 0 {
		i = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 55680
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124861, b+32)
	a = m.M
	goto b
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
q:
	aC = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = aC
	goto r
m:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto a
s:
	if 1073741823 < q {
		goto a
	}
	ae = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto a
	}
	af = c
	goto m
t:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
E:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto n
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	g = x
	k = w
	P = b + 56
	Q = 1
	goto u
v:
	aI = m.Env.PyObject_SetAttr(m, i, W, e)
	a = m.M
	Y = aI
	goto w
x:
	if 1073741823 < r {
		goto a
	}
	ad = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad == 0 {
		af = e
		goto m
	}
	goto a
	goto a
}
func Fn4407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, au, b, av, A, B, F, aw, ax, g, w, ay, az, aA, x, G int32
	var r, aB, H, aC, I, aD, y, aE, aF, aG, J, K, aH, d, L, aI int32
	var aJ, N, aK, O, aL, aM, aN, aO, c, e, aP, aQ, P, Q, f, aR int32
	var R, C, aS, aT, D, S, aU, aV, aW, aX, T, U, n, V, W, X int32
	var aY, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, o, h, i int32
	var p, q, ak, s, t, u, al, am, j, k, l, an, ao, ap, aq, z int32
	var ar, as, at, v int32
	var aZ int64
	_, _ = aA, aG
	E = 0
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	av = m.G1
	aZ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == E {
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
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 67535
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 125320
	aE = m.G15
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, y+124861, b)
	a = m.M
a:
	at = m.G1
	Fn4121(m, at+67517, 1728, at+3506)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
j:
	L = 0
	if d != 0 {
		goto s
	}
	ad = 1729
t:
	ae = 0
	af = ad
u:
	ag = ae
	ah = 0
	ai = af
v:
	aj = 0
	o = aj
	h = ag
	i = ah
	p = ai
	q = aj
b:
	Fn4106(m, o)
	a = m.M
	Fn4106(m, q)
	a = m.M
	ak = m.G1
	Fn4121(m, ak+67517, p, ak+3506)
	a = m.M
	if d == 0 {
		j = h
		k = i
		l = L
		goto d
	}
	s = h
	t = i
	u = L
k:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		j = s
		k = t
		l = u
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		j = s
		k = t
		l = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = s
	k = t
	l = u
d:
	if j == 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		v = l
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		v = l
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		v = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = l
	goto c
w:
	aH = m.Env.PyObject_GetAttr(m, r, H)
	a = m.M
	d = aH
	goto j
x:
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
g:
	aB = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[83])))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aC)+72))
	if I == 0 {
		goto w
	}
	aD = m.T0[I].(func(*base.Module, int32, int32) int32)(m, r, H)
	a = m.M
	d = aD
	goto j
h:
	if l2 != 1 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	r = x
	goto g
i:
	aw = m.G1
	ax = Fn4214(m, l3, l1+l2<<2, b+64, b+76, l2, A, aw+67535)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ax < 0 {
		goto x
	}
	if l2 != 0 {
		r = g
		goto g
	}
	if g != 0 {
		r = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 67535
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125320
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, w+124861, b+32)
	a = m.M
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < F {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = F + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
s:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G14
	if aI != aJ {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if N <= aK>>1 {
		goto B
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = O
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+O<<2)))
	c = aM
l:
	if c != 0 {
		goto C
	}
	ad = 1730
	goto t
A:
	aO = Fn4335(m, d)
	a = m.M
	c = aO
	goto l
B:
	aN = Fn4334(m, d)
	a = m.M
	c = aN
	goto l
C:
	e = Fn4131(m, d, -1, 1)
	a = m.M
	if e == 0 {
		ae = c
		af = 1731
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = m.G13
	if aP != aQ {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		f = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
	f = c
m:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aR)+64))
	if R == 0 {
		goto E
	}
	C = 1732
	aS = m.G1
	aT = m.Env.Py_EnterRecursiveCall(m, aS+12782)
	a = m.M
	if aT == 0 {
		goto F
	}
	o = f
	h = c
	i = e
	p = C
	q = 0
	goto b
D:
	Q = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if Q != 0 {
		f = Q
		goto m
	}
	ag = c
	ah = e
	ai = 1732
	goto v
n:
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
	X = 0
	aY = Fn4378(m, d, -1, n)
	a = m.M
	if X <= aY {
		goto G
	}
	o = X
	h = c
	i = e
	p = 1732
	q = n
	goto b
E:
	T = 0
	U = m.Env.PyObject_Call(m, e, f, T)
	a = m.M
	if U != 0 {
		n = U
		goto n
	}
	o = f
	h = c
	i = e
	p = 1732
	q = T
	goto b
F:
	D = 0
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, e, f, D)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if S != 0 {
		n = S
		goto n
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU != 0 {
		o = f
		h = c
		i = e
		p = C
		q = D
		goto b
	}
	aV = m.G1
	aW = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+51519)
	a = m.M
	o = f
	h = c
	i = e
	p = C
	q = D
	goto b
G:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto p
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		s = c
		t = e
		u = aa
		goto k
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	s = c
	t = e
	u = ac
	goto k
}
func Fn5930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 114592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+114458, 448, ag+3818)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 114592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+56, b+72, l2, k, ao+114592)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+56, b+72, l2, k, aj+114592)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+114458, 448, X+3818)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 113703
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+113569, 449, ag+3818)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 113703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+56, b+72, l2, k, ao+113703)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+56, b+72, l2, k, aj+113703)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+113569, 449, X+3818)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 112734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+112604, 450, ag+3818)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 112734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+56, b+72, l2, k, ao+112734)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+56, b+72, l2, k, aj+112734)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+112604, 450, X+3818)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 112071
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+112020, 451, ag+3818)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 112071
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+56, b+72, l2, k, ao+112071)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+56, b+72, l2, k, aj+112071)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+112020, 451, X+3818)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 111528
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+111477, 452, ag+3818)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 111528
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+56, b+72, l2, k, ao+111528)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+56, b+72, l2, k, aj+111528)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+111477, 452, X+3818)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 110940
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+110889, 453, ag+3818)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 110940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+56, b+72, l2, k, ao+110940)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+56, b+72, l2, k, aj+110940)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+110889, 453, X+3818)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 110174
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+110123, 454, ag+3818)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 110174
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+56, b+72, l2, k, ao+110174)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+56, b+72, l2, k, aj+110174)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+110123, 454, X+3818)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 117435
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+117384, 455, ag+3818)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 117435
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+56, b+72, l2, k, ao+117435)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+56, b+72, l2, k, aj+117435)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+117384, 455, X+3818)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, k, A, r, B, s, C, aj, ak, t, D, u, E int32
	var l, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, L, av, y, aw, g, N, O, ax, ay int32
	var az, P, f, aA, aB, Q, R, S, T, U, V, W, X, h, Y, Z int32
	var n, aa, ab, i, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, j int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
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
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 111890
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+111839, 462, ag+3818)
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
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 111890
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+56, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	h = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		j = h
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		j = h
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = h
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 72 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		i = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 72 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		i = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	i = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+56, b+72, l2, k, ao+111890)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+56, b+72, l2, k, aj+111890)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+111839, 462, X+3818)
	a = m.M
	h = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 113231
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+113180, 471, ag+3818)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 113231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+64, b+56, l2, l, ao+113231)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+64, b+56, l2, l, aj+113231)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+113180, 471, X+3818)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 112355
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+112304, 472, ag+3818)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 112355
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+64, b+56, l2, l, ao+112355)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+64, b+56, l2, l, aj+112355)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+112304, 472, X+3818)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 111767
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+111716, 473, ag+3818)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 111767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+64, b+56, l2, l, ao+111767)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+64, b+56, l2, l, aj+111767)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+111716, 473, X+3818)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 111224
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+111173, 474, ag+3818)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 111224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+64, b+56, l2, l, ao+111224)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+64, b+56, l2, l, aj+111224)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+111173, 474, X+3818)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 110534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+110483, 475, ag+3818)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 110534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+64, b+56, l2, l, ao+110534)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+64, b+56, l2, l, aj+110534)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+110483, 475, X+3818)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 117191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+117140, 476, ag+3818)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 117191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+64, b+56, l2, l, ao+117191)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+64, b+56, l2, l, aj+117191)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+117140, 476, X+3818)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b, z, ai, l, A, r, B, s, C, aj, ak, t, D, u, E int32
	var n, al, am, an, ao, ap, F, v, w, G, aq, H, I, x, d, e int32
	var ar, as, at, au, J, c, K, g, L, av, y, aw, h, N, O, ax int32
	var ay, az, P, f, aA, aB, Q, R, S, T, U, V, W, X, i, Y int32
	var Z, aa, ab, j, o, aC, aD, aE, p, ac, ad, q, ae, af, ag, k int32
	var aF int64
	_, _ = an, aE
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aF = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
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
	A = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 116725
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn5700(m, ag+116674, 477, ag+3818)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 116725
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	L = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, av, y, aw)
	a = m.M
	if h == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < N {
		f = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	f = h
j:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, aB, b+64, int32(-2147483645), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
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
	if Q == 0 {
		goto f
	}
	i = Q
w:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g == 0 {
		k = i
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		k = i
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = i
	goto d
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if aq == 0 {
		j = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = x
	e = b + 56 + x<<2
z:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == 0 {
		j = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if as != 0 {
		goto A
	}
	j = d + 1
	goto a
p:
	ao = m.G1
	ap = Fn5903(m, l3, A, b+64, b+56, l2, l, ao+116725)
	a = m.M
	if ap < 0 {
		goto b
	}
	goto n
h:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aj = m.G1
	ak = Fn5903(m, l3, A, b+64, b+56, l2, l, aj+116725)
	a = m.M
	if ak < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto i
A:
	at = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if at == 0 {
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if au == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto e
f:
	X = m.G1
	Fn5700(m, X+116674, 477, X+3818)
	a = m.M
	i = 0
	goto w
o:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ax = m.G22
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, O, ay)
	a = m.M
	if az == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn5703(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto j
}
func Fn5962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 113171
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn5700(m, ac+113120, 484, ac+3818)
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 113171
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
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
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn5903(m, l3, z, b+56, b+72, l2, k, ak+113171)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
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
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn5903(m, l3, z, b+56, b+72, l2, k, af+113171)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn5700(m, T+113120, 484, T+3818)
	a = m.M
	h = 0
	goto v
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn5964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 111707
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn5700(m, ac+111656, 486, ac+3818)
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 111707
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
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
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn5903(m, l3, z, b+56, b+72, l2, k, ak+111707)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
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
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn5903(m, l3, z, b+56, b+72, l2, k, af+111707)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn5700(m, T+111656, 486, T+3818)
	a = m.M
	h = 0
	goto v
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 111164
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn5700(m, ac+111113, 487, ac+3818)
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 111164
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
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
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn5903(m, l3, z, b+56, b+72, l2, k, ak+111164)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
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
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn5903(m, l3, z, b+56, b+72, l2, k, af+111164)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn5700(m, T+111113, 487, T+3818)
	a = m.M
	h = 0
	goto v
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 117131
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn5700(m, ac+117080, 489, ac+3818)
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 117131
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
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
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn5903(m, l3, z, b+56, b+72, l2, k, ak+117131)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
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
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn5903(m, l3, z, b+56, b+72, l2, k, af+117131)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn5700(m, T+117080, 489, T+3818)
	a = m.M
	h = 0
	goto v
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn5968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 116665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn5700(m, ac+116614, 490, ac+3818)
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 116665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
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
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn5903(m, l3, z, b+56, b+72, l2, k, ak+116665)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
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
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn5903(m, l3, z, b+56, b+72, l2, k, af+116665)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn5700(m, T+116614, 490, T+3818)
	a = m.M
	h = 0
	goto v
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 115845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn5700(m, ac+115794, 491, ac+3818)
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 115845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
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
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn5903(m, l3, z, b+56, b+72, l2, k, ak+115845)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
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
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn5903(m, l3, z, b+56, b+72, l2, k, af+115845)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn5700(m, T+115794, 491, T+3818)
	a = m.M
	h = 0
	goto v
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn5970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 114903
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn5700(m, ac+114852, 492, ac+3818)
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 114903
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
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
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn5903(m, l3, z, b+56, b+72, l2, k, ak+114903)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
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
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn5903(m, l3, z, b+56, b+72, l2, k, af+114903)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn5700(m, T+114852, 492, T+3818)
	a = m.M
	h = 0
	goto v
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn5975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 111104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn5700(m, ac+111053, 503, ac+3818)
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 111104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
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
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn5903(m, l3, z, b+56, b+72, l2, k, ak+111104)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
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
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn5903(m, l3, z, b+56, b+72, l2, k, af+111104)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn5700(m, T+111053, 503, T+3818)
	a = m.M
	h = 0
	goto v
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn5983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, y, ae, k, z, r, A, s, B, af, ag, t, C, u, D int32
	var l, ah, ai, aj, ak, al, E, v, w, F, am, G, H, x, d, e int32
	var an, ao, ap, aq, I, f, c, n, ar, as, g, J, K, at, au, L int32
	var N, O, P, Q, R, S, T, h, U, V, W, X, i, o, av, aw int32
	var ax, p, Y, Z, q, aa, ab, ac, j int32
	var ay int64
	_, _ = aj, ax
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	ay = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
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
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto i
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 112175
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, l+124861, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ac = m.G1
	Fn5700(m, ac+112124, 515, ac+3818)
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
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 112175
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, o+124861, b+32)
	a = m.M
	goto b
s:
	i = d + 2
	goto a
t:
	i = d + 3
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
	if n == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 2
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, as, b+56, int32(-2147483646), int32(0))
	a = m.M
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
	if g == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	at = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	L = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto l
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if L == 0 {
		goto f
	}
	h = L
v:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto n
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if f == 0 {
		j = h
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		j = h
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = h
	goto d
o:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto w
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
x:
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am == 0 {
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
		goto e
	}
	d = x
	e = b + 72 + x<<2
y:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		i = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto z
	}
	i = d + 1
	goto a
p:
	ak = m.G1
	al = Fn5903(m, l3, z, b+56, b+72, l2, k, ak+112175)
	a = m.M
	if al < 0 {
		goto b
	}
	goto o
h:
	if l2 != 2 {
		goto r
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
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	af = m.G1
	ag = Fn5903(m, l3, z, b+56, b+72, l2, k, af+112175)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
z:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto t
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
f:
	T = m.G1
	Fn5700(m, T+112124, 515, T+3818)
	a = m.M
	h = 0
	goto v
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn6057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, t, ap, k, F, u, G, v, H, w, I, x, J, aq, ar int32
	var y, K, z, L, A, N, B, O, l, as, at, au, av, aw, P, Q int32
	var C, R, D, ax, S, T, E, c, d, ay, az, aA, aB, U, V, e int32
	var f, g, h, n, W, X, Y, Z, aa, ab, ac, ad, i, o, aC, aD int32
	var aE, p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, am, j int32
	var an, aF, aG int64
	_, _ = au, aE
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 84562
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124861, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	am = m.G1
	Fn5700(m, am+84511, 1341, am+3818)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 84562
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn6058(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = n
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto v
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto w
	}
	E = S
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + E<<2
	d = E
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	av = m.G1
	aw = Fn5903(m, l3, F, b+64, b+96, l2, k, av+84562)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aq = m.G1
	ar = Fn5903(m, l3, F, b+64, b+96, l2, k, aq+84562)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto x
	}
	goto b
	goto b
}
func Fn6078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aH, c, b, aI, aJ, aK, aL, aM, f, N, aN, aO, aP, p, aQ, aR int32
	var O, P, q, aS, Q, r, A, R, S, aT, g, B, e, aU, T, aV int32
	var C, U, D, V, W, E, F, X, i, G, Y, Z, aW, aX, aY, j int32
	var aa, ab, ac, ad, ae, af, k, ag, ah, s, ai, aj, ak, aZ, H, a0 int32
	var n, al, am, a1, a2, a3, an, d, a4, a5, ao, a6, a7, a8, a9, ba int32
	var I, J, ap, aq, ar, as, at, o, l, au, bb, bc, bd, av, aw, ax int32
	var ay, az, t, aA, aB, u, v, w, x, y, aC, aD, h, aE, aF, K int32
	var be, aG, z, L int32
	_, _ = aP, a8
	aH = m.G0
	c = aH - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aI {
	case 0:
		goto u
	case 1:
		goto v
	default:
		L = 0
	}
k:
	m.G0 = c + 32
	return L
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5713(m, l0)
	a = m.M
	L = z
	goto k
a:
	K = 0
	be = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if be == K {
		z = K
		goto b
	}
	aG = m.G1
	Fn6048(m)
	a = m.M
	Fn5700(m, aG+35888, 1813, aG+3818)
	a = m.M
	z = K
	goto b
c:
	if h == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		h = y
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		h = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = y
	goto c
f:
	if v == 0 {
		h = w
		goto c
	}
	x = v
	y = w
	goto l
d:
	v = u
	w = 0
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	if s == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	ak = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[86])))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, H, a0)
	a = m.M
	if n == 0 {
		goto w
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		d = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	d = n
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	if a5 != 0 {
		goto x
	}
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao + 45728
	a6 = m.G11
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, ao+62705, c+16)
	a = m.M
	v = k
	w = d
	goto f
e:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		z = ac
		goto b
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	z = ae
	goto b
p:
	Y = m.T0[G].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y != 0 {
		af = X
		k = i
		ag = Y
		ah = G
		goto m
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		j = i
		goto e
	}
	aW = m.G25
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = Fn5724(m, Z, aX)
	a = m.M
	if aY == 0 {
		u = i
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto e
h:
	aU = m.G14
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B != aU {
		goto y
	}
	if T <= g {
		j = e
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aV+g<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U < 1073741824 {
		W = U
		E = C
		goto q
	}
	F = C
r:
	af = g + 1
	k = e
	ag = F
	ah = 0
	goto m
v:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if l2 == A {
		v = r
		w = A
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S != 0 {
		X = R
		i = r
		G = S
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = R
	B = aT
	e = r
	goto h
u:
	aJ = m.G5
	if l2 == aJ {
		goto z
	}
	if l2 == 0 {
		goto a
	}
	aK = m.G1
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+36591)
	a = m.M
	goto a
z:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = N + 117444
		aN = m.G41
		aO = *(*int32)(unsafe.Add(a, uint32(aN)))
		aP = m.Env.PyErr_Format(m, aO, N+9038, c)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = m.G14
	if p == aQ {
		goto A
	}
	aR = m.G13
	if p != aR {
		goto B
	}
A:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = O
		B = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	g = O
	B = p
	e = f
	goto h
B:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if Q != 0 {
		X = -1
		i = q
		G = Q
		goto p
	}
	x = q
	y = 0
	goto l
q:
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
	F = E
	goto r
y:
	if T <= g {
		j = e
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		F = D
		goto r
	}
	W = V
	E = D
	goto q
w:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto C
	}
	a1 = m.G22
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, am, a2)
	a = m.M
	if a3 == 0 {
		u = k
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	an = Fn5703(m, H)
	a = m.M
	if an == 0 {
		u = k
		goto d
	}
	d = an
	goto n
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G12
	if a9 == ba {
		goto D
	}
	at = c + 24
	o = d
	l = 0
	au = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	bb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	av = Fn5687(m, o, at, au)
	a = m.M
	if l == 0 {
		goto i
	}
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
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if av == 0 {
		u = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = af
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = av
	goto k
D:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
F:
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
G:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	at = c + 20
	o = I
	l = J
	au = 3
	goto E
}
func Fn6352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, ad, ae, b, r, c, af, s, ag, t, ah, ai, g, e, aj, ak int32
	var al, u, v, am, w, an, x, ao, ap, h, aq, ar, as, y, z, at int32
	var A, au, B, av, aw, i, ax, ay, az, C, D, aA, E, aB, F, aC int32
	var aD, j, aE, aF, aG, G, H, aH, I, aI, J, aJ, aK, k, aL, aM int32
	var aN, K, L, aO, N, aP, O, aQ, aR, l, aS, aT, aU, P, Q, aV int32
	var R, aW, S, aX, aY, n, aZ, a0, a1, T, U, V, o, d, f, W int32
	var X, Y, Z, aa, q, ab, ac int32
	p = 0
	ad = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[100])))
	b = Fn6234(m, ae, p, p, p, p)
	a = m.M
	if b == 0 {
		r = m.G1
		Fn6245(m, r+45625, 161, r+3732)
		a = m.M
		return 0
	}
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto m
	}
	af = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[101])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if t == 0 {
		goto n
	}
	ah = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	g = ah
o:
	e = 164
	if g == 0 {
		o = e
		goto b
	}
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[102])))
	al = m.Env.PyDict_SetItem(m, c, g, ak)
	a = m.M
	if al < 0 {
		d = g
		f = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	am = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[103])))
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if x == 0 {
		goto p
	}
	ao = m.T0[x].(func(*base.Module, int32, int32) int32)(m, b, w)
	a = m.M
	h = ao
q:
	if h != 0 {
		goto r
	}
	o = 165
b:
	d = 0
	f = o
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if d == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	aa = m.G1
	Fn6245(m, aa+45625, f, aa+3732)
	a = m.M
s:
	q = 0
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ab {
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	if ac != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	return q
m:
	V = m.G1
	Fn6245(m, V+45625, 164, V+3732)
	a = m.M
	goto s
n:
	ai = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	g = ai
	goto o
p:
	ap = m.Env.PyObject_GetAttr(m, b, w)
	a = m.M
	h = ap
	goto q
r:
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[104])))
	as = m.Env.PyDict_SetItem(m, c, h, ar)
	a = m.M
	if as < 0 {
		d = h
		f = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto h
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	at = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[105])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if B == 0 {
		goto t
	}
	av = m.T0[B].(func(*base.Module, int32, int32) int32)(m, b, A)
	a = m.M
	i = av
u:
	if i != 0 {
		goto v
	}
	o = 166
	goto b
t:
	aw = m.Env.PyObject_GetAttr(m, b, A)
	a = m.M
	i = aw
	goto u
v:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[106])))
	az = m.Env.PyDict_SetItem(m, c, i, ay)
	a = m.M
	if az < 0 {
		d = i
		f = e
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	aA = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[107])))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if F == 0 {
		goto w
	}
	aC = m.T0[F].(func(*base.Module, int32, int32) int32)(m, b, E)
	a = m.M
	j = aC
x:
	if j != 0 {
		goto y
	}
	o = 167
	goto b
w:
	aD = m.Env.PyObject_GetAttr(m, b, E)
	a = m.M
	j = aD
	goto x
y:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[108])))
	aG = m.Env.PyDict_SetItem(m, c, j, aF)
	a = m.M
	if aG < 0 {
		d = j
		f = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aH = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[109])))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if J == 0 {
		goto z
	}
	aJ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, b, I)
	a = m.M
	k = aJ
A:
	if k != 0 {
		goto B
	}
	o = 168
	goto b
z:
	aK = m.Env.PyObject_GetAttr(m, b, I)
	a = m.M
	k = aK
	goto A
B:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[110])))
	aN = m.Env.PyDict_SetItem(m, c, k, aM)
	a = m.M
	if aN < 0 {
		d = k
		f = e
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto k
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aO = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[111])))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if O == 0 {
		goto C
	}
	aQ = m.T0[O].(func(*base.Module, int32, int32) int32)(m, b, N)
	a = m.M
	l = aQ
D:
	if l != 0 {
		goto E
	}
	o = 169
	goto b
C:
	aR = m.Env.PyObject_GetAttr(m, b, N)
	a = m.M
	l = aR
	goto D
E:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[112])))
	aU = m.Env.PyDict_SetItem(m, c, l, aT)
	a = m.M
	if aU < 0 {
		d = l
		f = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto l
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aV = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[113])))
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if S == 0 {
		goto F
	}
	aX = m.T0[S].(func(*base.Module, int32, int32) int32)(m, b, R)
	a = m.M
	n = aX
G:
	if n != 0 {
		goto H
	}
	o = 170
	goto b
F:
	aY = m.Env.PyObject_GetAttr(m, b, R)
	a = m.M
	n = aY
	goto G
H:
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[114])))
	a1 = m.Env.PyDict_SetItem(m, c, n, a0)
	a = m.M
	if a1 < 0 {
		d = n
		f = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		q = c
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		q = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	q = c
	goto d
}
func Fn6680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, y, at, e, z, f, A, B, C, au, t, av, i, D, n int32
	var aw, ax, ay, E, F, az, aA, aB, G, c, aC, aD, u, v, H, I int32
	var J, K, g, j, L, N, O, o, P, Q, R, S, T, U, p, V int32
	var aE, aF, aG, W, aH, d, aI, aJ, w, x, X, Y, Z, aa, h, k int32
	var ab, ac, ad, q, ae, af, ag, ah, ai, aj, ak, al, am, r, an, l int32
	var ao, ap, aq, ar, s int32
	_, _ = ay, aG
	as = m.G0
	b = as - 48
	m.G0 = b
	if l3 == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto h
	}
	if y == 0 {
		goto g
	}
	at = m.G1
	Fn6681(m, at+10396, l3)
	a = m.M
h:
	E = m.G1
	Fn6546(m, E+10334, 226, E+2985)
	a = m.M
	s = 0
b:
	m.G0 = b + 48
	return s
c:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		s = l
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		s = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = l
	goto b
a:
	an = m.G1
	Fn6546(m, an+10334, r, an+2985)
	a = m.M
	l = 0
	goto c
d:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = m.G12
	if aC == aD {
		goto q
	}
	g = 0
	j = c
	L = b + 40
	N = -2147483646
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	O = 0
	o = Fn6537(m, j, L, N, O)
	a = m.M
	if g == O {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto j
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if o != 0 {
		goto s
	}
	r = 231
	goto a
t:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto k
	}
	az = m.G22
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, F, aA)
	a = m.M
	if aB != 0 {
		goto u
	}
	r = 231
	goto a
g:
	if l2 != 2 {
		goto v
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
w:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
x:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[115])))
	t = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[116])))
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, au, t, av)
	a = m.M
	if i == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = D + 1
	c = i
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n + 10396
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124861, b+16)
	a = m.M
	goto h
k:
	G = Fn6549(m, t)
	a = m.M
	if G != 0 {
		c = G
		goto d
	}
	r = 231
	goto a
u:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
q:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
y:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
z:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	g = v
	j = u
	L = b + 36
	N = 3
	goto r
s:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if p != 0 {
		goto A
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 10309
	aE = m.G11
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, V+62705, b)
	a = m.M
B:
	r = 232
	goto a
A:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		d = p
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	d = aH
C:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = m.G12
	if aI == aJ {
		goto D
	}
	h = 0
	k = d
	ab = b + 40
	ac = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	ad = 0
	q = Fn6537(m, k, ab, ac, ad)
	a = m.M
	if h == ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if q == 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto o
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		l = ak
		goto c
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	l = am
	goto c
D:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
F:
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Y {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Y + 1
G:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	h = x
	k = w
	ab = b + 36
	ac = 3
	goto E
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ak, b, E, j, F, r, G, s, H, t, I, u, al, am, v int32
	var J, w, K, x, L, k, an, ao, ap, y, aq, ar, N, O, z, A int32
	var as, B, C, c, d, at, au, av, aw, P, ax, Q, e, f, ay, R int32
	var az, aA, S, T, U, V, W, g, X, Y, l, Z, aa, ab, ac, h int32
	var n, aB, aC, aD, o, ad, ae, p, af, ag, q, ah, ai, aj, i int32
	var aE, aF int64
	_, _ = ap, aD
	D = 0
	ak = m.G0
	b = ak - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	aE = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aF
	if l3 == D {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 105548
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aj = m.G1
	Fn6546(m, aj+105482, 723, aj+2985)
	a = m.M
	i = 0
d:
	m.G0 = b + 96
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 105548
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+124861, b+32)
	a = m.M
	goto b
r:
	h = d + 2
	goto a
s:
	h = d + 3
	goto a
t:
	h = l2 + A
	goto a
e:
	ax = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[119])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	if R == 0 {
		goto u
	}
	az = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, f, Q, e)
	a = m.M
	S = az
v:
	if -1 < S {
		goto w
	}
	T = m.G1
	Fn6546(m, T+105482, 724, T+2985)
	a = m.M
	g = 0
l:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto h
	}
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
	if e == 0 {
		i = g
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		i = g
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto x
	}
	z = b + 80 + l2<<2
	A = 0
y:
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if as == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto y
	}
	C = l2 + B
x:
	if uint32(l2) < 3 {
		goto e
	}
	c = b + 80 + C<<2
	d = C
z:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at == 0 {
		h = d
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if au != 0 {
		goto A
	}
	h = d + 1
	goto a
o:
	y = 0
	aq = m.G1
	ar = Fn6648(m, l3, F, b+64, y, b+80, l2, j, aq+105548, y)
	a = m.M
	if ar < y {
		goto b
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	al = m.G1
	am = Fn6648(m, l3, F, b+64, u, b+80, l2, j, al+105548, u)
	a = m.M
	if am < u {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
A:
	av = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if av == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aw == 0 {
		goto s
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto z
	}
	goto e
u:
	aA = m.Env.PyObject_SetAttr(m, f, Q, e)
	a = m.M
	S = aA
	goto v
w:
	U = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
		g = U
		goto l
	}
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(W))) = V + 1
	g = W
	goto l
}
func Fn6868(m *base.Module) int32 {
	a := m.M
	var O, b, t, c, k, P, Q, R, S, T, u, h, U, V, W, X int32
	var Y, Z, v, d, aa, ab, ac, ad, ae, af, ag, ah, ai, w, f, aj int32
	var ak, al, am, an, ao, ap, x, l, aq, ar, as, at, au, y, e, av int32
	var z, aw, ax, ay, az, aA, aB, A, n, aC, aD, aE, aF, aG, B, i int32
	var aH, aI, aJ, aK, aL, aM, C, g, aN, aO, D, aP, aQ, aR, aS, E int32
	var o, aT, aU, aV, aW, aX, F, p, aY, aZ, a0, a1, a2, G, j, a3 int32
	var a4, a5, a6, a7, a8, H, I, J, r, K, s, L, N, q int32
	var a9 int64
	O = m.G0
	b = O - 80
	m.G0 = b
	t = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = t
		goto b
	}
	k = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	u = Fn6886(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[129])))
	v = Fn6886(m, b+40, b+48, X, Y, Z, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130]))) = v
	if v == 0 {
		goto a
	}
	d = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	w = Fn6886(m, b+36, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139]))) = w
	if w == 0 {
		goto a
	}
	f = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	x = Fn6886(m, b+32, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	y = Fn6886(m, b+28, b+48, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	a9 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = base.I64_rotl(a9, int64(32))
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	A = Fn6886(m, b+24, b+48, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	B = Fn6886(m, b+20, b+48, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157]))) = B
	if B == 0 {
		goto a
	}
	i = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	C = Fn6886(m, b+16, b+48, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))) = C
	if C == 0 {
		goto a
	}
	g = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	E = Fn6886(m, b+12, b+48, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167]))) = E
	if E == 0 {
		goto a
	}
	o = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[170])))
	F = Fn6886(m, b+8, b+48, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171]))) = F
	if F == 0 {
		goto a
	}
	p = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[173])))
	G = Fn6886(m, b+4, b+48, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	H = Fn6886(m, b, b+48, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180]))) = H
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
	r = 0
	if J == r {
		N = r
		goto c
	}
	q = r
b:
	m.G0 = b + 80
	return q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = N
	goto b
a:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		q = t
		goto b
	}
	s = -1
	L = K + s
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		q = s
		goto b
	}
	N = s
	goto c
}
func Fn7230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, t, ap, k, F, u, G, v, H, w, I, x, J, aq, ar int32
	var y, K, z, L, A, N, B, O, l, as, at, au, av, aw, P, Q int32
	var C, R, D, ax, S, T, E, c, d, ay, az, aA, aB, U, V, e int32
	var f, g, h, n, W, X, Y, Z, aa, ab, ac, ad, i, o, aC, aD int32
	var aE, p, ae, af, q, ag, ah, r, ai, aj, s, ak, al, am, j int32
	var an, aF, aG int64
	_, _ = au, aE
	ao = m.G0
	b = ao - 112
	m.G0 = b
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	t = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	aF = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto c
	}
	if k == 0 {
		goto l
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 18382
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	as = m.G15
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_Format(m, at, l+124861, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto g
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	am = m.G1
	Fn7181(m, am+18352, 87, am+3466)
	a = m.M
	j = 0
e:
	m.G0 = b + 112
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 18382
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	aC = m.G15
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+124861, b+32)
	a = m.M
	goto c
t:
	i = d + 2
	goto a
u:
	i = d + 3
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = Fn7231(m, e, f, g, h)
	a = m.M
	if e == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto k
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if h == 0 {
		j = n
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		j = n
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		j = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = n
	goto e
p:
	P = 0
	Q = (P - l2) & 3
	if Q == P {
		E = l2
		goto v
	}
	C = b + 96 + l2<<2
	R = Q
	D = l2
w:
	ax = *(*int32)(unsafe.Add(a, uint32(C)))
	if ax == 0 {
		i = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		C = C + 4
		R = T
		D = S
		goto w
	}
	E = S
v:
	if uint32(l2+-1) < 3 {
		goto b
	}
	c = b + 96 + E<<2
	d = E
x:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		i = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if az != 0 {
		goto y
	}
	i = d + 1
	goto a
q:
	av = m.G1
	aw = Fn7221(m, l3, F, b+64, b+96, l2, k, av+18382)
	a = m.M
	if aw < 0 {
		goto c
	}
	goto p
l:
	if l2 != 4 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	aq = m.G1
	ar = Fn7221(m, l3, F, b+64, b+96, l2, k, aq+18382)
	a = m.M
	if ar < 0 {
		goto c
	}
	if 3 < uint32(l2) {
		goto b
	}
	goto p
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
y:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aA == 0 {
		goto t
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aB == 0 {
		goto u
	}
	U = 4
	V = d + U
	if V != U {
		c = c + 16
		d = V
		goto x
	}
	goto b
	goto b
}
func Fn8316(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, c, cc, d, cd, ce, e int32
	var f, g int32
	b = m.Env.X_PyDict_NewPresized(m, int32(34))
	a = m.M
	if b == 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	w = m.Env.PyDict_SetItem(m, b, t, v)
	a = m.M
	if w < 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[187])))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	B = m.Env.PyDict_SetItem(m, b, y, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[188])))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	G = m.Env.PyDict_SetItem(m, b, D, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[189])))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+28))
	L = m.Env.PyDict_SetItem(m, b, I, K)
	a = m.M
	if L < 0 {
		goto a
	}
	N = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[190])))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+32))
	R = m.Env.PyDict_SetItem(m, b, O, Q)
	a = m.M
	if R < 0 {
		goto a
	}
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.Env.PyDict_SetItem(m, b, T, V)
	a = m.M
	if W < 0 {
		goto a
	}
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[192])))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	ab = m.Env.PyDict_SetItem(m, b, Y, aa)
	a = m.M
	if ab < 0 {
		goto a
	}
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[193])))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+44))
	ag = m.Env.PyDict_SetItem(m, b, ad, af)
	a = m.M
	if ag < 0 {
		goto a
	}
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[194])))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+48))
	al = m.Env.PyDict_SetItem(m, b, ai, ak)
	a = m.M
	if al < 0 {
		goto a
	}
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[195])))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+52))
	aq = m.Env.PyDict_SetItem(m, b, an, ap)
	a = m.M
	if aq < 0 {
		goto a
	}
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[196])))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	au = *(*int32)(unsafe.Add(a, uint32(at)+56))
	av = m.Env.PyDict_SetItem(m, b, as, au)
	a = m.M
	if av < 0 {
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[197])))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+60))
	aA = m.Env.PyDict_SetItem(m, b, ax, az)
	a = m.M
	if aA < 0 {
		goto a
	}
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[198])))
	aD = m.G52
	aE = m.Env.PyDict_SetItem(m, b, aC, aD)
	a = m.M
	if aE < 0 {
		goto a
	}
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[199])))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+64))
	aJ = m.Env.PyDict_SetItem(m, b, aG, aI)
	a = m.M
	if aJ < 0 {
		goto a
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[200])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+68))
	aO = m.Env.PyDict_SetItem(m, b, aL, aN)
	a = m.M
	if aO < 0 {
		goto a
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[201])))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	aT = m.Env.PyDict_SetItem(m, b, aQ, aS)
	a = m.M
	if aT < 0 {
		goto a
	}
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[202])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+76))
	aY = m.Env.PyDict_SetItem(m, b, aV, aX)
	a = m.M
	if aY < 0 {
		goto a
	}
	aZ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[203])))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+80))
	a3 = m.Env.PyDict_SetItem(m, b, a0, a2)
	a = m.M
	if a3 < 0 {
		goto a
	}
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[204])))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+84))
	a8 = m.Env.PyDict_SetItem(m, b, a5, a7)
	a = m.M
	if a8 < 0 {
		goto a
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[205])))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+88))
	bd = m.Env.PyDict_SetItem(m, b, ba, bc)
	a = m.M
	if bd < 0 {
		goto a
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[206])))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+92))
	bi = m.Env.PyDict_SetItem(m, b, bf, bh)
	a = m.M
	if bi < 0 {
		goto a
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[207])))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+96))
	bn = m.Env.PyDict_SetItem(m, b, bk, bm)
	a = m.M
	if bn < 0 {
		goto a
	}
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[208])))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+100))
	bs = m.Env.PyDict_SetItem(m, b, bp, br)
	a = m.M
	if bs < 0 {
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[209])))
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+104))
	bx = m.Env.PyDict_SetItem(m, b, bu, bw)
	a = m.M
	if bx < 0 {
		goto a
	}
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[210])))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+108))
	bC = m.Env.PyDict_SetItem(m, b, bz, bB)
	a = m.M
	if bC < 0 {
		goto a
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[211])))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+112))
	bH = m.Env.PyDict_SetItem(m, b, bE, bG)
	a = m.M
	if bH < 0 {
		goto a
	}
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[212])))
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+116))
	bM = m.Env.PyDict_SetItem(m, b, bJ, bL)
	a = m.M
	if bM < 0 {
		goto a
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[213])))
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+120))
	bR = m.Env.PyDict_SetItem(m, b, bO, bQ)
	a = m.M
	if bR < 0 {
		goto a
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[214])))
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+124))
	bW = m.Env.PyDict_SetItem(m, b, bT, bV)
	a = m.M
	if bW < 0 {
		goto a
	}
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[215])))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+128))
	b1 = m.Env.PyDict_SetItem(m, b, bY, b0)
	a = m.M
	if b1 < 0 {
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[216])))
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+132))
	b6 = m.Env.PyDict_SetItem(m, b, b3, b5)
	a = m.M
	if b6 < 0 {
		goto a
	}
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[217])))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+136))
	cb = m.Env.PyDict_SetItem(m, b, b8, ca)
	a = m.M
	if cb < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	cc = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d {
		goto c
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ce
	return c
b:
	g = m.G1
	Fn8325(m, g+95069, 1162, g+2515)
	a = m.M
	return 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn9018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, b, z, aj, i, A, r, B, s, C, ak, al, t, D, u, E int32
	var j, am, an, ao, ap, aq, F, v, w, G, ar, H, I, x, d, e int32
	var as, at, au, av, J, c, K, L, aw, y, ax, g, N, O, ay, az int32
	var aA, P, f, Q, aB, aC, R, S, T, U, V, W, X, Y, k, l int32
	var Z, aa, ab, ac, h, n, aD, aE, aF, o, ad, ae, p, af, ag, ah int32
	var q int32
	var aG int64
	_, _ = ao, aF
	ai = m.G0
	b = ai - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	z = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	aG = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	A = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 58580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, j+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < af {
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ah = m.G1
	Fn8765(m, ah+58540, 1377, ah+3787)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 58580
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+124861, b+32)
	a = m.M
	goto b
s:
	h = d + 2
	goto a
t:
	h = d + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
u:
	L = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[220])))
	y = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[221])))
	ax = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aw, y, ax)
	a = m.M
	if g == 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		f = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = N + 1
	f = g
k:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	Q = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	R = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483645), int32(0))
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
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if R == 0 {
		goto e
	}
	k = R
w:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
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
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		q = k
		goto g
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		q = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = k
	goto g
n:
	F = (2 - l2) & 3
	if F == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	G = F
y:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if ar == 0 {
		h = v
		goto a
	}
	H = v + 1
	I = G + -1
	if I != 0 {
		v = H
		w = w + 4
		G = I
		goto y
	}
	x = H
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = x
	e = b + 56 + x<<2
z:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as == 0 {
		h = d
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if at != 0 {
		goto A
	}
	h = d + 1
	goto a
p:
	ap = m.G1
	aq = Fn8903(m, l3, A, b+64, b+56, l2, i, ap+58580)
	a = m.M
	if aq < 0 {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	ak = m.G1
	al = Fn8903(m, l3, A, b+64, b+56, l2, i, ak+58580)
	a = m.M
	if al < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto n
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	au = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if au == 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if av == 0 {
		goto t
	}
	J = d + 4
	if J != 2 {
		d = J
		e = e + 16
		goto z
	}
	goto d
e:
	Y = m.G1
	Fn8765(m, Y+58540, 1390, Y+3787)
	a = m.M
	k = 0
	goto w
o:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto e
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
v:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto F
	}
	ay = m.G22
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_GivenExceptionMatches(m, O, az)
	a = m.M
	if aA == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	P = Fn8768(m, y)
	a = m.M
	if P == 0 {
		goto o
	}
	f = P
	goto k
}
func Fn10202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, b, z, al, l, A, s, B, t, C, am, an, u, D, v, E int32
	var n, ao, ap, aq, ar, as, F, w, x, G, at, H, I, y, e, f int32
	var au, av, aw, ax, J, ay, K, g, d, az, L, aA, aB, N, O, o int32
	var P, c, aC, aD, aE, aF, Q, aG, R, aH, aI, S, T, U, V, W int32
	var X, Y, Z, i, aa, h, ab, ac, ad, ae, j, p, aJ, aK, aL, q int32
	var af, ag, r, ah, ai, aj, k int32
	var aM int64
	_, _ = aq, aL
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	z = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	aM = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aM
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
	A = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124861, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aj = m.G1
	Fn10060(m, aj+91821, 162, aj+1596)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 27635
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+124861, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	ay = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[226])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(az)+76))
	if L == 0 {
		goto t
	}
	aA = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, d, K, g)
	a = m.M
	N = aA
u:
	O = 0
	if O <= N {
		goto v
	}
	i = 163
f:
	aa = m.G1
	Fn10060(m, aa+91821, i, aa+1596)
	a = m.M
	h = O
j:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto k
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if g == 0 {
		k = h
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		k = h
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = h
	goto d
l:
	F = (2 - l2) & 3
	if F == 0 {
		y = l2
		goto w
	}
	w = l2
	x = b + 72 + l2<<2
	G = F
x:
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if at == 0 {
		j = w
		goto a
	}
	H = w + 1
	I = G + -1
	if I != 0 {
		w = H
		x = x + 4
		G = I
		goto x
	}
	y = H
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = y
	f = b + 72 + y<<2
y:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if au == 0 {
		j = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if av != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	ar = m.G1
	as = Fn10181(m, l3, A, b+56, b+72, l2, l, ar+94045)
	a = m.M
	if as < 0 {
		goto b
	}
	goto l
h:
	if l2 != 2 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	am = m.G1
	an = Fn10181(m, l3, A, b+56, b+72, l2, l, am+94045)
	a = m.M
	if an < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto l
p:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto i
z:
	aw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aw == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ax == 0 {
		goto s
	}
	J = e + 4
	if J != 2 {
		e = J
		f = f + 16
		goto y
	}
	goto e
t:
	aB = m.Env.PyObject_SetAttr(m, d, K, g)
	a = m.M
	N = aB
	goto u
v:
	o = 164
	P = 0
	c = m.Env.PySet_New(m, P)
	a = m.M
	if c == P {
		i = o
		goto f
	}
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[227])))
	aE = m.Env.PySet_Add(m, c, aD)
	a = m.M
	if aE < 0 {
		goto m
	}
	aF = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[228])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if R == 0 {
		goto E
	}
	aH = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, d, Q, c)
	a = m.M
	S = aH
F:
	if S < 0 {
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
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto j
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto j
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		i = o
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		i = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = o
	goto f
E:
	aI = m.Env.PyObject_SetAttr(m, d, Q, c)
	a = m.M
	S = aI
	goto F
}
func Fn10423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, b, B, ak, i, C, r, D, s, E, al, am, t, F, u, G int32
	var j, an, ao, ap, aq, ar, H, v, w, I, as, J, K, x, e, f int32
	var at, au, av, aw, L, c, y, N, z, A, ax, ay, d, O, az, aA int32
	var k, P, Q, R, S, T, U, V, W, X, Y, Z, g, l, aa, ab int32
	var ac, ad, h, n, aB, aC, aD, o, ae, af, p, ag, ah, ai, q int32
	var aE int64
	_, _ = ap, aD
	aj = m.G0
	b = aj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	B = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	aE = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aE
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	C = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 106403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ai = m.G1
	Fn10282(m, ai+106379, 82, ai+2765)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 106403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, n+124861, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		z = y
		goto u
	}
	N = y + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	z = N
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	d = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	if d == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = O + 1
w:
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[234])))
	k = m.Env.PyObject_VectorcallMethod(m, aA, b+64, int32(-2147483647), d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto k
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		g = V
		goto n
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	g = X
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		q = g
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	H = (2 - l2) & 3
	if H == 0 {
		x = l2
		goto x
	}
	v = l2
	w = b + 56 + l2<<2
	I = H
y:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if as == 0 {
		h = v
		goto a
	}
	J = v + 1
	K = I + -1
	if K != 0 {
		v = J
		w = w + 4
		I = K
		goto y
	}
	x = J
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = x
	f = b + 56 + x<<2
z:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if at == 0 {
		h = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if au != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	aq = m.G1
	ar = Fn10416(m, l3, C, b+64, b+56, l2, i, aq+106403)
	a = m.M
	if ar < 0 {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	al = m.G1
	am = Fn10416(m, l3, C, b+64, b+56, l2, i, al+106403)
	a = m.M
	if am < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < D {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = D + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	av = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if av == 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aw == 0 {
		goto t
	}
	L = e + 4
	if L != 2 {
		e = L
		f = f + 16
		goto z
	}
	goto d
e:
	Z = m.G1
	Fn10282(m, Z+106379, 84, Z+2765)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < z {
		goto e
	}
	Y = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
func Fn11176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ah, b, E, j, F, r, G, s, H, t, I, u, ai, aj, v int32
	var J, w, K, x, L, k, ak, al, am, y, an, ao, N, O, z, A int32
	var ap, B, C, d, e, aq, ar, as, at, P, f, c, Q, au, av, g int32
	var R, S, T, U, V, l, W, X, Y, Z, h, n, aw, ax, ay, o int32
	var aa, ab, p, ac, ad, q, ae, af, ag, i int32
	var az, aA int64
	_, _ = am, ay
	D = 0
	ah = m.G0
	b = ah - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == D {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 44908
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+124861, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if q == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	ag = m.G1
	Fn11051(m, ag+44876, 130, ag+2158)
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
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 44908
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+124861, b+32)
	a = m.M
	goto c
r:
	h = e + 2
	goto a
s:
	h = e + 3
	goto a
t:
	h = l2 + A
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, av, b+64, int32(-2147483646), int32(0))
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto l
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g != 0 {
		goto v
	}
	T = m.G1
	Fn11051(m, T+44876, 132, T+2158)
	a = m.M
v:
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
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if f == 0 {
		i = g
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		i = g
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		i = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto e
n:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto w
	}
	z = b + 80 + l2<<2
	A = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if ap == 0 {
		goto t
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto x
	}
	C = l2 + B
w:
	if uint32(l2) < 3 {
		goto b
	}
	d = b + 80 + C<<2
	e = C
y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq == 0 {
		h = e
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ar != 0 {
		goto z
	}
	h = e + 1
	goto a
o:
	y = 0
	an = m.G1
	ao = Fn11157(m, l3, F, b+64, y, b+80, l2, j, an+44908, y)
	a = m.M
	if ao < y {
		goto c
	}
	goto n
i:
	if l2 != 3 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ai = m.G1
	aj = Fn11157(m, l3, F, b+64, u, b+80, l2, j, ai+44908, u)
	a = m.M
	if aj < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto n
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto k
z:
	as = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if as == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if at == 0 {
		goto s
	}
	P = e + 4
	if P != 3 {
		d = d + 16
		e = P
		goto y
	}
	goto b
	goto b
}
func Fn11746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, l, c, ay, az, aA, aB, aC, j, H, aD, aE, aF, I, aG, aH int32
	var J, K, n, aI, L, N, v, aJ, aK, w, b, k, f, aL, aM, O int32
	var aN, x, P, y, Q, R, z, A, S, T, aO, aP, aQ, U, V, W int32
	var X, Y, o, Z, p, aa, ab, aR, ac, B, aS, ad, aT, aU, d, q int32
	var aV, aW, aX, aY, ae, af, ag, ah, aZ, ai, C, a0, aj, a1, a2, e int32
	var a3, a4, a5, a6, ak, al, am, an, a7, ao, D, a8, ap, a9, ba, E int32
	var r, aq, ar, g, h, s, t, as, at, i, au, av, F, bb, aw, u int32
	var G int32
	_ = aF
	ax = m.G0
	l = ax - 16
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ay {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = l + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11559(m, l0)
	a = m.M
	G = u
	goto i
a:
	F = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bb == F {
		u = F
		goto c
	}
	aw = m.G1
	Fn11692(m)
	a = m.M
	Fn11546(m, aw+35888, 841, aw+2541)
	a = m.M
	u = F
	goto c
d:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		i = t
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		i = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto d
b:
	if g == 0 {
		i = h
		goto d
	}
	s = g
	t = h
	goto j
f:
	f = w
k:
	if k != 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto v
	}
	if O <= f {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P < 1073741824 {
		R = P
		z = x
		goto l
	}
	A = x
m:
	o = f + 1
	Z = A
w:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aR = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[238])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ad == 0 {
		goto x
	}
	aT = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, B, ac)
	a = m.M
	d = aT
y:
	q = 0
	if d == q {
		g = b
		h = q
		goto b
	}
	aV = m.G18
	if d == aV {
		goto n
	}
	aW = m.G17
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto z
	}
n:
	aY = m.G18
	af = base.B2i32(d == aY)
A:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if af != 0 {
		f = o
		goto k
	}
	aZ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[239])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aj == 0 {
		goto B
	}
	a1 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, C, ai)
	a = m.M
	e = a1
C:
	if e == 0 {
		g = b
		h = q
		goto b
	}
	a3 = m.G18
	if e == a3 {
		goto p
	}
	a4 = m.G17
	if e == a4 {
		goto p
	}
	a5 = m.G5
	if e != a5 {
		goto D
	}
p:
	a6 = m.G18
	al = base.B2i32(e == a6)
E:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if al == 0 {
		f = o
		goto k
	}
	a7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[240])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ap == 0 {
		goto F
	}
	a9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, D, ao)
	a = m.M
	E = a9
G:
	if E == 0 {
		g = b
		h = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = E
	goto i
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if l2 == v {
		g = N
		h = v
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = aK
	b = N
	k = aJ
	goto f
s:
	az = m.G5
	if l2 == az {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aA = m.G1
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+36591)
	a = m.M
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = H + 117444
		aD = m.G41
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aF = m.Env.PyErr_Format(m, aE, H+9038, l)
		a = m.M
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = m.G14
	if I == aG {
		goto I
	}
	aH = m.G13
	if I != aH {
		goto J
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		K = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	K = 0
K:
	w = 0
	b = j
	k = K
	goto f
J:
	n = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if L != 0 {
		w = -1
		b = n
		k = L
		goto f
	}
	s = n
	t = 0
	goto j
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		u = W
		goto c
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	u = Y
	goto c
u:
	S = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if S != 0 {
		o = f
		Z = S
		goto w
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto e
	}
	aO = m.G25
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn11570(m, T, aP)
	a = m.M
	if aQ != 0 {
		goto L
	}
	g = b
	h = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	A = z
	goto m
v:
	if O <= f {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		A = y
		goto m
	}
	R = Q
	z = y
	goto l
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
x:
	aU = m.Env.PyObject_GetAttr(m, B, ac)
	a = m.M
	d = aU
	goto y
z:
	ae = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ae {
		af = ae
		goto A
	}
	g = b
	h = d
	goto b
B:
	a2 = m.Env.PyObject_GetAttr(m, C, ai)
	a = m.M
	e = a2
	goto C
D:
	ak = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ak {
		al = ak
		goto E
	}
	g = b
	h = e
	goto b
F:
	ba = m.Env.PyObject_GetAttr(m, D, ao)
	a = m.M
	E = ba
	goto G
}
func Fn11749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, l, c, ay, az, aA, aB, aC, j, H, aD, aE, aF, I, aG, aH int32
	var J, K, n, aI, L, N, v, aJ, aK, w, b, k, f, aL, aM, O int32
	var aN, x, P, y, Q, R, z, A, S, T, aO, aP, aQ, U, V, W int32
	var X, Y, o, Z, p, aa, ab, aR, ac, B, aS, ad, aT, aU, d, q int32
	var aV, aW, aX, aY, ae, af, ag, ah, aZ, ai, C, a0, aj, a1, a2, e int32
	var a3, a4, a5, a6, ak, al, am, an, a7, ao, D, a8, ap, a9, ba, E int32
	var r, aq, ar, g, h, s, t, as, at, i, au, av, F, bb, aw, u int32
	var G int32
	_ = aF
	ax = m.G0
	l = ax - 16
	m.G0 = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ay {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = l + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11559(m, l0)
	a = m.M
	G = u
	goto i
a:
	F = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bb == F {
		u = F
		goto c
	}
	aw = m.G1
	Fn11692(m)
	a = m.M
	Fn11546(m, aw+35888, 842, aw+2541)
	a = m.M
	u = F
	goto c
d:
	if i == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		i = t
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		i = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = t
	goto d
b:
	if g == 0 {
		i = h
		goto d
	}
	s = g
	t = h
	goto j
f:
	f = w
k:
	if k != 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = m.G14
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aL != aM {
		goto v
	}
	if O <= f {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aN+f<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if P < 1073741824 {
		R = P
		z = x
		goto l
	}
	A = x
m:
	o = f + 1
	Z = A
w:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	if p == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	aR = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[238])))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	if ad == 0 {
		goto x
	}
	aT = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, B, ac)
	a = m.M
	d = aT
y:
	q = 0
	if d == q {
		g = b
		h = q
		goto b
	}
	aV = m.G18
	if d == aV {
		goto n
	}
	aW = m.G17
	if d == aW {
		goto n
	}
	aX = m.G5
	if d != aX {
		goto z
	}
n:
	aY = m.G18
	af = base.B2i32(d == aY)
A:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if af != 0 {
		f = o
		goto k
	}
	aZ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[239])))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aj == 0 {
		goto B
	}
	a1 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, C, ai)
	a = m.M
	e = a1
C:
	if e == 0 {
		g = b
		h = q
		goto b
	}
	a3 = m.G18
	if e == a3 {
		goto p
	}
	a4 = m.G17
	if e == a4 {
		goto p
	}
	a5 = m.G5
	if e != a5 {
		goto D
	}
p:
	a6 = m.G18
	al = base.B2i32(e == a6)
E:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if al != 0 {
		f = o
		goto k
	}
	a7 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[240])))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ap == 0 {
		goto F
	}
	a9 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, D, ao)
	a = m.M
	E = a9
G:
	if E == 0 {
		g = b
		h = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = E
	goto i
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	if l2 == v {
		g = N
		h = v
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = aK
	b = N
	k = aJ
	goto f
s:
	az = m.G5
	if l2 == az {
		goto H
	}
	if l2 == 0 {
		goto a
	}
	aA = m.G1
	aB = m.G15
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+36591)
	a = m.M
	goto a
H:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(l))) = H + 117444
		aD = m.G41
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aF = m.Env.PyErr_Format(m, aE, H+9038, l)
		a = m.M
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = m.G14
	if I == aG {
		goto I
	}
	aH = m.G13
	if I != aH {
		goto J
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		K = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = J + 1
	K = 0
K:
	w = 0
	b = j
	k = K
	goto f
J:
	n = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if n == 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if L != 0 {
		w = -1
		b = n
		k = L
		goto f
	}
	s = n
	t = 0
	goto j
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto r
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		u = W
		goto c
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	u = Y
	goto c
u:
	S = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if S != 0 {
		o = f
		Z = S
		goto w
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto e
	}
	aO = m.G25
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = Fn11570(m, T, aP)
	a = m.M
	if aQ != 0 {
		goto L
	}
	g = b
	h = 0
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	A = z
	goto m
v:
	if O <= f {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+16+f<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		A = y
		goto m
	}
	R = Q
	z = y
	goto l
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
x:
	aU = m.Env.PyObject_GetAttr(m, B, ac)
	a = m.M
	d = aU
	goto y
z:
	ae = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ae {
		af = ae
		goto A
	}
	g = b
	h = d
	goto b
B:
	a2 = m.Env.PyObject_GetAttr(m, C, ai)
	a = m.M
	e = a2
	goto C
D:
	ak = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ak {
		al = ak
		goto E
	}
	g = b
	h = e
	goto b
F:
	ba = m.Env.PyObject_GetAttr(m, D, ao)
	a = m.M
	E = ba
	goto G
}
func Fn11767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, au, b, C, D, u, v, E, w, F, x, av, aw, G, g, H int32
	var y, I, ax, J, ay, K, z, az, h, aA, aB, aC, i, L, N, j int32
	var O, A, B, P, k, Q, R, aD, S, aE, T, l, n, aF, U, c int32
	var aG, V, aH, d, aI, W, X, Y, aJ, aK, aL, o, Z, aa, p, ab int32
	var ac, ad, aM, ae, af, aN, ag, aO, ah, aP, aQ, ai, aj, ak, al, am int32
	var an, e, q, ao, ap, r, aq, ar, s, as, at, f int32
	var aR, aS int64
	_, _, _ = aC, aI, aL
	t = 0
	au = m.G0
	b = au - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	C = m.G1
	aR = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == t {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 94045
	aI = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto q
	}
	W = d + 6745
r:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l2 < 1 {
		goto s
	}
	X = 2
t:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	if l2 < 1 {
		goto u
	}
	Y = d + 27635
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, d+124861, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if p == 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	ad = m.G1
	Fn11546(m, ad+88857, 1207, ad+2541)
	a = m.M
	f = 0
b:
	m.G0 = b + 96
	return f
l:
	af = 0
	if af <= ae {
		goto w
	}
	am = 1208
x:
	an = m.G1
	Fn11546(m, an+88857, am, an+2541)
	a = m.M
	e = af
m:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		f = e
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		f = e
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = e
	goto b
y:
	aM = m.Env.PyObject_SetAttr(m, c, U, n)
	a = m.M
	ae = aM
	goto l
h:
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[243])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aG)+76))
	if V == 0 {
		goto y
	}
	aH = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, n)
	a = m.M
	ae = aH
	goto l
i:
	switch l2 + -1 {
	case 0:
		A = t
		goto n
	case 1:
		goto z
	default:
		goto p
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
j:
	x = 0
	av = m.G1
	aw = Fn11665(m, l3, l1+l2<<2, b+64, x, b+80, l2, u, av+94045, x)
	a = m.M
	if aw < x {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G != 0 {
		y = G
		goto A
	}
	g = *(*int32)(unsafe.Add(a, uint32(D)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	y = g
A:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I != 0 {
		z = I
		goto C
	}
	ax = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < J {
		goto D
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = J + 1
D:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	z = K
C:
	if l2 != 0 {
		l = z
		n = y
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if az != 0 {
		l = z
		n = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 125320
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = m.Env.PyErr_Format(m, aB, h+124861, b+32)
	a = m.M
	goto c
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	goto j
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	goto k
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	if A != 0 {
		R = A
		goto H
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	R = k
H:
	aD = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < S {
		goto J
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = S + 1
J:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	l = T
	n = R
	goto h
z:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	A = j
	goto n
q:
	W = d + 7219
	goto r
s:
	X = 1
	goto t
u:
	Y = d + 125320
	goto v
w:
	aN = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[244])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if ah == 0 {
		goto L
	}
	aP = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, l)
	a = m.M
	ai = aP
M:
	if 0 <= ai {
		goto N
	}
	am = 1209
	goto x
L:
	aQ = m.Env.PyObject_SetAttr(m, c, ag, l)
	a = m.M
	ai = aQ
	goto M
N:
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		e = aj
		goto m
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	e = al
	goto m
}
