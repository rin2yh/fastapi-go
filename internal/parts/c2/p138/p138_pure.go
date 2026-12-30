//go:build !arm64 && !amd64

package p138

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p137"
	"unsafe"
)

func Fn237(m *base.Module) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	p = m.G5
	q = m.Env.PySlice_New(m, p, V, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3]))) = q
	if q == 0 {
		goto a
	}
	e = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = s
	if s == 0 {
		goto a
	}
	c = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	z = m.G5
	A = m.Env.PySlice_New(m, z, al, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	C = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[25]))) = C
	if C == 0 {
		goto a
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	D = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27]))) = E
	if E == 0 {
		goto a
	}
	d = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	aA = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	F = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = F
	if F == 0 {
		goto a
	}
	G = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[32])))
	H = m.G5
	I = m.Env.PySlice_New(m, H, aq, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[33]))) = I
	if I == 0 {
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = m.G1
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34]))) = J
	if J == 0 {
		goto a
	}
	at = m.G17
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = m.G1
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[35]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[37]))) = N
	if N == 0 {
		goto a
	}
	k = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aC = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	O = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	Q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[41]))) = Q
	if Q == 0 {
		goto a
	}
	ax = m.G18
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = m.G1
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[42]))) = R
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
func Fn358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, ad, i, k, ae, af, l, ag, ah, ai, aj, n, o, p int32
	var q, ak, al, am, r, s, an, ao, ap, t, u, aq, ar, as, v, w int32
	var at, au, av, x, g, aw, ax, ay, y, z, A, B, az, aA, aB, C int32
	var D, aC, aD, aE, E, F, aF, aG, aH, G, H, aI, aJ, aK, I, J int32
	var aL, aM, aN, K, L, aO, aP, aQ, N, O, aR, aS, aT, P, Q, aU int32
	var aV, aW, R, S, aX, aY, aZ, T, U, a0, a1, a2, j, V, a3, a4 int32
	var a5, W, a6, a7, a8, c, d, X, Y, Z, aa, h, ab, ac int32
	b = m.Env.X_PyDict_NewPresized(m, int32(18))
	a = m.M
	if b != 0 {
		goto f
	}
	h = 67
b:
	ab = m.G1
	Fn249(m, ab+5903, h, ab+3523)
	a = m.M
	ac = 0
g:
	return ac
f:
	e = 67
	f = m.Env.PyList_New(m, int32(1))
	a = m.M
	if f != 0 {
		goto h
	}
	c = e
	d = 0
a:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	if d == 0 {
		h = c
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		h = c
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = c
	goto b
h:
	ad = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[43])))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		l = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[43])))
	l = af
i:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ag))) = l
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[44])))
	aj = m.Env.PyDict_SetItem(m, b, ai, f)
	a = m.M
	if aj < 0 {
		c = e
		d = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	p = 0
	q = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	am = m.Env.PyDict_SetItem(m, b, ak, al)
	a = m.M
	if am < p {
		c = e
		d = p
		goto a
	}
	r = 0
	s = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	ao = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	ap = m.Env.PyDict_SetItem(m, b, an, ao)
	a = m.M
	if ap < r {
		c = e
		d = r
		goto a
	}
	t = 0
	u = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[47])))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[43])))
	as = m.Env.PyDict_SetItem(m, b, aq, ar)
	a = m.M
	if as < t {
		c = e
		d = t
		goto a
	}
	v = 0
	w = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	au = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	av = m.Env.PyDict_SetItem(m, b, at, au)
	a = m.M
	if av < v {
		c = e
		d = v
		goto a
	}
	x = 0
	g = m.Env.PyList_New(m, x)
	a = m.M
	if g == 0 {
		c = 72
		d = x
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[49])))
	ay = m.Env.PyDict_SetItem(m, b, ax, g)
	a = m.M
	if !(0 <= ay) {
		c = e
		d = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	A = 0
	B = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	aA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	aB = m.Env.PyDict_SetItem(m, b, az, aA)
	a = m.M
	if aB < A {
		c = e
		d = A
		goto a
	}
	C = 0
	D = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
	aD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	aE = m.Env.PyDict_SetItem(m, b, aC, aD)
	a = m.M
	if aE < C {
		c = e
		d = C
		goto a
	}
	E = 0
	F = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[52])))
	aG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[5])))
	aH = m.Env.PyDict_SetItem(m, b, aF, aG)
	a = m.M
	if aH < E {
		c = e
		d = E
		goto a
	}
	G = 0
	H = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[53])))
	aJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	aK = m.Env.PyDict_SetItem(m, b, aI, aJ)
	a = m.M
	if aK < G {
		c = e
		d = G
		goto a
	}
	I = 0
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[54])))
	aM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[43])))
	aN = m.Env.PyDict_SetItem(m, b, aL, aM)
	a = m.M
	if aN < I {
		c = e
		d = I
		goto a
	}
	K = 0
	L = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55])))
	aP = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[5])))
	aQ = m.Env.PyDict_SetItem(m, b, aO, aP)
	a = m.M
	if aQ < K {
		c = e
		d = K
		goto a
	}
	N = 0
	O = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	aT = m.Env.PyDict_SetItem(m, b, aR, aS)
	a = m.M
	if aT < N {
		c = e
		d = N
		goto a
	}
	P = 0
	Q = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57])))
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
	aW = m.Env.PyDict_SetItem(m, b, aU, aV)
	a = m.M
	if aW < P {
		c = e
		d = P
		goto a
	}
	R = 0
	S = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[58])))
	aY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[5])))
	aZ = m.Env.PyDict_SetItem(m, b, aX, aY)
	a = m.M
	if aZ < R {
		c = e
		d = R
		goto a
	}
	T = 0
	U = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[59])))
	a1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[43])))
	a2 = m.Env.PyDict_SetItem(m, b, a0, a1)
	a = m.M
	if a2 < T {
		c = e
		d = T
		goto a
	}
	j = 0
	V = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[60])))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	a5 = m.Env.PyDict_SetItem(m, b, a3, a4)
	a = m.M
	if a5 < j {
		c = e
		d = j
		goto a
	}
	W = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[61])))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	a8 = m.Env.PyDict_SetItem(m, b, a6, a7)
	a = m.M
	if -1 < a8 {
		ac = b
		goto g
	}
	c = e
	d = j
	goto a
}
func Fn457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 117444
	ak = m.G41
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+9038, d)
	a = m.M
a:
	u = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aH == u {
		f = u
		goto b
	}
	ag = m.G1
	Fn580(m)
	a = m.M
	Fn435(m, ag+35888, 768, ag+2336)
	a = m.M
	f = u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn463(m, l0)
	a = m.M
	ah = f
n:
	m.G0 = d + 16
	return ah
o:
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = m.G14
	if w == an {
		goto p
	}
	ao = m.G13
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
	ar = m.G14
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
	aw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[63])))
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
	ay = m.G18
	if c == ay {
		goto i
	}
	az = m.G17
	if c == az {
		goto i
	}
	aA = m.G5
	if c != aA {
		goto y
	}
i:
	aB = m.G18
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
	aC = m.G18
	Z = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Z {
		goto A
	}
	aD = m.G18
	*(*int32)(unsafe.Add(a, uint32(aD))) = Z + 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = m.G18
	if 1073741823 < aa {
		f = aE
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	aF = m.G18
	if ab != 0 {
		f = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aG = m.G18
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
	J = m.G17
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		f = J
		goto b
	}
	L = m.G17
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
	av = Fn473(m, G, au)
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
func Fn662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	an = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 106371
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+124861, b)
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
	Fn609(m, V+106355, 116, V+1887)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 106371
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+124861, b+32)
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
	n = Fn663(m, g, f)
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
	ae = Fn649(m, l3, z, b+56, b+72, l2, k, ad+106371)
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
	Z = Fn649(m, l3, z, b+56, b+72, l2, k, Y+106371)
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
	Fn594(m, f)
	a = m.M
	L = m.G1
	Fn609(m, L+106355, 118, L+1887)
	a = m.M
	c = 0
	goto g
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	X = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	an = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 106346
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, l+124861, b)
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
	Fn609(m, V+106330, 120, V+1887)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 106346
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27635
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, o+124861, b+32)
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
	n = Fn663(m, f, g)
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
	ae = Fn649(m, l3, z, b+56, b+72, l2, k, ad+106346)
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
	Z = Fn649(m, l3, z, b+56, b+72, l2, k, Y+106346)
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
	Fn594(m, f)
	a = m.M
	L = m.G1
	Fn609(m, L+106330, 122, L+1887)
	a = m.M
	c = 0
	goto g
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ap = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 86657
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125320
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = m.Env.PyErr_Format(m, U, o+124861, b)
	a = m.M
b:
	I = m.G1
	Fn609(m, I+86644, 271, I+1887)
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
	Fn609(m, F+86644, 273, F+1887)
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
	ao = m.G43
	A = Fn608(m, ao, b+68, -2147483647, z)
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
	W = m.G26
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
	am = m.G10
	if al == am {
		f = e
		goto e
	}
	an = Fn690(m, b+76)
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
	S = m.G10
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
	O = Fn649(m, l3, l1+l2<<2, b+64, b+60, l2, q, N+86657)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 86657
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125320
	P = m.G15
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, l+124861, b+32)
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
	Z = m.G27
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
	aq = Fn688(m, c, ab, ac)
	a = m.M
	g = aq
	goto c
x:
	ad = m.G31
	if h != ad {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	as = Fn688(m, c, c+16, ae)
	a = m.M
	g = as
	goto c
y:
	ar = Fn689(m, c)
	a = m.M
	g = ar
	goto c
z:
	af = m.G32
	if h != af {
		goto v
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = Fn688(m, c, ag, ah)
	a = m.M
	g = at
	goto c
}
func Fn1281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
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
	ac = Fn1273(m, l3, l1+l2<<2, b+56, b+72, B, n, ab+45211, C)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 45211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27635
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+124861, b+32)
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
	Fn1228(m, Y+45173, 20, Y+1388)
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
	al = m.G9
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn1274(m, am)
	a = m.M
	K = m.G1
	Fn1228(m, K+45173, 21, K+1388)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 45211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, g+124861, b)
	a = m.M
	goto d
}
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[69])))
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
	aj = Fn1275(m, B, b+64, n, b+76, ai+60374)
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
	am = m.G9
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	Fn1274(m, an)
	a = m.M
	T = m.G1
	Fn1228(m, T+60293, 30, T+1388)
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
	Fn1228(m, ac+60293, 29, ac+1388)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 60374
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 125320
	ar = m.G15
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, i+124861, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 60374
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 125320
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, h+124861, b)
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
	al = Fn1276(m, l3, b+64, b+72, l, f, ak+60374, 1)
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
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 54697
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
	Fn1228(m, S+54651, 56, S+1388)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 54697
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
	ab = Fn1273(m, l3, w, b+56, b+72, l2, g, aa+54697, C)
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
	W = Fn1273(m, l3, w, b+56, b+72, l2, g, V+54697, z)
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
func Fn1983(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, i, G, H, I, J, K, L, N, r, j, O, P int32
	var Q, R, S, T, s, d, U, V, W, X, Y, Z, aa, ab, t, e int32
	var ac, ad, ae, af, ag, ah, ai, aj, u, k, ak, al, am, an, ao, ap int32
	var v, f, aq, ar, as, at, au, av, aw, ax, w, g, ay, az, aA, aB int32
	var aC, aD, aE, aF, x, h, aG, aH, aI, aJ, aK, aL, aM, aN, y, l int32
	var aO, aP, aQ, aR, aS, z, A, B, o, C, p, D, E, n int32
	F = m.G0
	b = F - 64
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	i = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	r = Fn1999(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	s = Fn1999(m, b+40, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	t = Fn1999(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	u = Fn1999(m, b+32, b+48, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	v = Fn1999(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	w = Fn1999(m, b+24, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	x = Fn1999(m, b+20, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	y = Fn1999(m, b+16, b+48, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	z = Fn1999(m, b+12, b+48, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[112]))) = z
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
	m.G0 = b + 64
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
func Fn2554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ak = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[113])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125320
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, l+124861, b)
	a = m.M
a:
	T = m.G1
	Fn2451(m, T+9316, 218, T+3214)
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
	aj = m.G12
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
	G = Fn2440(m, g, E, F)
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
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[114])))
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
	X = Fn2537(m, l3, l1+l2<<2, b+56, b+52, l2, o, W+9573)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 9573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125320
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+124861, b+32)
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
	Fn2451(m, Q+9316, 220, Q+3214)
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
func Fn2555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 71628
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, p+124861, b)
	a = m.M
a:
	V = m.G1
	Fn2451(m, V+71592, 222, V+3214)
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
	Fn2428(m, u)
	a = m.M
	Fn2428(m, t)
	a = m.M
	S = m.G1
	Fn2451(m, S+71592, 224, S+3214)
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
	E = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[118])))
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
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, C, aj)
	a = m.M
	if ak == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn2454(m, s)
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
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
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
	Z = Fn2537(m, l3, l1+l2<<2, b+64, b+76, l2, q, Y+71628)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 71628
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, n+124861, b+32)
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
	c = Fn2556(m, i, f)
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
	ap = m.G18
	if c == ap {
		goto m
	}
	aq = m.G17
	if c == aq {
		goto m
	}
	ar = m.G5
	if c != ar {
		goto y
	}
m:
	as = m.G18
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
	at = m.G17
	au = m.G18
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
func Fn2557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[115])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 70964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, p+124861, b)
	a = m.M
a:
	V = m.G1
	Fn2451(m, V+70928, 226, V+3214)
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
	Fn2428(m, u)
	a = m.M
	Fn2428(m, t)
	a = m.M
	S = m.G1
	Fn2451(m, S+70928, 228, S+3214)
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
	E = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[119])))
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
	ai = m.G22
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_GivenExceptionMatches(m, C, aj)
	a = m.M
	if ak == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	D = Fn2454(m, s)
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
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	s = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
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
	Z = Fn2537(m, l3, l1+l2<<2, b+64, b+76, l2, q, Y+70964)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 70964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, n+124861, b+32)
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
	c = Fn2556(m, i, f)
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
	ap = m.G18
	if c == ap {
		goto m
	}
	aq = m.G17
	if c == aq {
		goto m
	}
	ar = m.G5
	if c != ar {
		goto y
	}
m:
	as = m.G18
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
	at = m.G17
	au = m.G18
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
func Fn2593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, K, s, L, N, O, j, P, Q, R, t, S, T, U, V, W int32
	var u, X, g, k, Y, v, l, w, x, y, z, h, Z, A, n, o int32
	var p, aa, ab, q, B, ac, r, ad, ae, af, C, ag, ah, ai, aj, ak int32
	var al, am, D, an, ao, ap, E, aq, ar, F, as, at, au, av, aw, ax int32
	var G, ay, az, aA, aB, aC, aD, aE, aF, i, aG, H, I, aH, aI, c int32
	var J, b int32
	var aJ, aK, d, e float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G10
	if f != K {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = m.G10
	if s != L {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	N = m.G18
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
	aI = m.G17
	c = aI
	goto d
g:
	aH = m.G18
	if I < 1 {
		c = aH
		goto d
	}
	goto f
e:
	aG = m.G18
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
	aF = m.G17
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
	V = m.G26
	if f != V {
		goto n
	}
	W = m.G18
	if l0 == l1 {
		b = W
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G26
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
	Z = m.G18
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
	O = m.G26
	if s != O {
		goto c
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(j) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = m.G18
	if base.F64_le(d, base.F64_convert_i32_s(P*(1-j&3))) == 0 {
		goto b
	}
	b = Q
	goto a
s:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto t
	}
	R = m.G18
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
	S = m.G18
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = S
		goto a
	}
v:
	U = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	return U
u:
	T = m.G18
	if t == 0 {
		b = T
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto v
n:
	aj = m.G27
	if f != aj {
		goto w
	}
	ak = m.G18
	if l0 == l1 {
		b = ak
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G27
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
	ac = m.G10
	if u != ac {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = m.G18
	if base.F64_ge(e, base.F64_convert_i32_s(ad*(1-r&3))) != 0 {
		b = ae
		goto a
	}
	goto b
p:
	Y = m.G18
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
	af = m.G18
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
	ag = m.G18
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
	ah = m.G18
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		b = ah
		goto a
	}
	goto A
w:
	aq = m.G31
	if f != aq {
		goto B
	}
	ar = m.G18
	if l0 == l1 {
		b = ar
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G31
	if F != as {
		goto C
	}
	at = Fn2598(m, l0, l1)
	a = m.M
	return at
h:
	ao = m.G17
	ap = m.G18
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
	aw = m.G32
	if f != aw {
		goto c
	}
	ax = m.G18
	if l0 == l1 {
		b = ax
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = m.G32
	if G != ay {
		goto F
	}
	az = Fn2600(m, l0, l1)
	a = m.M
	return az
C:
	au = m.G32
	if F != au {
		goto c
	}
	av = Fn2599(m, l0, l1)
	a = m.M
	return av
F:
	aA = m.G31
	if G != aA {
		goto c
	}
	aB = Fn2601(m, l0, l1)
	a = m.M
	return aB
k:
	H = 0 - i
	goto l
}
func Fn2699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[120])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 10874
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 125320
	ah = m.G15
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, p+124861, b)
	a = m.M
a:
	W = m.G1
	Fn2645(m, W+10840, 65, W+1518)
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
	al = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[122])))
	u = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[123])))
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
	I = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[124])))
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
	Fn2629(m, f)
	a = m.M
	Fn2629(m, r)
	a = m.M
	K = m.G1
	Fn2645(m, K+10840, 68, K+1518)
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
	y = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[121])))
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
	aa = Fn2691(m, l3, l1+l2<<2, b+64, b+76, l2, s, Z+10874)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 10874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 125320
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, n+124861, b+32)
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
	au = m.G17
	av = m.G18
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
	an = m.G22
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
	H = Fn2647(m, u)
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
func Fn2878(m *base.Module, l0 int32, l1 int32) int32 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[125])))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = m.G9
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ah == ag {
		goto j
	}
	A = 54900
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
	ak = Fn2893(m, e)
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
	an = Fn2882(m, l0, H, l1, I)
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
	aA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[125])))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aC = m.G6
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aB == aA {
		goto s
	}
	ad = 9984
t:
	m.Env.PyErr_SetString(m, aD, ac+ad)
	a = m.M
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aE)
	goto l
j:
	A = 54928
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
	at = m.G24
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
	au = m.G24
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
	av = m.G24
	c = base.B2i32(d == av)
	goto a
s:
	ad = 10016
	goto t
}
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	az = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[125])))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aB = m.G9
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aA == az {
		goto r
	}
	F = 54900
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
	aD = m.G28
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
	aR = Fn2893(m, c)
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
	au = Fn2882(m, l0, l, b, l)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	if au != 1 {
		goto A
	}
	e = av
	goto a
r:
	F = 54928
	goto s
f:
	Fn2895(m, l1, l2, l3, 0)
	a = m.M
	goto z
y:
	aS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[125])))
	if ab != aT {
		goto B
	}
	ac = Fn2887(m, c, l1, l2, l3)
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
	aJ = m.G24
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
	aP = m.G24
	if f == aP {
		i = n
		goto d
	}
	goto c
P:
	Fn2883(m, l0)
	a = m.M
	goto f
B:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[126])))
	if ab == aV {
		aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
		ad = Fn2887(m, aW, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
		g = ad
		goto e
	}
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[127])))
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
	p = Fn2853(m, j, b|4, ah+base.B2i32(l3 != 0)|-2147483648)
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
	a3 = Fn2894(m, a2, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = 0
	ap = Fn2882(m, l0, k, b+28, ao)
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
	Fn2885(m, ap, at, 0)
	a = m.M
	e = as
	goto a
A:
	Fn2885(m, au, av, 0)
	a = m.M
	e = l
	goto a
}
func Fn2893(m *base.Module, l0 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	if j == z {
		goto d
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[126])))
	if j != B {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = Fn2878(m, C, b+8)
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
	r = Fn2878(m, l0, b+4)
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
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[128])))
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
	o = Fn2853(m, d, b+8|4, -2147483648)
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
func Fn3033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 21569
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 27635
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, p+124861, c)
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
	m.Env.PyErr_SetString(m, aD, aB+48711)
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
	Fn2996(m, Y+21542, 13, Y+2121)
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
func Fn3383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	ap = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[130])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 50853
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	ab = m.G15
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, k+124861, b)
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
	Fn3199(m, W+50844, 173, W+2677)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 50853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	am = m.G15
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+124861, b+32)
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
	Fn3199(m, J+50844, 175, J+2677)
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
	af = Fn3314(m, l3, z, b+56, u, b+72, l2, j, ae+50853, u)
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
	aa = Fn3314(m, l3, z, b+56, r, b+72, l2, j, Z+50853, r)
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
func Fn3398(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3213(m, l0)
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
	Fn3400(m)
	a = m.M
	Fn3199(m, ad+35888, 265, ad+2677)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E + 53155
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, E+62705, c+16)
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
	ai = m.G15
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+36591)
	a = m.M
	goto a
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = x + 117444
		ak = m.G41
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = m.Env.PyErr_Format(m, al, x+9038, c)
		a = m.M
		goto a
	}
	an = m.G5
	if f == an {
		ao = m.G1
		ap = m.G15
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		m.Env.PyErr_SetString(m, aq, ao+65775)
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
	aA = m.G12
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
	N = Fn3226(m, j, J, K, L)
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
func Fn3656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, U, b, V, t, u, y, v, W, X, f, j, Y, Z, aa, k int32
	var z, c, ab, ac, A, ad, ae, l, af, ag, ah, B, C, n, D, ai int32
	var d, w, aj, E, F, ak, al, e, G, am, H, an, I, ao, ap, g int32
	var J, K, aq, ar, o, L, N, O, P, p, q, r, Q, h, s, R int32
	var S, T, i int32
	var as int64
	_, _ = aa, ah
	x = 0
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	V = m.G1
	as = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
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
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 5357
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125320
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+124861, b)
	a = m.M
a:
	T = m.G1
	Fn3457(m, T+5340, 328, T+4472)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = h
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		i = h
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = h
	goto b
d:
	Fn3438(m, q)
	a = m.M
	Fn3438(m, p)
	a = m.M
	Fn3438(m, r)
	a = m.M
	Q = m.G1
	Fn3457(m, Q+5340, 331, Q+4472)
	a = m.M
	h = 0
	goto c
e:
	aj = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[132])))
	F = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if F == 0 {
		goto m
	}
	ak = m.T0[F].(func(*base.Module, int32, int32) int32)(m, c, E)
	a = m.M
	e = ak
n:
	G = 0
	if e != 0 {
		goto o
	}
	p = 0
	q = d
	r = G
	goto d
p:
	n = 0
	D = m.Env.PyObject_Str(m, c)
	a = m.M
	if D == n {
		p = n
		q = n
		r = n
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = D
	w = ai
	goto e
q:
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
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = m.G27
	if ab != ac {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = m.G27
	if 1073741823 < A {
		d = c
		w = ad
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	ae = m.G27
	d = c
	w = ae
	goto e
g:
	if l2 != 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto f
h:
	v = 0
	W = m.G1
	X = Fn3584(m, l3, l1+l2<<2, b+64, v, b+76, l2, t, W+5357, v)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X < v {
		goto q
	}
	if l2 != 0 {
		c = f
		goto f
	}
	if f != 0 {
		c = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 5357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125320
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, j+124861, b+32)
	a = m.M
	goto a
k:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = y + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto h
m:
	al = m.Env.PyObject_GetAttr(m, c, E)
	a = m.M
	e = al
	goto n
o:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[133])))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if I == 0 {
		goto t
	}
	ao = m.T0[I].(func(*base.Module, int32, int32) int32)(m, e, H)
	a = m.M
	g = ao
u:
	if g != 0 {
		goto v
	}
	p = e
	q = d
	r = G
	goto d
t:
	ap = m.Env.PyObject_GetAttr(m, e, H)
	a = m.M
	g = ap
	goto u
v:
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
	aq = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[134])))
	o = m.Env.PyUnicode_Replace(m, d, g, ar, int32(-1))
	a = m.M
	if o == 0 {
		p = 0
		q = d
		r = g
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto j
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		h = o
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	goto c
}
func Fn3786(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+104201)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+94629)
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
	m.Env.PyErr_SetString(m, at, ar+104157)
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
	aJ = m.G21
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
	aG = m.G16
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[135])))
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
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10688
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
	Fn3936(m, S+10662, 48, S+2454)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 10688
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
	ab = Fn4020(m, l3, y, b+56, t, b+72, l2, g, aa+10688, t)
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
	W = Fn4020(m, l3, y, b+56, q, b+72, l2, g, V+10688, q)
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
func Fn4034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 6500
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
	Fn3936(m, S+6474, 49, S+2454)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 6500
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
	ab = Fn4020(m, l3, y, b+56, t, b+72, l2, g, aa+6500, t)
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
	W = Fn4020(m, l3, y, b+56, q, b+72, l2, g, V+6500, q)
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
func Fn4035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 61157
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
	Fn3936(m, S+61131, 50, S+2454)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 61157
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
	ab = Fn4020(m, l3, y, b+56, t, b+72, l2, g, aa+61157, t)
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
	W = Fn4020(m, l3, y, b+56, q, b+72, l2, g, V+61157, q)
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
func Fn4042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, o, b, ax, ay, y, az, aA, aB, d, K, aC, aD, aE, p, aF int32
	var aG, L, N, z, q, O, aH, P, r, Q, R, S, aI, e, A, c int32
	var aJ, T, aK, B, U, C, V, W, D, E, X, i, F, Y, Z, aL int32
	var aM, aN, aa, ab, ac, k, ad, s, ae, af, aO, ag, G, aP, ah, aQ int32
	var aR, l, ai, aS, aj, H, aT, ak, aU, aV, t, n, I, al, aW, am int32
	var u, an, ao, j, ap, aq, ar, as, at, v, au, f, g, h, w, aX int32
	var av, x, J int32
	_ = aE
	aw = m.G0
	o = aw - 16
	m.G0 = o
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ax {
	case 0:
		goto n
	case 1:
		goto o
	default:
		J = 0
	}
h:
	m.G0 = o + 16
	return J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3947(m, l0)
	a = m.M
	J = x
	goto h
a:
	Fn3918(m, h)
	a = m.M
	Fn3918(m, g)
	a = m.M
	Fn3918(m, f)
	a = m.M
	w = 0
	Fn3918(m, w)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aX == w {
		x = w
		goto b
	}
	av = m.G1
	Fn4044(m)
	a = m.M
	Fn3936(m, av+35888, 74, av+2454)
	a = m.M
	x = w
	goto b
c:
	au = 0
	f = au
	g = v
	h = au
	goto a
d:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		x = ar
		goto b
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	x = at
	goto b
p:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	aO = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[138])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ah == 0 {
		goto q
	}
	aQ = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, G, ag)
	a = m.M
	l = aQ
r:
	ai = 0
	if l != 0 {
		goto s
	}
	f = ai
	g = 0
	h = k
	goto a
k:
	Y = m.T0[F].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y != 0 {
		ab = X
		ac = Y
		k = i
		ad = F
		goto j
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		j = i
		goto d
	}
	aL = m.G25
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn3958(m, Z, aM)
	a = m.M
	if aN != 0 {
		goto p
	}
	aa = 0
	f = aa
	g = aa
	h = i
	goto a
f:
	aJ = m.G14
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != aJ {
		goto t
	}
	if T <= e {
		j = c
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aK+e<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U < 1073741824 {
		W = U
		D = B
		goto l
	}
	E = B
m:
	ab = e + 1
	ac = E
	k = c
	ad = 0
	goto j
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	if l2 != 0 {
		goto u
	}
	f = Q
	g = 0
	h = r
	goto a
n:
	ay = m.G5
	if l2 == ay {
		goto v
	}
	y = 0
	if l2 == y {
		v = y
		goto c
	}
	az = m.G1
	aA = m.G15
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+36591)
	a = m.M
	v = y
	goto c
v:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(o))) = K + 117444
		aC = m.G41
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		aE = m.Env.PyErr_Format(m, aD, K+9038, o)
		a = m.M
		v = 0
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = m.G14
	if p == aF {
		goto w
	}
	aG = m.G13
	if p != aG {
		goto x
	}
w:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		e = L
		A = p
		c = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	e = L
	A = p
	c = d
	goto f
x:
	z = 0
	q = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if q == z {
		v = z
		goto c
	}
	O = 0
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if P == O {
		f = O
		g = z
		h = q
		goto a
	}
	X = -1
	i = q
	F = P
	goto k
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		X = R
		i = r
		F = S
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = R
	A = aI
	c = r
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
	E = D
	goto m
t:
	if T <= e {
		j = c
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+e<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		E = C
		goto m
	}
	W = V
	D = C
	goto l
q:
	aR = m.Env.PyObject_GetAttr(m, G, ag)
	a = m.M
	l = aR
	goto r
s:
	aS = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[139])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ak == 0 {
		goto y
	}
	aU = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, H, aj)
	a = m.M
	t = aU
z:
	if t == 0 {
		f = ai
		g = l
		h = k
		goto a
	}
	n = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if n != 0 {
		goto A
	}
	f = t
	g = l
	h = k
	goto a
y:
	aV = m.Env.PyObject_GetAttr(m, H, aj)
	a = m.M
	t = aV
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < al {
		am = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = al + 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = aW
B:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = n
	goto h
}
func Fn4412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, U, b, V, s, t, w, W, X, e, k, Y, Z, aa, l, x int32
	var c, ab, y, ac, z, ad, n, ae, af, ag, A, B, ah, f, g, d int32
	var C, D, ai, aj, E, o, F, ak, G, al, am, an, u, p, H, I int32
	var J, K, L, N, O, q, r, P, Q, h, i, R, S, T, j int32
	var ao int64
	_, _ = aa, ag
	v = 0
	U = m.G0
	b = U - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	V = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 125320
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, n+124861, b)
	a = m.M
a:
	T = m.G1
	Fn4121(m, T+45043, 1746, T+3506)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
h:
	g = 0
	if f == g {
		q = g
		r = g
		goto d
	}
	d = Fn4131(m, f, -1, 1)
	a = m.M
	if d != 0 {
		goto o
	}
	q = 0
	r = f
d:
	Fn4106(m, r)
	a = m.M
	Fn4106(m, q)
	a = m.M
	P = m.G1
	Fn4121(m, P+45043, 1747, P+3506)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		j = g
		goto c
	}
	h = Q
	i = g
i:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		j = i
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	j = i
	goto c
p:
	ah = m.Env.PyObject_GetAttr(m, c, y)
	a = m.M
	f = ah
	goto h
q:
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
e:
	ab = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[141])))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	if z == 0 {
		goto p
	}
	ad = m.T0[z].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	f = ad
	goto h
f:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	c = l
	goto e
g:
	W = m.G1
	X = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, s, W+45061)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X < 0 {
		goto q
	}
	if l2 != 0 {
		c = e
		goto e
	}
	if e != 0 {
		c = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 45061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 125320
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, k+124861, b+32)
	a = m.M
	goto a
m:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto g
o:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto j
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G14
	if ai != aj {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E <= o {
		goto k
	}
	if o <= E>>1 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = F + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o + 1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ak+o<<2))) = d
b:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		h = c
		i = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	h = c
	i = O
	goto i
t:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = 0
	p = m.Env.PyObject_VectorcallMethod(m, an, b+56, int32(-2147483646), u)
	a = m.M
	if p == u {
		q = d
		r = u
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	G = 0
	al = m.Env.PyList_Append(m, c, d)
	a = m.M
	if al < G {
		q = d
		r = G
		goto d
	}
	goto b
	goto b
}
func Fn4445(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+104201)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+94629)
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
	m.Env.PyErr_SetString(m, at, ar+104157)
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
	aJ = m.G21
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
	aG = m.G16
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[143])))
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
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, e, l, s, af, ag, ah, t, u, h, v, w, x, ai, o, aj int32
	var i, y, z, ak, al, am, A, b, an, B, ao, ap, aq, c, p, ar int32
	var C, as, at, D, au, av, aw, ax, E, j, F, G, ay, az, q, r int32
	var H, I, J, K, k, L, g, N, O, P, Q, R, S, T, U, d int32
	var V, W, X, Y, Z, n, aa, ab, ac, ad, f int32
	_ = aq
	ae = m.G0
	e = ae - 16
	m.G0 = e
	if l2 == 0 {
		goto e
	}
	l = 0
	s = m.Env.PyDict_Size(m, l2)
	a = m.M
	if s < l {
		f = l
		goto a
	}
	if s == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if ag&4 != 0 {
		goto n
	}
	ah = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if ah == 0 {
		f = l
		goto a
	}
n:
	t = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if t == 0 {
		f = l
		goto a
	}
	h = t
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
p:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ai = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
	o = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ai, o, aj)
	a = m.M
	if i == 0 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		b = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = y + 1
	b = i
f:
	an = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if an != 0 {
		goto r
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 73546
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, B+62705, e)
	a = m.M
	d = 0
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	if d == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	Z = m.G1
	Fn4666(m, Z+41876, 82, Z+3647)
	a = m.M
	n = 0
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		f = n
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		f = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = n
a:
	m.G0 = e + 16
	return f
e:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		h = u
		goto o
	}
	f = 0
	goto a
q:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto t
	}
	ak = m.G22
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_GivenExceptionMatches(m, z, al)
	a = m.M
	if am == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
t:
	A = Fn4668(m, o)
	a = m.M
	if A == 0 {
		goto b
	}
	b = A
	goto f
r:
	c = m.Env.PyDict_Copy(m, h)
	a = m.M
	if c == 0 {
		d = 0
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+4))
	C = *(*int32)(unsafe.Add(a, uint32(ar)+64))
	if C == 0 {
		goto u
	}
	as = m.G1
	at = m.Env.Py_EnterRecursiveCall(m, as+12782)
	a = m.M
	if at != 0 {
		d = c
		goto c
	}
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, p, l1, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if D != 0 {
		j = D
		goto i
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au != 0 {
		d = c
		goto c
	}
	av = m.G1
	aw = m.G20
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	m.Env.PyErr_SetString(m, ax, av+51519)
	a = m.M
	d = c
	goto c
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = m.G12
	if ay == az {
		goto v
	}
	k = b
	L = e + 12
	g = 0
	N = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	O = Fn4659(m, k, L, N)
	a = m.M
	if g == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	if O != 0 {
		n = O
		goto s
	}
	goto b
u:
	E = m.Env.PyObject_Call(m, p, l1, c)
	a = m.M
	if E == 0 {
		d = c
		goto c
	}
	j = E
	goto i
v:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I + 1
y:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
m:
	k = q
	L = e + 8
	g = r
	N = 2
	goto w
}
func Fn4876(m *base.Module) int32 {
	a := m.M
	var E, b, o, e, f, F, G, H, I, J, K, L, N, O, p, d int32
	var P, Q, R, q, r, S, T, U, V, W, X, Y, s, i, Z, aa int32
	var ab, ac, ad, t, g, ae, af, ag, ah, ai, aj, ak, al, am, u, c int32
	var an, ao, ap, aq, ar, as, v, at, au, av, aw, ax, ay, az, aA, aB int32
	var w, j, aC, aD, aE, aF, aG, x, h, aH, aI, aJ, aK, aL, aM, y int32
	var z, A, l, B, n, C, D, k int32
	var aN, aO int64
	E = m.G0
	b = E - 96
	m.G0 = b
	o = -1
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		k = o
		goto b
	}
	f = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	p = Fn4891(m, b+28, b+32, L, N, O, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))) = p
	if p == 0 {
		goto a
	}
	d = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	aN = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aN
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	aO = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(aO, int64(32))
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	s = Fn4891(m, b+24, b+32, W, X, Y, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169]))) = s
	if s == 0 {
		goto a
	}
	i = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	t = Fn4891(m, b+20, b+32, ab, ac, ad, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179])))
	u = Fn4891(m, b+16, b+32, ak, al, am, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[180]))) = u
	if u == 0 {
		goto a
	}
	c = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	at = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190])))
	w = Fn4891(m, b+12, b+32, az, aA, aB, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	x = Fn4891(m, b+8, b+32, aE, aF, aG, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	y = Fn4891(m, b+4, b+32, aK, aL, aM, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201]))) = y
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		k = 0
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	l = 0
	if A == l {
		D = l
		goto c
	}
	k = l
b:
	m.G0 = b + 96
	return k
c:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = D
	goto b
a:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		k = o
		goto b
	}
	n = -1
	C = B + n
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		k = n
		goto b
	}
	D = n
	goto c
}
func Fn5001(m *base.Module) int32 {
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
	C = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	D = m.Env.PyObject_GetOptionalAttr(m, C, n, b+108)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204]))) = o
		K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
		p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
		L = m.Env.PyObject_GetOptionalAttr(m, K, p, b+108)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+108))
		if q != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206]))) = q
			T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
			r = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
			U = m.Env.PyObject_GetOptionalAttr(m, T, r, b+108)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+108))
			if s != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208]))) = s
				ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
				t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
				ac = m.Env.PyObject_GetOptionalAttr(m, ab, t, b+108)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+108))
				if u != 0 {
					h = m.G1
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210]))) = u
					aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
					v = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
					ak = m.Env.PyObject_GetOptionalAttr(m, aj, v, b+108)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+108))
					if w != 0 {
						i = m.G1
						*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212]))) = w
						ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
						x = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
						as = m.Env.PyObject_GetOptionalAttr(m, ar, x, b+108)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+108))
						if y != 0 {
							j = m.G1
							*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214]))) = y
							az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
							z = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
							aA = m.Env.PyObject_GetOptionalAttr(m, az, z, b+108)
							a = m.M
							A = *(*int32)(unsafe.Add(a, uint32(b)+108))
							if A != 0 {
								c = m.G1
								k = m.G16
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218]))) = k
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219]))) = A
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220]))) = c + 995280
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221]))) = c + 995096
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222]))) = c + 994996
								d = 0
							} else {
								aB = m.Env.PyErr_Occurred(m)
								a = m.M
								if aB != 0 {
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
									aC = m.G1
									aD = m.G11
									aE = *(*int32)(unsafe.Add(a, uint32(aD)))
									aF = m.Env.PyErr_Format(m, aE, aC+71504, b+96)
									a = m.M
								}
								aG = m.G1
								*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[219]))) = 0
								d = -1
							}
						} else {
							at = m.Env.PyErr_Occurred(m)
							a = m.M
							if at != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								au = m.G1
								av = m.G11
								aw = *(*int32)(unsafe.Add(a, uint32(av)))
								ax = m.Env.PyErr_Format(m, aw, au+71504, b+80)
								a = m.M
							}
							ay = m.G1
							*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[214]))) = 0
							d = -1
						}
					} else {
						al = m.Env.PyErr_Occurred(m)
						a = m.M
						if al != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							am = m.G1
							an = m.G11
							ao = *(*int32)(unsafe.Add(a, uint32(an)))
							ap = m.Env.PyErr_Format(m, ao, am+71504, b+64)
							a = m.M
						}
						aq = m.G1
						*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[212]))) = 0
						d = -1
					}
				} else {
					ad = m.Env.PyErr_Occurred(m)
					a = m.M
					if ad != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						ae = m.G1
						af = m.G11
						ag = *(*int32)(unsafe.Add(a, uint32(af)))
						ah = m.Env.PyErr_Format(m, ag, ae+71504, b+48)
						a = m.M
					}
					ai = m.G1
					*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[210]))) = 0
					d = -1
				}
			} else {
				V = m.Env.PyErr_Occurred(m)
				a = m.M
				if V != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					W = m.G1
					X = m.G11
					Y = *(*int32)(unsafe.Add(a, uint32(X)))
					Z = m.Env.PyErr_Format(m, Y, W+71504, b+32)
					a = m.M
				}
				aa = m.G1
				*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[208]))) = 0
				d = -1
			}
		} else {
			N = m.Env.PyErr_Occurred(m)
			a = m.M
			if N != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
				O = m.G1
				P = m.G11
				Q = *(*int32)(unsafe.Add(a, uint32(P)))
				R = m.Env.PyErr_Format(m, Q, O+71504, b+16)
				a = m.M
			}
			S = m.G1
			*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[206]))) = 0
			d = -1
		}
	} else {
		E = m.Env.PyErr_Occurred(m)
		a = m.M
		if E != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			F = m.G1
			G = m.G11
			H = *(*int32)(unsafe.Add(a, uint32(G)))
			I = m.Env.PyErr_Format(m, H, F+71504, b)
			a = m.M
		}
		J = m.G1
		*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[204]))) = 0
		d = -1
	}
	m.G0 = b + 112
	return d
}
func Fn5517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, z, o, an, ao, ap, f, q, aq, ar, as, at, r, g, s int32
	var t, A, au, av, aw, B, C, D, E, F, h, G, ax, u, ay, k int32
	var H, I, az, aA, aB, J, d, aC, aD, v, w, K, L, N, O, l int32
	var P, Q, i, R, e, S, T, U, V, aE, aF, x, y, W, X, Y int32
	var Z, j, n, aa, ab, ac, ad, ae, af, ag, ah, p, ai, aj, ak, al int32
	var c int32
	_ = ap
	am = m.G0
	b = am - 32
	m.G0 = b
	if l2 < 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74580
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, o+124861, b)
	a = m.M
	c = z
a:
	m.G0 = b + 32
	return c
m:
	if l3 == 0 {
		goto f
	}
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < f {
		c = f
		goto a
	}
	if q == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if ar&4 != 0 {
		r = q
		goto n
	}
	as = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if as == 0 {
		c = f
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	r = at
n:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		c = f
		goto a
	}
	if r < 1 {
		h = g
		goto b
	}
	s = l1 + l2<<2
	t = l3 + 16
	A = r
o:
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = m.Env.PyDict_SetItem(m, g, au, av)
	a = m.M
	if aw <= -1 {
		goto p
	}
	B = 4
	C = A + -1
	if C == 0 {
		h = g
		goto b
	}
	s = s + B
	t = t + B
	A = C
	goto o
g:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	c = ak
	goto a
b:
	G = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[223])))
	u = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[224])))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ax, u, ay)
	a = m.M
	if k == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	d = k
h:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = m.G12
	if aC == aD {
		goto r
	}
	l = d
	P = b + 28
	Q = -2147483648
	i = 0
s:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	e = Fn5407(m, l, P, Q)
	a = m.M
	if i == R {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c:
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto i
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if e == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = m.G12
	if aE == aF {
		goto t
	}
	j = 0
	n = e
	aa = -2147483647
	ab = b + 28
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	ac = Fn5407(m, n, ab, aa)
	a = m.M
	if j == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
e:
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if ac != 0 {
		p = ac
		goto v
	}
d:
	ah = m.G1
	Fn5410(m, ah+74553, 92, ah+2478)
	a = m.M
	p = 0
v:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		c = p
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		c = p
		goto a
	}
	ak = p
	al = h
	goto g
f:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		h = F
		goto b
	}
	c = 0
	goto a
p:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		c = f
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E == 0 {
		ak = f
		al = g
		goto g
	}
	c = f
	goto a
q:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto w
	}
	az = m.G22
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, I, aA)
	a = m.M
	if aB == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
w:
	J = Fn5413(m, u)
	a = m.M
	if J == 0 {
		goto d
	}
	d = J
	goto h
r:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
x:
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
y:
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
	l = v
	P = b + 24
	Q = 1
	i = w
	goto s
t:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < W {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = W + 1
z:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = X + 1
A:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	j = y
	n = x
	aa = 2
	ab = b + 24
	goto u
}
func Fn5571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, p, R, g, u, q, v, S, T, r, U, V, W, X, h int32
	var Y, Z, aa, ab, ac, ad, i, ae, af, ag, c, d, e, f, s, w int32
	var x, y, z, A, B, C, D, t, E, ah, ai, aj, ak, al, j, F int32
	var G, k, H, I, l, J, K, n, L, N, O, o int32
	var P, am, an int64
	_, _, _, _ = X, aa, ag, al
	Q = m.G0
	b = Q - 144
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	p = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	am = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	u = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 26379
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 125320
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, h+124861, b+16)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if k == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if n == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	O = m.G1
	Fn5410(m, O+26352, 583, O+2478)
	a = m.M
	o = 0
f:
	m.G0 = b + 144
	return o
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c != 0 {
		goto p
	}
	t = b + 96 | 4
j:
	E = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 26379
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = m.G15
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, E+109862, b+48)
	a = m.M
	goto a
m:
	ab = m.G1
	ac = Fn5520(m, l3, u, b+96, b+128, l2, g, ab+26379)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ad != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 26379
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 125320
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, i+124861, b+64)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto o
	}
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 26379
	U = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = m.G15
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, r+109862, b)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	S = m.G1
	T = Fn5520(m, l3, u, b+96, b+128, l2, g, S+26379)
	a = m.M
	if T < 0 {
		goto a
	}
	goto i
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d == 0 {
		t = b + 96 | 8
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if e == 0 {
		t = b + 96 | 12
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	s = Fn5572(m, f, c, d, e)
	a = m.M
	if f == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto k
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto l
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		o = s
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		o = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = s
	goto f
}
func Fn6229(m *base.Module) int32 {
	a := m.M
	var V, b, i, W, j, k, X, l, e, Y, Z, n, o, aa, p, f int32
	var ab, ac, q, c, ad, ae, af, ag, r, s, ah, t, u, ai, v, w int32
	var aj, x, d, ak, al, am, y, z, an, A, g, ao, ap, B, C, aq int32
	var D, h, ar, as, E, F, at, G, H, au, I, J, av, K, L, aw int32
	var N, O, ax, P, Q, ay, R, S, az, T, U int32
	V = m.G0
	b = V - 16
	m.G0 = b
	i = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[230]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[232]))) = l
	if l == 0 {
		goto a
	}
	e = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	n = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237]))) = p
	if p == 0 {
		goto a
	}
	f = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240]))) = q
	if q == 0 {
		goto a
	}
	c = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag
	r = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[247]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[249]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[251]))) = x
	if x == 0 {
		goto a
	}
	d = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	y = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[255]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[257]))) = A
	if A == 0 {
		goto a
	}
	g = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[262]))) = D
	if D == 0 {
		goto a
	}
	h = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[267]))) = G
	if G == 0 {
		goto a
	}
	H = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	I = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[269]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	K = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[271]))) = K
	if K == 0 {
		goto a
	}
	L = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	N = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[273]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[275]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[277]))) = R
	if R == 0 {
		goto a
	}
	S = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	T = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[279]))) = T
	if T != 0 {
		U = 0
		goto b
	}
a:
	U = -1
b:
	m.G0 = b + 16
	return U
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ab, b, j, ac, k, v, e, w, ad, ae, af, ag, x, ah, ai int32
	var aj, y, ak, al, z, am, A, B, C, D, h, E, F, an, ao, p int32
	var q, G, H, ap, l, n, i, r, s, c, I, J, aq, o, ar, K int32
	var L, as, N, t, at, O, au, av, d, aw, ax, ay, az, P, Q, R int32
	var S, aA, T, aB, U, aC, V, aD, aE, aF, W, aG, X, aH, Y, aI int32
	var aJ, f, aK, aL, Z, g, aa int32
	_, _ = af, aj
	u = 0
	ab = m.G0
	b = ab - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ac != 0 {
		aa = u
		goto j
	}
	k = 0
	if l2 == k {
		f = k
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	e = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e != 0 {
		goto k
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 117444
	ad = m.G41
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, w+9038, b)
	a = m.M
	f = v
a:
	Fn6522(m, f)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn6522(m, aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aL == 0 {
		g = k
		goto b
	}
	Z = m.G1
	Fn6678(m)
	a = m.M
	Fn6546(m, Z+35888, 352, Z+2985)
	a = m.M
	g = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6557(m, l0)
	a = m.M
	aa = g
j:
	m.G0 = b + 32
	return aa
k:
	ag = m.G5
	if e == ag {
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 23007
		ah = m.G4
		ai = *(*int32)(unsafe.Add(a, uint32(ah)))
		aj = m.Env.PyErr_Format(m, ai, x+125025, b+16)
		a = m.M
		f = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = m.G16
	al = m.G1
	if y == ak {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[280])))
	am = m.G35
	if y != am {
		goto m
	}
l:
	A = m.Env.PyDict_Size(m, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B <= 1073741823 {
		goto n
	}
	i = e
	r = 1
	s = A
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i != 0 {
		c = i
		I = r
		J = s
		goto f
	}
	f = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
o:
	aq = Fn6665(m, c, J, b+24, 0, b+20, I)
	a = m.M
	switch aq + 1 {
	case 0:
		f = c
		goto a
	case 1:
		goto p
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ar
	if o == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	as = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[281])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	O = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if O == 0 {
		goto q
	}
	au = m.T0[O].(func(*base.Module, int32, int32) int32)(m, t, N)
	a = m.M
	d = au
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		f = c
		goto a
	}
	aw = m.G18
	if d == aw {
		goto g
	}
	ax = m.G17
	if d == ax {
		goto g
	}
	ay = m.G5
	if d != ay {
		goto s
	}
g:
	az = m.G18
	Q = base.B2i32(d == az)
t:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if Q != 0 {
		goto o
	}
	aA = m.G17
	T = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < T {
		goto u
	}
	aB = m.G17
	*(*int32)(unsafe.Add(a, uint32(aB))) = T + 1
u:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = m.G17
	if 1073741823 < U {
		g = aC
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	aD = m.G17
	if V != 0 {
		g = aD
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = m.G17
	g = aE
	goto b
i:
	c = h
	I = D
	J = 0
	goto f
m:
	if z == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = 0
	h = m.Env.PyObject_VectorcallMethod(m, z, b+28, int32(-2147483647), D)
	a = m.M
	if h != 0 {
		goto w
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	f = E
	goto a
n:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B + C
	i = e
	r = C
	s = A
	goto e
c:
	i = l
	r = 0
	s = n
	goto e
v:
	ap = m.Env.PyObject_GetIter(m, e)
	a = m.M
	l = ap
	n = 0
	goto c
w:
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = m.G13
	if F == an {
		goto i
	}
	ao = m.G14
	if F == ao {
		goto i
	}
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	q = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		l = p
		n = q
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		l = p
		n = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = p
	n = q
	goto c
p:
	aF = m.G18
	W = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < W {
		goto x
	}
	aG = m.G18
	*(*int32)(unsafe.Add(a, uint32(aG))) = W + 1
x:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = m.G18
	if 1073741823 < X {
		g = aH
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aI = m.G18
	if Y != 0 {
		g = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = m.G18
	g = aJ
	goto b
q:
	av = m.Env.PyObject_GetAttr(m, t, N)
	a = m.M
	d = av
	goto r
s:
	P = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if P < 0 {
		f = c
		goto a
	}
	Q = P
	goto t
}
func Fn7091(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, h, G, H, I, J, K, L, N, r, i, O, P int32
	var Q, R, S, T, s, d, U, V, W, X, Y, Z, aa, ab, t, e int32
	var ac, ad, ae, af, ag, ah, ai, aj, u, f, ak, al, am, an, ao, ap int32
	var aq, ar, v, k, as, at, au, av, aw, w, j, ax, ay, az, aA, aB int32
	var aC, x, l, aD, aE, aF, aG, aH, y, g, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, z, A, B, o, C, p, D, E, n int32
	F = m.G0
	b = F - 64
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	h = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[286])))
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	r = Fn7105(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289]))) = r
	if r == 0 {
		goto a
	}
	i = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[292])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	s = Fn7105(m, b+40, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[286])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[299])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[300])))
	t = Fn7105(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
	u = Fn7105(m, b+32, b+48, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292])))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	v = Fn7105(m, b+28, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312]))) = v
	if v == 0 {
		goto a
	}
	k = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[286])))
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[314])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[315])))
	w = Fn7105(m, b+24, b+48, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[316]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[286])))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303])))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[318])))
	x = Fn7105(m, b+20, b+48, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[319]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286])))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[321])))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[322])))
	y = Fn7105(m, b+16, b+48, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[323]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[299])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[327])))
	z = Fn7105(m, b+12, b+48, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[328]))) = z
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
	m.G0 = b + 64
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
func Fn7460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, B, aa, j, C, q, D, r, E, s, ab, ac, t, F, u int32
	var G, k, ad, ae, af, v, ag, ah, H, w, x, I, ai, J, K, y int32
	var f, g, aj, ak, al, am, L, an, d, c, N, O, P, z, A, l int32
	var Q, R, e, S, T, h, n, ao, ap, aq, o, U, V, p, W, X int32
	var Y, i int32
	var ar int64
	_, _ = af, aq
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	ar = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 62841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27635
	ad = m.G15
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, k+124861, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Y = m.G1
	Fn7353(m, Y+62815, 373, Y+2057)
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
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 62841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, n+124861, b+32)
	a = m.M
	goto b
o:
	h = f + 2
	goto a
p:
	h = f + 3
	goto a
e:
	an = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an == c {
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N < 1073741824 {
		P = N
		z = c
		goto j
	}
	A = c
r:
	if c == 0 {
		e = A
		goto g
	}
	l = A
s:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		e = l
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
g:
	if d == 0 {
		i = e
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		i = e
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = e
	goto d
k:
	H = (2 - l2) & 3
	if H == 0 {
		y = l2
		goto t
	}
	w = l2
	x = b + 72 + l2<<2
	I = H
u:
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if ai == 0 {
		h = w
		goto a
	}
	J = w + 1
	K = I + -1
	if K != 0 {
		w = J
		x = x + 4
		I = K
		goto u
	}
	y = J
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = y
	g = b + 72 + y<<2
v:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj == 0 {
		h = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ak != 0 {
		goto w
	}
	h = f + 1
	goto a
l:
	v = 0
	ag = m.G1
	ah = Fn7404(m, l3, C, b+56, v, b+72, l2, j, ag+62841, v)
	a = m.M
	if ah < v {
		goto b
	}
	goto k
h:
	if l2 != 2 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	ab = m.G1
	ac = Fn7404(m, l3, C, b+56, s, b+72, l2, j, ab+62841, s)
	a = m.M
	if ac < s {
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
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
w:
	al = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if al == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if am == 0 {
		goto p
	}
	L = f + 4
	if L != 2 {
		f = L
		g = g + 16
		goto v
	}
	goto e
j:
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
	A = z
	goto r
q:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		l = d
		goto s
	}
	P = O
	z = d
	goto j
}
func Fn8114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Q, b, R, p, q, v, S, T, f, j, U, V, W, k, w int32
	var c, x, X, Y, y, r, z, l, Z, aa, ab, A, B, C, D, ac int32
	var ad, ae, af, ag, ah, ai, aj, h, g, ak, al, d, E, F, am, an int32
	var G, H, I, s, t, n, J, K, L, e, o, N, O, P, i int32
	var ao int64
	var ap float64
	_, _ = W, ab
	u = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	R = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == u {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 113047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125320
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+124861, b)
	a = m.M
a:
	P = m.G1
	Fn7921(m, P+113001, 440, P+2740)
	a = m.M
	i = 0
d:
	m.G0 = b + 64
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		i = e
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		i = e
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = e
	goto d
c:
	L = m.G1
	Fn7921(m, L+113001, 452, L+2740)
	a = m.M
	e = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	d = Fn7914(m, al, b+60, -2147483647)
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
	if d == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = m.G26
	if am != an {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G <= 1073741823 {
		goto o
	}
	e = d
	goto b
e:
	if h == 0 {
		goto c
	}
	g = h
	goto f
p:
	ah = m.G10
	if x != ah {
		goto q
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ai = m.Env.PyFloat_FromDouble(m, base.F64_mul(ap, float64(255)))
	a = m.M
	h = ai
	goto e
r:
	if r&-8 != 8 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r&2 != 0 {
		goto t
	}
	D = C
u:
	ac = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(D)*255)
	a = m.M
	h = ac
	goto e
v:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = m.G26
	Y = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[332])))
	if x != X {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&1 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		g = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	g = c
	goto f
h:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = k
	goto g
i:
	S = m.G1
	T = Fn8050(m, l3, l1+l2<<2, b+56, b+52, l2, p, S+113047)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < 0 {
		goto v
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 113047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125320
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, j+124861, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto i
s:
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	h = ag
	goto e
t:
	D = 0 - C
	goto u
q:
	aj = m.Env.PyNumber_Multiply(m, c, y)
	a = m.M
	h = aj
	goto e
y:
	if 1073741823 < s {
		goto c
	}
	K = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
k:
	if 1073741823 < t {
		e = n
		goto b
	}
	J = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = n
	goto b
n:
	I = m.Env.PyNumber_Long(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto y
	}
	t = s
	n = I
	goto k
o:
	H = G + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	t = H
	n = d
	goto k
}
func Fn8382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if W == 0 {
		goto x
	}
	X = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, W, l2)
	a = m.M
	if X != 0 {
		b = X
		goto a
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Y == 0 {
		goto y
	}
	Z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Y, l2)
	a = m.M
	if Z != 0 {
		b = Z
		goto a
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aa == 0 {
		goto z
	}
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if ab != 0 {
		b = ab
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ac == 0 {
		goto A
	}
	ad = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ac, l2)
	a = m.M
	if ad != 0 {
		b = ad
		goto a
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ae == 0 {
		goto B
	}
	af = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ae, l2)
	a = m.M
	if af != 0 {
		b = af
		goto a
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ag == 0 {
		goto C
	}
	ah = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ag, l2)
	a = m.M
	if ah != 0 {
		b = ah
		goto a
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ai == 0 {
		goto D
	}
	aj = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ai, l2)
	a = m.M
	if aj != 0 {
		b = aj
		goto a
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ak == 0 {
		goto E
	}
	al = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ak, l2)
	a = m.M
	if al != 0 {
		b = al
		goto a
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if am == 0 {
		goto F
	}
	an = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, am, l2)
	a = m.M
	if an != 0 {
		b = an
		goto a
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ao == 0 {
		goto G
	}
	ap = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ao, l2)
	a = m.M
	if ap != 0 {
		b = ap
		goto a
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aq == 0 {
		goto H
	}
	ar = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aq, l2)
	a = m.M
	if ar != 0 {
		b = ar
		goto a
	}
H:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if as == 0 {
		goto I
	}
	at = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, as, l2)
	a = m.M
	if at != 0 {
		b = at
		goto a
	}
I:
	b = 0
a:
	return b
}
func Fn8388(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if J == 0 {
		goto r
	}
	K = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, J, l2)
	a = m.M
	if K != 0 {
		b = K
		goto a
	}
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if L == 0 {
		goto s
	}
	N = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, L, l2)
	a = m.M
	if N != 0 {
		b = N
		goto a
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if O == 0 {
		goto t
	}
	P = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, O, l2)
	a = m.M
	if P != 0 {
		b = P
		goto a
	}
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if Q == 0 {
		goto u
	}
	R = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Q, l2)
	a = m.M
	if R != 0 {
		b = R
		goto a
	}
u:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if S == 0 {
		goto v
	}
	T = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, S, l2)
	a = m.M
	if T != 0 {
		b = T
		goto a
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if U == 0 {
		goto w
	}
	V = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, U, l2)
	a = m.M
	if V != 0 {
		b = V
		goto a
	}
w:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if W == 0 {
		goto x
	}
	X = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, W, l2)
	a = m.M
	if X != 0 {
		b = X
		goto a
	}
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if Y == 0 {
		goto y
	}
	Z = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, Y, l2)
	a = m.M
	if Z != 0 {
		b = Z
		goto a
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if aa == 0 {
		goto z
	}
	ab = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aa, l2)
	a = m.M
	if ab != 0 {
		b = ab
		goto a
	}
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ac == 0 {
		goto A
	}
	ad = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ac, l2)
	a = m.M
	if ad != 0 {
		b = ad
		goto a
	}
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ae == 0 {
		goto B
	}
	af = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ae, l2)
	a = m.M
	if af != 0 {
		b = af
		goto a
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ag == 0 {
		goto C
	}
	ah = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ag, l2)
	a = m.M
	if ah != 0 {
		b = ah
		goto a
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ai == 0 {
		goto D
	}
	aj = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ai, l2)
	a = m.M
	if aj != 0 {
		b = aj
		goto a
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ak == 0 {
		goto E
	}
	al = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ak, l2)
	a = m.M
	if al != 0 {
		b = al
		goto a
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if am == 0 {
		goto F
	}
	an = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, am, l2)
	a = m.M
	if an != 0 {
		b = an
		goto a
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ao == 0 {
		goto G
	}
	ap = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ao, l2)
	a = m.M
	if ap != 0 {
		b = ap
		goto a
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aq == 0 {
		goto H
	}
	ar = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aq, l2)
	a = m.M
	if ar != 0 {
		b = ar
		goto a
	}
H:
	b = 0
a:
	return b
}
func Fn8416(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, o, ag, p, q, c, r, s, ah, t, u, d, v, w, ai int32
	var x, y, e, z, A, aj, B, C, f, D, E, ak, F, G, g, H int32
	var I, al, J, K, h, L, N, am, O, P, i, Q, R, an, S, T int32
	var j, U, V, ao, W, X, k, Y, Z, ap, aa, ab, l, ac, ad, aq int32
	var ae, af int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		ag = m.G5
		*(*int32)(unsafe.Add(a, uint32(ag))) = o + 1
	}
	if b == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < s {
	} else {
		ah = m.G5
		*(*int32)(unsafe.Add(a, uint32(ah))) = s + 1
	}
	if c == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = u
			if u != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
	} else {
		ai = m.G5
		*(*int32)(unsafe.Add(a, uint32(ai))) = w + 1
	}
	if d == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = y
			if y != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
	} else {
		aj = m.G5
		*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
	}
	if e == 0 {
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = C
			if C != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
	} else {
		ak = m.G5
		*(*int32)(unsafe.Add(a, uint32(ak))) = E + 1
	}
	if f == 0 {
	} else {
		F = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = G
			if G != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
	} else {
		al = m.G5
		*(*int32)(unsafe.Add(a, uint32(al))) = I + 1
	}
	if g == 0 {
	} else {
		J = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < J {
		} else {
			K = J + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = K
			if K != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
	} else {
		am = m.G5
		*(*int32)(unsafe.Add(a, uint32(am))) = N + 1
	}
	if h == 0 {
	} else {
		O = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < O {
		} else {
			P = O + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = P
			if P != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
	} else {
		an = m.G5
		*(*int32)(unsafe.Add(a, uint32(an))) = R + 1
	}
	if i == 0 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < S {
		} else {
			T = S + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = T
			if T != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = U
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < V {
	} else {
		ao = m.G5
		*(*int32)(unsafe.Add(a, uint32(ao))) = V + 1
	}
	if j == 0 {
	} else {
		W = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < W {
		} else {
			X = W + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = X
			if X != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
	} else {
		ap = m.G5
		*(*int32)(unsafe.Add(a, uint32(ap))) = Z + 1
	}
	if k == 0 {
	} else {
		aa = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < aa {
		} else {
			ab = aa + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ab
			if ab != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
	} else {
		aq = m.G5
		*(*int32)(unsafe.Add(a, uint32(aq))) = ad + 1
	}
	if l == 0 {
	} else {
		ae = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ae {
		} else {
			af = ae + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = af
			if af != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ab, b, ac, r, s, z, t, ad, ae, d, l, af, ag, ah, n int32
	var A, c, ai, B, aj, C, ak, o, al, am, an, D, E, ao, e, p int32
	var F, ap, u, aq, j, G, H, ar, as, at, I, f, J, K, L, N int32
	var v, O, au, P, av, Q, aw, ax, g, R, S, T, ay, az, aA, q int32
	var U, V, w, x, W, X, h, i, Y, Z, aa, k int32
	var aB int64
	_, _ = ah, an
	y = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ac = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == y {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 71349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 125320
	al = m.G15
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+124861, b)
	a = m.M
a:
	aa = m.G1
	Fn8325(m, aa+71323, 923, aa+2515)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	p = 0
	if e == p {
		x = p
		goto c
	}
	F = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[336])))
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[337])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ap, u, aq)
	a = m.M
	if j == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		f = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	f = j
i:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if e == f {
		goto q
	}
	v = m.G17
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O < 1073741824 {
		V = O
		w = v
		goto l
	}
	h = c
	i = v
d:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		k = i
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		k = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto b
r:
	ao = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	e = ao
	goto h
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
e:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[335])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if C == 0 {
		goto r
	}
	ak = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	e = ak
	goto h
f:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto e
g:
	t = 0
	ad = m.G1
	ae = Fn8451(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, ad+71349, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < t {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 71349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 125320
	af = m.G15
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+124861, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
c:
	Fn8281(m, x)
	a = m.M
	W = m.G1
	Fn8325(m, W+71323, 929, W+2515)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		k = p
		goto b
	}
	h = X
	i = p
	goto d
p:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto v
	}
	ar = m.G22
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_GivenExceptionMatches(m, H, as)
	a = m.M
	if at == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	I = Fn8328(m, u)
	a = m.M
	if I != 0 {
		f = I
		goto i
	}
w:
	x = e
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	h = c
	i = w
	goto d
q:
	au = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[338])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if Q == 0 {
		goto x
	}
	aw = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	g = aw
y:
	R = 0
	if g == R {
		x = R
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ay = m.G5
	az = m.G17
	aA = m.G18
	if g == ay {
		goto z
	}
	q = az
A:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= U {
		h = c
		i = q
		goto d
	}
	V = U
	w = q
	goto l
x:
	ax = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	g = ax
	goto y
z:
	q = aA
	goto A
}
func Fn8968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, x, X, i, y, q, z, r, A, Y, Z, s, B, t, C int32
	var j, aa, ab, ac, ad, ae, D, u, v, E, af, F, G, w, c, d int32
	var ag, ah, ai, aj, H, e, I, ak, al, am, J, K, L, f, k, N int32
	var O, l, P, Q, g, n, an, ao, ap, o, R, S, p, T, U, V int32
	var h int32
	var aq int64
	_, _ = ac, ap
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 83305
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+124861, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	V = m.G1
	Fn8765(m, V+83265, 641, V+3787)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 83305
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+124861, b+32)
	a = m.M
	goto c
o:
	g = c + 2
	goto a
p:
	g = c + 3
	goto a
b:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto g
	}
	I = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[341])))
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[342])))
	am = m.Env.PyDict_SetItem(m, e, ak, al)
	a = m.M
	if -1 < am {
		f = e
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	L = m.G1
	Fn8765(m, L+83265, 650, L+3787)
	a = m.M
	f = 0
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		h = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		h = f
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto r
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
s:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto s
	}
	w = F
r:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		g = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ah != 0 {
		goto u
	}
	g = c + 1
	goto a
l:
	ad = m.G1
	ae = Fn8903(m, l3, y, b+56, b+72, l2, i, ad+83305)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Y = m.G1
	Z = Fn8903(m, l3, y, b+56, b+72, l2, i, Y+83305)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		goto p
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto t
	}
	goto b
	goto b
}
func Fn8969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, x, X, i, y, q, z, r, A, Y, Z, s, B, t, C int32
	var j, aa, ab, ac, ad, ae, D, u, v, E, af, F, G, w, c, d int32
	var ag, ah, ai, aj, H, e, I, ak, al, am, J, K, L, f, k, N int32
	var O, l, P, Q, g, n, an, ao, ap, o, R, S, p, T, U, V int32
	var h int32
	var aq int64
	_, _ = ac, ap
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 80776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+124861, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	V = m.G1
	Fn8765(m, V+80736, 652, V+3787)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 80776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+124861, b+32)
	a = m.M
	goto c
o:
	g = c + 2
	goto a
p:
	g = c + 3
	goto a
b:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto g
	}
	I = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[341])))
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[343])))
	am = m.Env.PyDict_SetItem(m, e, ak, al)
	a = m.M
	if -1 < am {
		f = e
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	L = m.G1
	Fn8765(m, L+80736, 661, L+3787)
	a = m.M
	f = 0
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		h = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		h = f
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto r
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
s:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto s
	}
	w = F
r:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		g = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ah != 0 {
		goto u
	}
	g = c + 1
	goto a
l:
	ad = m.G1
	ae = Fn8903(m, l3, y, b+56, b+72, l2, i, ad+80776)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Y = m.G1
	Z = Fn8903(m, l3, y, b+56, b+72, l2, i, Y+80776)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		goto p
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto t
	}
	goto b
	goto b
}
func Fn9068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, x, X, i, y, q, z, r, A, Y, Z, s, B, t, C int32
	var j, aa, ab, ac, ad, ae, D, u, v, E, af, F, G, w, c, d int32
	var ag, ah, ai, aj, H, e, I, ak, al, am, J, K, L, f, k, N int32
	var O, l, P, Q, g, n, an, ao, ap, o, R, S, p, T, U, V int32
	var h int32
	var aq int64
	_, _ = ac, ap
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 75419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+124861, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	V = m.G1
	Fn8765(m, V+75379, 2349, V+3787)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 75419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27635
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+124861, b+32)
	a = m.M
	goto c
o:
	g = c + 2
	goto a
p:
	g = c + 3
	goto a
b:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto g
	}
	I = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[341])))
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[344])))
	am = m.Env.PyDict_SetItem(m, e, ak, al)
	a = m.M
	if -1 < am {
		f = e
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	L = m.G1
	Fn8765(m, L+75379, 2363, L+3787)
	a = m.M
	f = 0
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		h = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		h = f
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto r
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
s:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto s
	}
	w = F
r:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		g = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ah != 0 {
		goto u
	}
	g = c + 1
	goto a
l:
	ad = m.G1
	ae = Fn8903(m, l3, y, b+56, b+72, l2, i, ad+75419)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Y = m.G1
	Z = Fn8903(m, l3, y, b+56, b+72, l2, i, Y+75419)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		goto p
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto t
	}
	goto b
	goto b
}
func Fn9923(m *base.Module, l0 int32) int32 {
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
	v = m.Env.PyObject_GetAttrString(m, l0, aj+104201)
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
	l = m.Env.PyObject_GetAttrString(m, l0, an+94629)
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
	m.Env.PyErr_SetString(m, at, ar+104157)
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
	aJ = m.G21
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
	aG = m.G16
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
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[345])))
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
func Fn10223(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, s, g, b, e, h, i, t, c, j, k, l, n, o, f, p int32
	var q, r int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(1 < d) {
		s = m.Env.PyList_New(m, int32(0))
		a = m.M
		return s
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = d + -1
	e = m.Env.PyList_New(m, b)
	a = m.M
	if e == 0 {
		return 0
	}
	h = g + 4
	i = b << 2
	if i == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, t, h, i)
b:
	if d == 2 {
		p = 0
		goto c
	}
	c = g + 8
	j = 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o + 1
f:
	f = j + 2
	if b&-2 != f {
		c = c + 8
		j = f
		goto d
	}
	if b&1 == 0 {
		goto a
	}
	p = f
c:
	q = *(*int32)(unsafe.Add(a, uint32(h+p<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
a:
	return e
}
func Fn10480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, Q, b, R, p, q, v, S, T, f, j, U, V, W, k, w int32
	var c, x, X, Y, y, r, z, l, Z, aa, ab, A, B, C, D, ac int32
	var ad, ae, af, ag, ah, ai, aj, h, g, ak, al, d, E, F, am, an int32
	var G, H, I, s, t, n, J, K, L, e, o, N, O, P, i int32
	var ao int64
	var ap float64
	_, _ = W, ab
	u = 0
	Q = m.G0
	b = Q - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	R = m.G1
	ao = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	if l3 == u {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 113047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 125320
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+124861, b)
	a = m.M
a:
	P = m.G1
	Fn10282(m, P+113029, 340, P+2765)
	a = m.M
	i = 0
d:
	m.G0 = b + 64
	return i
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o == 0 {
		i = e
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		i = e
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		i = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = e
	goto d
c:
	L = m.G1
	Fn10282(m, L+113029, 341, L+2765)
	a = m.M
	e = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ak = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	d = Fn10275(m, al, b+60, -2147483647)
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
	if d == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = m.G26
	if am != an {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G <= 1073741823 {
		goto o
	}
	e = d
	goto b
e:
	if h == 0 {
		goto c
	}
	g = h
	goto f
p:
	ah = m.G10
	if x != ah {
		goto q
	}
	ap = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ai = m.Env.PyFloat_FromDouble(m, base.F64_mul(ap, float64(255)))
	a = m.M
	h = ai
	goto e
r:
	if r&-8 != 8 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r&2 != 0 {
		goto t
	}
	D = C
u:
	ac = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(D)*255)
	a = m.M
	h = ac
	goto e
v:
	if f == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = m.G26
	Y = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[347])))
	if x != X {
		goto p
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r&1 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		g = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	g = c
	goto f
h:
	if l2 != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	c = k
	goto g
i:
	S = m.G1
	T = Fn10416(m, l3, l1+l2<<2, b+56, b+52, l2, p, S+113047)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T < 0 {
		goto v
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 113047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 125320
	U = m.G15
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, j+124861, b+32)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto i
s:
	ad = m.G26
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+48))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	h = ag
	goto e
t:
	D = 0 - C
	goto u
q:
	aj = m.Env.PyNumber_Multiply(m, c, y)
	a = m.M
	h = aj
	goto e
y:
	if 1073741823 < s {
		goto c
	}
	K = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
k:
	if 1073741823 < t {
		e = n
		goto b
	}
	J = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		e = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = n
	goto b
n:
	I = m.Env.PyNumber_Long(m, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if I == 0 {
		goto y
	}
	t = s
	n = I
	goto k
o:
	H = G + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	t = H
	n = d
	goto k
}
func Fn10543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[350])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 104148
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
	Fn10502(m, S+103621, 20, S+3312)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 104148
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
	ab = Fn10544(m, l3, y, b+56, t, b+72, l2, g, aa+104148, t)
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
	W = Fn10544(m, l3, y, b+56, q, b+72, l2, g, V+104148, q)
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
func Fn10557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[352])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 70393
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
	Fn10502(m, S+70317, 142, S+3312)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 70393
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
	ab = Fn10544(m, l3, y, b+56, t, b+72, l2, g, aa+70393, t)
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
	W = Fn10544(m, l3, y, b+56, q, b+72, l2, g, V+70393, q)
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
func Fn10717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[353])))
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
	ak = Fn10718(m, B, b+64, l, b+76, aj+94045)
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
	Fn10601(m, ad+88411, 80, ad+2275)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 125320
	av = m.G15
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, g+124861, b+32)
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
	am = Fn10719(m, l3, b+64, b+72, k, d, al+94045, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 125320
	an = m.G15
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, e+124861, b)
	a = m.M
	goto a
}
func Fn10725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[355])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 105264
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
	Fn10601(m, S+105230, 87, S+2275)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 105264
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
	ab = Fn10720(m, l3, y, b+56, t, b+72, l2, g, aa+105264, t)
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
	W = Fn10720(m, l3, y, b+56, q, b+72, l2, g, V+105264, q)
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
func Fn10767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	U = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[357])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 183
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
	Fn10601(m, S+159, 429, S+2275)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 183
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
	ah = m.G17
	I = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < I {
		goto p
	}
	ai = m.G17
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
	aj = m.G17
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		f = aj
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = m.G17
	if 1073741823 < L {
		f = ak
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	al = m.G17
	if N != 0 {
		f = al
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = m.G17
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
	ab = Fn10720(m, l3, y, b+56, t, b+72, l2, g, aa+183, t)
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
	W = Fn10720(m, l3, y, b+56, q, b+72, l2, g, V+183, q)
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
func Fn10780(m *base.Module) int32 {
	a := m.M
	var B, b, o, c, i, C, D, E, F, G, H, p, j, I, J, K int32
	var L, N, O, q, h, P, Q, R, S, T, U, r, g, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, s, d, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, t, e, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, u, f, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var v, w, x, l, y, n, z, A, k int32
	var aO int64
	B = m.G0
	b = B - 64
	m.G0 = b
	o = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		k = o
		goto b
	}
	i = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	E = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[361])))
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[362])))
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[363])))
	p = Fn10792(m, b+28, b+32, F, G, H, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[364]))) = p
	if p == 0 {
		goto a
	}
	j = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	K = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[361])))
	N = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[368])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[369])))
	q = Fn10792(m, b+24, b+32, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[370]))) = q
	if q == 0 {
		goto a
	}
	h = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	aO = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(aO, int64(32))
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[361])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[374])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[375])))
	r = Fn10792(m, b+20, b+32, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[376]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[383])))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[384])))
	s = Fn10792(m, b+16, b+32, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[385]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[388])))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[389])))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	t = Fn10792(m, b+12, b+32, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[391]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[361])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[392])))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[393])))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	u = Fn10792(m, b+8, b+32, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[395]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[361])))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[397])))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[398])))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	v = Fn10792(m, b+4, b+32, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[400]))) = v
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		k = 0
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	l = 0
	if x == l {
		A = l
		goto c
	}
	k = l
b:
	m.G0 = b + 64
	return k
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = A
	goto b
a:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = o
		goto b
	}
	n = -1
	z = y + n
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = n
		goto b
	}
	A = n
	goto c
}
func Fn11178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, y, X, i, z, p, A, q, B, r, Y, Z, s, C, t int32
	var D, j, aa, ab, ac, u, ad, ae, E, v, w, F, af, G, H, x int32
	var c, d, ag, ah, ai, aj, I, ak, J, e, al, K, am, an, f, L int32
	var N, O, k, P, Q, g, l, ao, ap, aq, n, R, S, o, T, U int32
	var V, h int32
	var ar int64
	_, _ = ac, aq
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	ar = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto g
	}
	z = l1 + l2<<2
	switch l2 {
	case 0:
		goto k
	case 1:
		goto h
	case 2:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	aa = m.G15
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+124861, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	V = m.G1
	Fn11051(m, V+103721, 144, V+2158)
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
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 104148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27635
	ao = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, l+124861, b+32)
	a = m.M
	goto b
n:
	g = c + 2
	goto a
o:
	g = c + 3
	goto a
e:
	ak = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[403])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	K = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if K == 0 {
		goto p
	}
	am = m.T0[K].(func(*base.Module, int32, int32) int32)(m, e, J)
	a = m.M
	f = am
q:
	if f != 0 {
		goto r
	}
	L = m.G1
	Fn11051(m, L+103721, 145, L+2158)
	a = m.M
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if k == 0 {
		h = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		h = f
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = f
	goto d
j:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto s
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
t:
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if af == 0 {
		g = v
		goto a
	}
	G = v + 1
	H = F + -1
	if H != 0 {
		v = G
		w = w + 4
		F = H
		goto t
	}
	x = G
s:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = x
	d = b + 72 + x<<2
u:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		g = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ah != 0 {
		goto v
	}
	g = c + 1
	goto a
k:
	u = 0
	ad = m.G1
	ae = Fn11157(m, l3, z, b+56, u, b+72, l2, i, ad+104148, u)
	a = m.M
	if ae < u {
		goto b
	}
	goto j
g:
	if l2 != 2 {
		goto m
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = 0
	Y = m.G1
	Z = Fn11157(m, l3, z, b+56, r, b+72, l2, i, Y+104148, r)
	a = m.M
	if Z < r {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto j
l:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ai == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		goto o
	}
	I = c + 4
	if I != 2 {
		c = I
		d = d + 16
		goto u
	}
	goto e
p:
	an = m.Env.PyObject_GetAttr(m, e, J)
	a = m.M
	f = an
	goto q
}
func Fn11198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 117444
	ak = m.G41
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, v+9038, d)
	a = m.M
a:
	u = 0
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aH == u {
		f = u
		goto b
	}
	ag = m.G1
	Fn11173(m)
	a = m.M
	Fn11051(m, ag+35888, 240, ag+2158)
	a = m.M
	f = u
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11064(m, l0)
	a = m.M
	ah = f
n:
	m.G0 = d + 16
	return ah
o:
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	an = m.G14
	if w == an {
		goto p
	}
	ao = m.G13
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
	ar = m.G14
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
	S = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	c = m.Env.PyObject_VectorcallMethod(m, ax, d+8, int32(-2147483647), S)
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
	ay = m.G18
	if c == ay {
		goto i
	}
	az = m.G17
	if c == az {
		goto i
	}
	aA = m.G5
	if c != aA {
		goto y
	}
i:
	aB = m.G18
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
	aC = m.G18
	Z = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Z {
		goto A
	}
	aD = m.G18
	*(*int32)(unsafe.Add(a, uint32(aD))) = Z + 1
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = m.G18
	if 1073741823 < aa {
		f = aE
		goto b
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	aF = m.G18
	if ab != 0 {
		f = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	aG = m.G18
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
	J = m.G17
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		f = J
		goto b
	}
	L = m.G17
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
	av = Fn11075(m, G, au)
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
func Fn11492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, l, ap, n, A, c, h, B, aq, ar, as, C, at, au, D, E int32
	var F, o, G, av, H, b, p, r, d, aw, ax, I, ay, s, J, t int32
	var K, L, u, v, N, O, az, aA, aB, P, Q, w, R, q, S, T int32
	var aC, U, x, aD, V, aE, aF, i, W, j, X, Y, aG, y, aH, aI int32
	var Z, aa, ab, ac, ad, e, f, g, ae, af, ag, ah, ai, aj, ak, al int32
	var z, aJ, am, k, an int32
	_ = as
	ao = m.G0
	l = ao - 16
	m.G0 = l
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ap != 0 {
		an = 0
		goto o
	}
	if l2 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = 0
	c = m.Env.PyList_New(m, A)
	a = m.M
	if c == A {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if h != 0 {
		goto p
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 117444
	aq = m.G41
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, B+9038, l)
	a = m.M
	ab = 0
q:
	ac = ab
	ad = 0
r:
	e = ac
	f = ad
	g = 0
b:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if e == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	z = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aJ == z {
		k = z
		goto c
	}
	am = m.G1
	Fn11488(m)
	a = m.M
	Fn11392(m, am+35888, 238, am+1743)
	a = m.M
	k = z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11404(m, l0)
	a = m.M
	an = k
o:
	m.G0 = l + 16
	return an
p:
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = m.G14
	if C == at {
		goto s
	}
	au = m.G13
	if C != au {
		goto t
	}
s:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D <= 1073741823 {
		goto u
	}
	b = h
	p = 0
	r = 0
i:
	d = r
j:
	if p != 0 {
		goto v
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = m.G14
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw != ax {
		goto w
	}
	if I <= d {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(ay+d<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if J < 1073741824 {
		L = J
		u = s
		goto k
	}
	v = s
l:
	w = d + 1
	R = v
x:
	q = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = R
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
	aC = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[405])))
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if V == 0 {
		goto y
	}
	aE = m.T0[V].(func(*base.Module, int32, int32) int32)(m, x, U)
	a = m.M
	i = aE
z:
	W = 0
	if i != 0 {
		goto A
	}
	e = b
	f = 0
	g = W
	goto b
t:
	F = 0
	o = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if o != 0 {
		goto B
	}
	ac = 0
	ad = F
	goto r
u:
	*(*int32)(unsafe.Add(a, uint32(h))) = D + 1
	E = 0
	b = h
	p = E
	r = E
	goto i
B:
	G = 0
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	H = *(*int32)(unsafe.Add(a, uint32(av)+112))
	if H == G {
		e = o
		f = F
		g = G
		goto b
	}
	b = o
	p = H
	r = -1
	goto i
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
	N = m.T0[p].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if N != 0 {
		w = d
		R = N
		goto x
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto d
	}
	az = m.G25
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = Fn11415(m, O, aA)
	a = m.M
	if aB == 0 {
		ab = b
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	v = u
	goto l
w:
	if I <= d {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		v = t
		goto l
	}
	L = K
	u = t
	goto k
y:
	aF = m.Env.PyObject_GetAttr(m, x, U)
	a = m.M
	i = aF
	goto z
A:
	j = m.Env.PyObject_Repr(m, i)
	a = m.M
	if j == 0 {
		e = b
		f = 0
		g = i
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
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(aG <= y) {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + 1
		aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
		*(*int32)(unsafe.Add(a, uint32(aH+y<<2))) = j
		d = w
		goto j
	}
	aI = m.Env.PyList_Append(m, c, j)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if aI == 0 {
		d = w
		goto j
	}
	e = b
	f = j
	g = W
	goto b
}
func Fn11744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ac, b, j, ad, k, v, e, w, ae, af, ag, ah, x, ai, aj int32
	var ak, y, al, am, z, an, A, B, C, D, h, E, F, ao, ap, p int32
	var q, G, H, aq, l, n, i, r, s, c, I, J, ar, o, as, K int32
	var L, at, N, t, au, O, av, aw, d, ax, ay, az, aA, P, Q, R int32
	var S, T, aB, U, aC, V, aD, W, aE, aF, aG, X, aH, Y, aI, Z int32
	var aJ, aK, f, aL, aM, aa, g, ab int32
	_, _ = ag, ak
	u = 0
	ac = m.G0
	b = ac - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if ad != 0 {
		ab = u
		goto j
	}
	k = 0
	if l2 == k {
		f = k
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	e = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if e != 0 {
		goto k
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 117444
	ae = m.G41
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, w+9038, b)
	a = m.M
	f = v
a:
	Fn11515(m, f)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn11515(m, aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aM == 0 {
		g = k
		goto b
	}
	aa = m.G1
	Fn11692(m)
	a = m.M
	Fn11546(m, aa+35888, 821, aa+2541)
	a = m.M
	g = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11559(m, l0)
	a = m.M
	ab = g
j:
	m.G0 = b + 32
	return ab
k:
	ah = m.G5
	if e == ah {
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 23007
		ai = m.G4
		aj = *(*int32)(unsafe.Add(a, uint32(ai)))
		ak = m.Env.PyErr_Format(m, aj, x+125025, b+16)
		a = m.M
		f = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = m.G16
	am = m.G1
	if y == al {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[406])))
	an = m.G35
	if y != an {
		goto m
	}
l:
	A = m.Env.PyDict_Size(m, e)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B <= 1073741823 {
		goto n
	}
	i = e
	r = 1
	s = A
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	if i != 0 {
		c = i
		I = r
		J = s
		goto f
	}
	f = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
o:
	ar = Fn11696(m, c, J, b+24, 0, b+20, I)
	a = m.M
	switch ar + 1 {
	case 0:
		f = c
		goto a
	case 1:
		goto p
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = as
	if o == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	at = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[407])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(t)+4))
	O = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if O == 0 {
		goto q
	}
	av = m.T0[O].(func(*base.Module, int32, int32) int32)(m, t, N)
	a = m.M
	d = av
r:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d == 0 {
		f = c
		goto a
	}
	ax = m.G18
	if d == ax {
		goto g
	}
	ay = m.G17
	if d == ay {
		goto g
	}
	az = m.G5
	if d != az {
		goto s
	}
g:
	aA = m.G18
	Q = base.B2i32(d == aA)
t:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto h
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	if Q == T {
		goto o
	}
	aB = m.G18
	U = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < U {
		goto u
	}
	aC = m.G18
	*(*int32)(unsafe.Add(a, uint32(aC))) = U + 1
u:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = m.G18
	if 1073741823 < V {
		g = aD
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	aE = m.G18
	if W != 0 {
		g = aE
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aF = m.G18
	g = aF
	goto b
i:
	c = h
	I = D
	J = 0
	goto f
m:
	if z == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	D = 0
	h = m.Env.PyObject_VectorcallMethod(m, z, b+28, int32(-2147483647), D)
	a = m.M
	if h != 0 {
		goto w
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	f = E
	goto a
n:
	C = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B + C
	i = e
	r = C
	s = A
	goto e
c:
	i = l
	r = 0
	s = n
	goto e
v:
	aq = m.Env.PyObject_GetIter(m, e)
	a = m.M
	l = aq
	n = 0
	goto c
w:
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ao = m.G13
	if F == ao {
		goto i
	}
	ap = m.G14
	if F == ap {
		goto i
	}
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	q = 0
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		l = p
		n = q
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		l = p
		n = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = p
	n = q
	goto c
p:
	aG = m.G17
	X = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < X {
		goto x
	}
	aH = m.G17
	*(*int32)(unsafe.Add(a, uint32(aH))) = X + 1
x:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = m.G17
	if 1073741823 < Y {
		g = aI
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	aJ = m.G17
	if Z != 0 {
		g = aJ
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aK = m.G17
	g = aK
	goto b
q:
	aw = m.Env.PyObject_GetAttr(m, t, N)
	a = m.M
	d = aw
	goto r
s:
	P = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if P < 0 {
		f = c
		goto a
	}
	Q = P
	goto t
}
