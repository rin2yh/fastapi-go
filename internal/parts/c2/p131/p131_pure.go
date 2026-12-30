//go:build !arm64 && !amd64

package p131

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p130"
	"unsafe"
)

func Fn474(m *base.Module) int32 {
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
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	t = Fn488(m, b+48, b+52, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	u = Fn488(m, b+44, b+52, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11]))) = u
	if u == 0 {
		goto a
	}
	e = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	v = Fn488(m, b+40, b+52, ac, ad, ae, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	w = Fn488(m, b+36, b+52, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = w
	if w == 0 {
		goto a
	}
	l = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[4])))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	x = Fn488(m, b+32, b+52, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25]))) = x
	if x == 0 {
		goto a
	}
	n = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = as
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	au = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	y = Fn488(m, b+28, b+52, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29]))) = y
	if y == 0 {
		goto a
	}
	g = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	z = Fn488(m, b+24, b+52, aA, aB, aC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = z
	if z == 0 {
		goto a
	}
	i = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	A = Fn488(m, b+20, b+52, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[39]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	B = Fn488(m, b+16, b+52, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	C = Fn488(m, b+12, b+52, aR, aS, aT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48]))) = C
	if C == 0 {
		goto a
	}
	k = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	D = Fn488(m, b+8, b+52, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53]))) = D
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
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	au = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 99666
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, g+122245, b)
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
	Fn487(m, ab+99557, 11, ab+1194)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 99666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27185
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, k+122245, b+32)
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
	ap = m.G17
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn533(m, aq)
	a = m.M
	O = m.G1
	Fn487(m, O+99557, 12, O+1194)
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
	aj = Fn532(m, l3, B, b+64, b+80, l2, f, ai+99666, J)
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
	ae = Fn532(m, l3, B, b+64, b+80, l2, f, ad+99666, F)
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
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 54049
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+122245, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn564(m, ab+53928, 21, ab+1142)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 54049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+122245, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[58])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn564(m, S+53928, 28, S+1142)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn605(m, l3, z, b+56, b+72, l2, k, aj+54049)
	a = m.M
	if ak < 0 {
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
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn605(m, l3, z, b+56, b+72, l2, k, ae+54049)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11551
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+122245, b)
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
	Fn1256(m, aa+11378, 20, aa+2682)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 11551
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+122245, b+32)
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
	ai = Fn1307(m, l3, C, b+64, b+80, l2, g, ah+11551)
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
	ad = Fn1307(m, l3, C, b+64, b+80, l2, g, ac+11551)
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
func Fn1463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aL = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 23523
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, p+122245, b)
	a = m.M
a:
	ag = m.G1
	Fn1351(m, ag+23498, 142, ag+4081)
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
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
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
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[63])))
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
	U = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[66])))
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
	D = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[63])))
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
	ak = Fn1453(m, l3, l1+l2<<2, b+64, w, b+76, l2, u, aj+23523, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 23523
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122704
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+122245, b+32)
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
	Fn1322(m, r)
	a = m.M
	Fn1322(m, s)
	a = m.M
	ac = m.G1
	Fn1351(m, ac+23498, t, ac+4081)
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
	ax = m.G13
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
	K = Fn1354(m, y)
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
	z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[67])))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Y {
		f = c
		g = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Y + 1
	aJ = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[67])))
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
func Fn1800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 58845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+122245, b)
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
	Fn1707(m, aa+58815, 96, aa+3009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 58845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+122245, b+32)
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
	ai = Fn1792(m, l3, C, b+64, b+80, l2, g, ah+58845)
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
	ad = Fn1792(m, l3, C, b+64, b+80, l2, g, ac+58845)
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
func Fn1824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 100298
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
	Fn1707(m, ab+100068, 271, ab+3009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 100298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[72])))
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
	ak = Fn1792(m, l3, z, b+56, b+72, l2, l, aj+100298)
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
	af = Fn1792(m, l3, z, b+56, b+72, l2, l, ae+100298)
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
	Fn1684(m, c)
	a = m.M
	S = m.G1
	Fn1707(m, S+100068, 272, S+3009)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn1715(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn1716(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn1873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 58845
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+122245, b)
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
	Fn1707(m, aa+58759, 544, aa+3009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 58845
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+122245, b+32)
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
	ai = Fn1792(m, l3, C, b+64, b+80, l2, g, ah+58845)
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
	ad = Fn1792(m, l3, C, b+64, b+80, l2, g, ac+58845)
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
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, w, ac, p, q, x, r, ad, ae, y, af, z, ag, A, s int32
	var ah, i, ai, aj, ak, j, B, C, t, D, al, E, am, F, f, c int32
	var u, G, v, an, e, H, ao, ap, d, I, J, K, L, aq, N, ar int32
	var O, as, k, at, au, av, l, P, Q, R, aw, h, n, S, T, U int32
	var V, W, g, X, Y, Z, aa, o int32
	var ax int64
	_, _ = ak, av
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	ax = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	if l3 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto d
	}
	if p == 0 {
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 19527
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 122704
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, k+122245, b)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	R = m.G1
	Fn2709(m, R+19513, 734, R+4148)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
c:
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
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Z {
		o = g
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		o = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = g
	goto f
a:
	W = m.G1
	Fn2709(m, W+19513, 736, W+4148)
	a = m.M
	g = 0
	goto c
k:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto a
q:
	if 1073741823 < v {
		goto a
	}
	U = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto a
	}
	V = c
	goto k
l:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if h == 0 {
		goto r
	}
	if 1073741823 < n {
		g = h
		goto c
	}
	S = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		g = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = h
	goto c
s:
	aw = m.Env.PyObject_GetAttr(m, d, N)
	a = m.M
	h = aw
	goto l
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		v = u
		goto t
	}
	G = u + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	v = G
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[75])))
	if e == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
u:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[76])))
	d = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483647), e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto m
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto n
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if d == 0 {
		goto a
	}
	aq = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[77])))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if O == 0 {
		goto s
	}
	as = m.T0[O].(func(*base.Module, int32, int32) int32)(m, d, N)
	a = m.M
	h = as
	goto l
h:
	if l2 != 1 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	al = m.G22
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < E {
		goto w
	}
	am = m.G22
	*(*int32)(unsafe.Add(a, uint32(am))) = E + 1
w:
	F = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	f = F
	goto g
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	r = 0
	ad = m.G1
	ae = Fn2835(m, l3, l1+l2<<2, b+56, r, b+72, l2, p, ad+19527, r)
	a = m.M
	if ae < r {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y != 0 {
		s = y
		goto x
	}
	af = m.G22
	z = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < z {
		goto y
	}
	ag = m.G22
	*(*int32)(unsafe.Add(a, uint32(ag))) = z + 1
y:
	A = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	s = A
x:
	if l2 != 0 {
		f = s
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah != 0 {
		f = s
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 19527
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 122704
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, i+122245, b+32)
	a = m.M
	goto d
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < x {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = x + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	goto i
r:
	if 1073741823 < n {
		goto a
	}
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T == 0 {
		V = d
		goto k
	}
	goto a
	goto a
}
func Fn3003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ag, b, ah, r, s, z, t, ai, aj, e, k, ak, al, am, l int32
	var A, u, B, an, v, ao, h, C, n, ap, aq, ar, D, E, F, as int32
	var at, au, G, c, av, H, aw, I, ax, ay, d, o, J, az, aA, w int32
	var x, K, L, N, O, i, f, P, Q, R, p, S, T, U, V, W int32
	var X, Y, Z, aa, ab, ac, g, q, ad, ae, af, j int32
	var aB int64
	_, _ = am, ar
	y = 0
	ag = m.G0
	b = ag - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	ah = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 38986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 122704
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+122245, b)
	a = m.M
a:
	af = m.G1
	Fn2709(m, af+38973, 1250, af+4148)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if q == 0 {
		j = g
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		j = g
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = g
	goto c
b:
	ac = m.G1
	Fn2709(m, ac+38973, 1254, ac+4148)
	a = m.M
	g = 0
	goto d
e:
	av = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[81])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if I == 0 {
		goto p
	}
	ax = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	d = ax
q:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto r
	}
	if 1073741823 < o {
		goto j
	}
	J = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = m.G27
	if az == aA {
		goto s
	}
	i = d
	f = 0
	P = b + 60
	Q = -2147483647
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	R = 0
	p = Fn2720(m, i, P, Q, R)
	a = m.M
	if f == R {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if p == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		g = Y
		goto d
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	g = aa
	goto d
u:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto v
	}
	as = m.G13
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = m.Env.PyErr_GivenExceptionMatches(m, F, at)
	a = m.M
	if au == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	G = Fn2728(m, v)
	a = m.M
	if G == 0 {
		goto b
	}
	c = G
	goto e
w:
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
	an = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[79])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[80])))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, an, v, ao)
	a = m.M
	if h == 0 {
		goto u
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
		goto o
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	u = l
	goto g
i:
	t = 0
	ai = m.G1
	aj = Fn2835(m, l3, l1+l2<<2, b+56, t, b+52, l2, r, ai+38986, t)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aj < t {
		goto w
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 38986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+122245, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	goto i
p:
	ay = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	d = ay
	goto q
r:
	if 1073741823 < o {
		goto b
	}
	ab = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
s:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
z:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
A:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto m
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	i = w
	f = x
	P = b + 56
	Q = 2
	goto t
}
func Fn3290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ae, b, af, s, t, y, u, ag, ah, e, n, ai, aj, ak, o int32
	var z, c, A, B, al, am, d, C, D, E, p, F, an, G, H, f int32
	var ao, q, ap, aq, ar, I, J, as, K, L, N, O, P, g, Q, at int32
	var j, au, av, aw, ax, ay, r, R, S, T, U, k, V, W, X, Y int32
	var Z, aa, v, ab, h, i, ac, ad, l int32
	var az, w int64
	_, _, _ = ak, ao, ar
	x = 0
	ae = m.G0
	b = ae - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	af = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 38965
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122704
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+122245, b)
	a = m.M
a:
	P = m.G1
	Fn3186(m, P+38938, 72, P+2222)
	a = m.M
	l = 0
b:
	m.G0 = b + 64
	return l
c:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		l = i
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		l = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = i
	goto b
d:
	aa = m.G1
	Fn3186(m, aa+38938, 74, aa+2222)
	a = m.M
	v = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab == v {
		l = v
		goto b
	}
	h = ab
	i = v
	goto c
e:
	V = m.G1
	Fn3186(m, V+33446, 74, V+2222)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < W {
		goto i
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if X != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
p:
	at = m.G2
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	r = Fn3292(m, au, at+1684, av, g, aw, ax, ay)
	a = m.M
	if r == 0 {
		k = g
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		h = c
		i = r
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		h = c
		i = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = c
	i = r
	goto c
l:
	as = *(*int32)(unsafe.Add(a, uint32(p)+152))
	K = m.T0[as].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if K != 0 {
		g = K
		goto j
	}
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		k = L
		goto e
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	k = O
	goto e
q:
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
r:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, am, b+56, int32(-2147483647), B)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto d
	}
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[84])))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[85])))
	if F < 1 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if an != 28 {
		goto l
	}
	G = m.G1
	H = F + -1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[85]))) = H
	f = *(*int32)(unsafe.Add(a, uint32(G+922356+H<<2)+1504))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	ao = m.Env.PyObject_Init(m, f, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	g = f
	goto j
g:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto f
h:
	u = 0
	ag = m.G1
	ah = Fn3269(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ag+38965, u)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah < u {
		goto q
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 38965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122704
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, n+122245, b+32)
	a = m.M
	goto a
n:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
}
func Fn3467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, b, w, ae, j, x, p, y, q, z, af, ag, r, A, s, B int32
	var k, ah, ai, aj, ak, al, C, t, u, D, am, E, F, v, d, e int32
	var an, ao, ap, aq, G, ar, H, f, c, as, I, at, au, J, K, av int32
	var L, aw, N, ax, ay, az, aA, O, P, Q, R, S, T, g, U, V int32
	var W, X, h, l, aB, aC, aD, n, Y, Z, o, aa, ab, ac, i int32
	var aE int64
	_, _ = aj, aD
	ad = m.G0
	b = ad - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aE = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aE
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, k+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	ac = m.G1
	Fn3370(m, ac+89393, 202, ac+3301)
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
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto c
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, l+122245, b+32)
	a = m.M
	goto b
o:
	h = d + 2
	goto a
p:
	h = d + 3
	goto a
e:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[93])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(as)+76))
	if I == 0 {
		goto q
	}
	at = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, c, H, f)
	a = m.M
	J = at
r:
	K = 0
	if K <= J {
		goto s
	}
	S = 203
t:
	T = m.G1
	Fn3370(m, T+89393, S, T+3301)
	a = m.M
	g = K
i:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if f == 0 {
		i = g
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		i = g
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto u
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
v:
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if am == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto v
	}
	v = E
u:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = v
	e = b + 72 + v<<2
w:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if an == 0 {
		h = d
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ao != 0 {
		goto x
	}
	h = d + 1
	goto a
l:
	ak = m.G1
	al = Fn3462(m, l3, x, b+56, b+72, l2, j, ak+92332)
	a = m.M
	if al < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	af = m.G1
	ag = Fn3462(m, l3, x, b+56, b+72, l2, j, af+92332)
	a = m.M
	if ag < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
x:
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aq == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto w
	}
	goto e
q:
	au = m.Env.PyObject_SetAttr(m, c, H, f)
	a = m.M
	J = au
	goto r
s:
	av = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[94])))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aw)+76))
	if N == 0 {
		goto C
	}
	ax = m.G5
	ay = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, L, ax)
	a = m.M
	O = ay
D:
	if 0 <= O {
		goto E
	}
	S = 204
	goto t
C:
	az = m.G5
	aA = m.Env.PyObject_SetAttr(m, c, L, az)
	a = m.M
	O = aA
	goto D
E:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		g = P
		goto i
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	g = R
	goto i
}
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, X, b, Y, p, q, s, Z, aa, f, i, ab, ac, ad, j, t int32
	var c, u, v, ae, af, e, w, x, y, k, ag, ah, ai, z, A, aj int32
	var ak, B, C, d, al, am, D, l, E, an, ao, ap, F, n, G, H int32
	var aq, I, J, K, L, N, O, P, Q, R, h, S, T, g, U, V int32
	var W, o int32
	var ar int64
	_, _ = ad, ai
	r = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	Y = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == r {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 64103
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 122704
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+122245, b)
	a = m.M
a:
	W = m.G1
	Fn3370(m, W+64085, 1568, W+3301)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		o = g
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = m.G29
	if aj != ak {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	d = e
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = m.G28
	if al != am {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= l {
		goto i
	}
	if l <= D>>1 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(an+l<<2))) = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		h = P
		goto k
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	h = R
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		g = h
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = h
	goto b
v:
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
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
w:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483647), v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto l
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e != 0 {
		goto r
	}
	y = m.G1
	Fn3370(m, y+64085, 1569, y+3301)
	a = m.M
	g = 0
	goto b
f:
	if l2 != 1 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto d
g:
	Z = m.G1
	aa = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, p, Z+64103)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto v
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 64103
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 122704
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+122245, b+32)
	a = m.M
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
m:
	h = 0
	goto k
y:
	L = m.G1
	Fn3370(m, L+64085, 1570, L+3301)
	a = m.M
	goto m
s:
	C = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if C == 0 {
		goto y
	}
	d = C
	goto h
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	K = m.G1
	Fn3370(m, K+64085, 1570, K+3301)
	a = m.M
	goto m
i:
	aq = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aq {
		goto c
	}
	goto n
t:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	F = 0
	n = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483646), F)
	a = m.M
	if n == F {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
}
func Fn3639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, X, b, Y, p, q, s, Z, aa, f, i, ab, ac, ad, j, t int32
	var c, u, v, ae, af, e, w, x, y, k, ag, ah, ai, z, A, aj int32
	var ak, B, C, d, al, am, D, l, E, an, ao, ap, F, n, G, H int32
	var aq, I, J, K, L, N, O, P, Q, R, h, S, T, g, U, V int32
	var W, o int32
	var ar int64
	_, _ = ad, ai
	r = 0
	X = m.G0
	b = X - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	Y = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == r {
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 10660
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 122704
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+122245, b)
	a = m.M
a:
	W = m.G1
	Fn3370(m, W+10642, 1601, W+3301)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
b:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		o = g
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		o = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = g
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = m.G40
	if aj != ak {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		d = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	d = e
h:
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = m.G28
	if al != am {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D <= l {
		goto i
	}
	if l <= D>>1 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l + 1
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(an+l<<2))) = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		h = P
		goto k
	}
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(R))) = Q + 1
	h = R
k:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		g = h
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = h
	goto b
v:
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
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
w:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ae = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, af, b+56, int32(-2147483647), v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto l
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if e != 0 {
		goto r
	}
	y = m.G1
	Fn3370(m, y+10642, 1602, y+3301)
	a = m.M
	g = 0
	goto b
f:
	if l2 != 1 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto d
g:
	Z = m.G1
	aa = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, p, Z+10660)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa < 0 {
		goto v
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 10660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 122704
	ab = m.G10
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_Format(m, ac, i+122245, b+32)
	a = m.M
	goto a
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
m:
	h = 0
	goto k
y:
	L = m.G1
	Fn3370(m, L+10642, 1603, L+3301)
	a = m.M
	goto m
s:
	C = m.Env.PyFrozenSet_New(m, e)
	a = m.M
	if C == 0 {
		goto y
	}
	d = C
	goto h
n:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto o
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	K = m.G1
	Fn3370(m, K+10642, 1603, K+3301)
	a = m.M
	goto m
i:
	aq = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= aq {
		goto c
	}
	goto n
t:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	F = 0
	n = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483646), F)
	a = m.M
	if n == F {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, T, b, U, o, p, s, V, W, f, i, X, Y, Z, j, t int32
	var c, u, v, aa, ab, d, w, x, ac, ad, ae, q, af, k, ag, ah int32
	var ai, y, z, aj, ak, al, am, an, ao, e, A, ap, aq, l, B, C int32
	var D, E, F, G, H, I, J, K, h, L, N, O, P, g, Q, R int32
	var S, n int32
	var ar int64
	_, _ = Z, ai
	r = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	U = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	if l3 == r {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 122704
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+122245, b)
	a = m.M
a:
	S = m.G1
	Fn3370(m, S+52670, 1642, S+3301)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		n = g
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = g
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		g = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		g = h
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = h
	goto b
j:
	K = m.G1
	Fn3370(m, K+52670, J, K+3301)
	a = m.M
	h = 0
	goto e
p:
	I = m.G1
	Fn3370(m, I+52670, 1644, I+3301)
	a = m.M
	g = 0
	goto b
f:
	if e != 0 {
		goto q
	}
	J = 1645
	goto j
r:
	aj = m.G5
	if q != aj {
		goto s
	}
	ak = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	al = Fn3576(m, d, ak)
	a = m.M
	e = al
	goto f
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
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
u:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ab, b+64, int32(-2147483647), v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = m.G28
	ae = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[98])))
	if ac != ad {
		goto r
	}
	af = Fn3575(m, d, q)
	a = m.M
	e = af
	goto f
g:
	if l2 != 1 {
		goto o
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
h:
	V = m.G1
	W = Fn3462(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+52688)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 52688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+122245, b+32)
	a = m.M
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto h
s:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483646), int32(0))
	a = m.M
	e = ao
	goto f
q:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aq, b+64, int32(-2147483645), int32(0))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto l
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		J = 1646
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto m
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto e
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto e
}
func Fn3668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, Z, b, aa, s, t, x, ab, ac, g, l, ad, ae, af, n, y int32
	var j, ag, z, ah, A, ai, o, aj, ak, al, B, C, am, c, an, ao int32
	var D, ap, E, aq, ar, as, at, d, e, au, av, F, p, G, aw, ax int32
	var ay, az, q, H, I, J, K, L, N, O, u, v, P, h, i, Q int32
	var R, S, T, U, V, f, r, W, X, Y, k int32
	var aA int64
	_, _ = af, al
	w = 0
	Z = m.G0
	b = Z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	aa = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	if l3 == w {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 68126
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, o+122245, b)
	a = m.M
a:
	Y = m.G1
	Fn3370(m, Y+68108, 1803, Y+3301)
	a = m.M
	k = 0
b:
	m.G0 = b + 64
	return k
i:
	if c == 0 {
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = m.G28
	if an != ao {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if D <= ap>>1 {
		goto s
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+E<<2)))
	d = ar
j:
	if d != 0 {
		goto t
	}
	O = 1805
u:
	u = 0
	v = O
k:
	P = m.G1
	Fn3370(m, P+68108, v, P+3301)
	a = m.M
	h = u
	i = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	if h == 0 {
		f = i
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		f = i
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		f = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = i
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		k = f
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		k = f
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		k = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = f
	goto b
v:
	am = m.Env.PyObject_GetAttr(m, j, z)
	a = m.M
	c = am
	goto i
w:
	if g == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[101])))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	if A == 0 {
		goto v
	}
	ai = m.T0[A].(func(*base.Module, int32, int32) int32)(m, j, z)
	a = m.M
	c = ai
	goto i
g:
	if l2 != 1 {
		goto p
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	j = n
	goto f
h:
	ab = m.G1
	ac = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, s, ab+68126)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac < 0 {
		goto w
	}
	if l2 != 0 {
		j = g
		goto f
	}
	if g != 0 {
		j = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, l+122245, b+32)
	a = m.M
	goto a
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = x + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
q:
	N = m.G1
	Fn3370(m, N+68108, 1804, N+3301)
	a = m.M
	f = 0
	goto c
r:
	at = Fn3583(m, c)
	a = m.M
	d = at
	goto j
s:
	as = Fn3582(m, c)
	a = m.M
	d = as
	goto j
t:
	e = Fn3380(m, c, -1, 1)
	a = m.M
	if e == 0 {
		O = 1806
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = m.G28
	if au != av {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F <= p {
		goto n
	}
	if p <= F>>1 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
A:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p + 1
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(aw+p<<2))) = d
d:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		h = e
		i = J
		goto l
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	h = e
	i = L
	goto l
z:
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	q = m.Env.PyObject_VectorcallMethod(m, az, b+56, int32(-2147483646), int32(0))
	a = m.M
	if q != 0 {
		goto B
	}
	u = e
	v = 1807
	goto k
n:
	ax = m.Env.PyList_Append(m, e, d)
	a = m.M
	if 0 <= ax {
		goto d
	}
	u = e
	v = 1807
	goto k
B:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto d
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	if I != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto d
}
func Fn4234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, af, b, ag, w, x, A, y, ah, ai, h, n, aj, ak, al, o int32
	var B, j, C, p, D, am, E, F, d, an, q, ao, ap, aq, G, H int32
	var ar, I, J, K, L, N, e, O, r, s, i, t, as, c, at, P int32
	var u, Q, R, k, S, T, U, V, W, X, Y, Z, aa, ab, f, v int32
	var ac, ad, l int32
	var au, g, ae int64
	_, _, _ = al, an, aq
	z = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ag = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == z {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 26062
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122704
	ao = m.G10
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, q+122245, b)
	a = m.M
a:
	N = m.G1
	Fn4137(m, N+26030, 234, N+2021)
	a = m.M
	l = 0
c:
	m.G0 = b + 80
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		l = f
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ac {
		l = f
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	if ad != 0 {
		l = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	l = f
	goto c
i:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f = ab
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	if s == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	if t == 0 {
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		f = c
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		f = c
		goto b
	}
	aa = e
	ab = c
	goto i
p:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	goto d
e:
	S = m.G1
	Fn4137(m, S+26030, 234, S+2021)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		f = 0
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	V = 0
	if U != 0 {
		f = V
		goto b
	}
	aa = k
	ab = V
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = O + 1
q:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	as = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	c = m.Env.X_PyObject_GC_New(m, as)
	a = m.M
	if c == 0 {
		k = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	at = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at + 2190
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
r:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(u)
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u
	if i == u {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = Q + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	goto d
m:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+152))
	I = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if I != 0 {
		e = I
		goto l
	}
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		k = J
		goto e
	}
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(L))) = K + 1
	k = L
	goto e
t:
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
f:
	C = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[103])))
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
	if D < 1 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if am != 64 {
		goto m
	}
	E = m.G1
	F = D + -1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104]))) = F
	d = *(*int32)(unsafe.Add(a, uint32(E+932756+F<<2)+996))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	an = m.Env.PyObject_Init(m, d, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	e = d
	goto l
g:
	if l2 != 1 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	j = o
	goto f
h:
	y = 0
	ah = m.G1
	ai = Fn4214(m, l3, l1+l2<<2, b+64, y, b+76, l2, w, ah+26062, y)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai < y {
		goto t
	}
	if l2 != 0 {
		j = h
		goto f
	}
	if h != 0 {
		j = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 26062
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122704
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, n+122245, b+32)
	a = m.M
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto h
}
func Fn4550(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, n, I, J, K, L, N, s, g, O, P, Q, R int32
	var S, t, h, T, U, V, W, X, Y, u, f, Z, aa, ab, ac, ad int32
	var ae, af, v, i, ag, ah, ai, aj, ak, al, w, j, am, an, ao, ap int32
	var aq, ar, x, k, as, at, au, av, aw, ax, y, l, ay, az, aA, aB int32
	var aC, aD, z, d, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, A, e, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, B, C int32
	var D, p, E, q, F, G, o int32
	var a2 int64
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
	n = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	L = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112])))
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	s = Fn4562(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114]))) = s
	if s == 0 {
		goto a
	}
	g = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a2
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118])))
	t = Fn4562(m, b+40, b+48, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	u = Fn4562(m, b+36, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	af = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	v = Fn4562(m, b+32, b+48, ad, ae, af, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128]))) = v
	if v == 0 {
		goto a
	}
	i = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	w = Fn4562(m, b+28, b+48, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	x = Fn4562(m, b+24, b+48, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136]))) = x
	if x == 0 {
		goto a
	}
	k = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	y = Fn4562(m, b+20, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	z = Fn4562(m, b+16, b+48, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	A = Fn4562(m, b+12, b+48, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	B = Fn4562(m, b+8, b+48, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164]))) = B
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
func Fn4822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, T, b, U, p, q, s, V, W, g, j, X, Y, Z, k, t int32
	var c, u, v, aa, ab, d, w, x, ac, ad, ae, af, l, ag, ah, ai int32
	var y, z, A, B, h, C, D, E, aj, ak, e, F, G, al, am, an int32
	var ao, H, I, J, K, ap, aq, i, L, n, N, O, P, f, Q, R int32
	var S, o int32
	var ar int64
	_, _ = Z, ai
	r = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	U = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	if l3 == r {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 63042
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+122245, b)
	a = m.M
b:
	S = m.G1
	Fn4655(m, S+63015, 867, S+2246)
	a = m.M
	o = 0
e:
	m.G0 = b + 64
	return o
a:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		o = f
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		o = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	goto e
c:
	P = m.G1
	Fn4655(m, P+63015, 868, P+2246)
	a = m.M
	f = 0
	goto a
h:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	if O != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if B == 0 {
		goto r
	}
	if 1073741823 < h {
		goto j
	}
	C = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
s:
	E = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ak, b+56, int32(-2147483646), int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if e == 0 {
		goto c
	}
	al = m.G22
	if e == al {
		goto l
	}
	am = m.G21
	if e == am {
		goto l
	}
	an = m.G5
	if e != an {
		goto t
	}
l:
	ao = m.G22
	I = base.B2i32(e == ao)
u:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto m
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	ap = m.G22
	aq = m.G21
	if I != 0 {
		goto v
	}
	i = ap
w:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		f = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	f = i
	goto a
x:
	A = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if A < 0 {
		n = d
		goto h
	}
	B = A
	goto i
y:
	if g == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
z:
	v = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ab, b+56, int32(-2147483646), int32(0))
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto n
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		goto c
	}
	ac = m.G22
	if d == ac {
		goto o
	}
	ad = m.G21
	if d == ad {
		goto o
	}
	ae = m.G5
	if d != ae {
		goto x
	}
o:
	af = m.G22
	B = base.B2i32(d == af)
	goto i
f:
	if l2 != 1 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < t {
		c = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	c = k
	goto d
g:
	V = m.G1
	W = Fn4764(m, l3, l1+l2<<2, b+56, b+52, l2, p, V+63042)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if W < 0 {
		goto y
	}
	if l2 != 0 {
		c = g
		goto d
	}
	if g != 0 {
		c = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 63042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	X = m.G10
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, j+122245, b+32)
	a = m.M
	goto b
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
t:
	H = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if H < 0 {
		n = e
		goto h
	}
	I = H
	goto u
r:
	if 1073741823 < h {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	if h == 1073741823 {
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = d
	goto a
v:
	i = aq
	goto w
}
func Fn5152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, x, aa, i, y, q, z, r, A, ab, ac, s, B, t, C int32
	var j, ad, ae, af, ag, ah, D, u, v, E, ai, F, G, w, d, e int32
	var aj, ak, al, am, H, an, c, I, ao, ap, aq, J, K, ar, as, L int32
	var N, O, P, f, k, Q, R, l, S, T, g, n, at, au, av, o int32
	var U, V, p, W, X, Y, h int32
	var aw int64
	_, _, _ = af, aq, av
	Z = m.G0
	b = Z - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	aw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 42307
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 27185
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, j+122245, b+16)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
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
	Fn4944(m, Y+42011, 178, Y+3579)
	a = m.M
	h = 0
d:
	m.G0 = b + 96
	return h
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n + 42307
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + 27185
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, n+122245, b+48)
	a = m.M
	goto b
p:
	g = d + 2
	goto a
q:
	g = d + 3
	goto a
e:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if c != 0 {
		goto r
	}
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 84287
	ao = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, I+61685, b)
	a = m.M
j:
	P = m.G1
	Fn4944(m, P+42011, 179, P+3579)
	a = m.M
	f = 0
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if l == 0 {
		h = f
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		h = f
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto d
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto t
	}
	u = l2
	v = b + 88 + l2<<2
	E = D
u:
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if ai == 0 {
		g = u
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
	e = b + 88 + w<<2
v:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if aj == 0 {
		g = d
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if ak != 0 {
		goto w
	}
	g = d + 1
	goto a
m:
	ag = m.G1
	ah = Fn5146(m, l3, y, b+72, b+88, l2, i, ag+42307)
	a = m.M
	if ah < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	ab = m.G1
	ac = Fn5146(m, l3, y, b+72, b+88, l2, i, ab+42307)
	a = m.M
	if ac < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	goto i
w:
	al = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if al == 0 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if am == 0 {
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
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	L = m.Env.PyObject_VectorcallMethod(m, as, b+72, int32(-2147483647), K)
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
	if L != 0 {
		f = L
		goto s
	}
	goto j
	goto j
}
func Fn5285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ax = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 22090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, h+122245, b)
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
	Fn4944(m, aa+22039, 1109, aa+3579)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 22090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	au = m.G10
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, l+122245, b+32)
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
	ai = Fn5146(m, l3, C, b+64, b+80, l2, g, ah+22090)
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
	ad = Fn5146(m, l3, C, b+64, b+80, l2, g, ac+22090)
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
func Fn5389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, Y, b, Z, q, r, z, aa, ab, h, k, ac, ad, ae, l, A int32
	var e, s, af, ag, B, n, ah, ai, aj, C, D, ak, t, E, al, am int32
	var F, G, an, ao, c, H, I, ap, aq, ar, as, J, K, at, u, L int32
	var au, av, v, N, aw, ax, ay, O, az, w, P, aA, aB, aC, x, Q int32
	var aD, aE, R, S, i, o, T, f, g, U, V, d, p, W, X, j int32
	var aF int64
	_, _ = ae, aj
	y = 0
	Y = m.G0
	b = Y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	Z = m.G1
	aF = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aF
	if l3 == y {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 38753
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 122704
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, n+122245, b)
	a = m.M
b:
	R = m.G1
	Fn4944(m, R+38717, 2829, R+3579)
	a = m.M
	j = 0
d:
	m.G0 = b + 64
	return j
a:
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == 0 {
		j = d
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		j = d
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = X
	if X != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = d
	goto d
c:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		d = g
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = g
	goto a
e:
	T = m.G1
	Fn4944(m, T+38717, o, T+3579)
	a = m.M
	if i == 0 {
		d = s
		goto a
	}
	f = i
	g = s
	goto c
i:
	i = 0
	o = S
	goto e
n:
	if B != 1 {
		goto o
	}
	ak = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[178])))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[178])))
	d = am
	goto a
p:
	if h == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	s = 0
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[175])))
	B = m.Env.PySequence_Contains(m, e, ag)
	a = m.M
	if s <= B {
		goto n
	}
	S = 2839
	goto i
g:
	if l2 != 1 {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	e = l
	goto f
h:
	aa = m.G1
	ab = Fn5146(m, l3, l1+l2<<2, b+56, b+52, l2, q, aa+38753)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab < 0 {
		goto p
	}
	if l2 != 0 {
		e = h
		goto f
	}
	if h != 0 {
		e = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 38753
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+122245, b+32)
	a = m.M
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = z + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	goto h
o:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
s:
	G = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ao, b+56, int32(-2147483646), int32(0))
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if c == 0 {
		S = 2841
		goto i
	}
	ap = m.G22
	if c == ap {
		goto k
	}
	aq = m.G21
	if c == aq {
		goto k
	}
	ar = m.G5
	if c != ar {
		goto t
	}
k:
	as = m.G22
	K = base.B2i32(c == as)
u:
	if K != 0 {
		goto v
	}
	at = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[179])))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		v = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[179])))
	v = av
w:
	if c != 0 {
		f = c
		g = v
		goto c
	}
	d = v
	goto a
t:
	J = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= J {
		K = J
		goto u
	}
	i = c
	o = 2842
	goto e
v:
	N = 2844
	aw = m.Env.PyObject_Size(m, c)
	a = m.M
	switch aw + 1 {
	case 0:
		i = c
		o = N
		goto e
	default:
	case 2:
		goto x
	}
y:
	aC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[178])))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		f = c
		g = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
	aD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[178])))
	f = c
	g = aE
	goto c
x:
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[180])))
	O = m.Env.PySequence_Contains(m, c, ay)
	a = m.M
	if O < 0 {
		i = c
		o = N
		goto e
	}
	if O != 1 {
		goto y
	}
	az = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[181])))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		f = c
		g = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[181])))
	f = c
	g = aB
	goto c
}
func Fn5393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 56765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+122245, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn4944(m, ab+56716, 2901, ab+3579)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 56765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+122245, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[184])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn4944(m, S+56716, 2903, S+3579)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn5146(m, l3, z, b+56, b+72, l2, k, aj+56765)
	a = m.M
	if ak < 0 {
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
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn5146(m, l3, z, b+56, b+72, l2, k, ae+56765)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[185])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 73665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+122245, b)
	a = m.M
a:
	L = m.G1
	Fn5488(m, L+73620, 114, L+3493)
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
	Fn5488(m, R+73620, 114, R+3493)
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
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
q:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188])))
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190])))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 2990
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
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[186])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[187])))
	if C < 1 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 32 {
		goto m
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[187]))) = E
	g = *(*int32)(unsafe.Add(a, uint32(D+948628+E<<2)+1312))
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
	ah = Fn5583(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+73665)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 73665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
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
func Fn5768(m *base.Module) int32 {
	a := m.M
	var W, b, o, X, p, q, r, s, Y, t, h, Z, aa, u, v, ab int32
	var w, e, ac, ad, ae, x, i, af, ag, y, f, ah, ai, aj, z, j int32
	var ak, al, A, B, am, C, D, an, E, c, ao, ap, aq, ar, as, F int32
	var k, at, au, G, g, av, aw, ax, H, I, ay, J, K, az, L, d int32
	var aA, aB, aC, aD, N, O, P, l, aE, Q, R, aF, S, n, aG, aH int32
	var T, aI, aJ, U, V int32
	var aK, aL, aM, aN int64
	W = m.G0
	b = W - 32
	m.G0 = b
	o = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193]))) = p
	if p == 0 {
		goto a
	}
	q = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[202]))) = w
	if w == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	x = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209]))) = y
	if y == 0 {
		goto a
	}
	f = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	z = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213]))) = z
	if z == 0 {
		goto a
	}
	j = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216]))) = A
	if A == 0 {
		goto a
	}
	B = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	C = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[217]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[219]))) = E
	if E == 0 {
		goto a
	}
	c = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	aL = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aL
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	F = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226]))) = F
	if F == 0 {
		goto a
	}
	k = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228]))) = G
	if G == 0 {
		goto a
	}
	g = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229]))) = H
	if H == 0 {
		goto a
	}
	I = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	J = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[231]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[233]))) = L
	if L == 0 {
		goto a
	}
	d = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	N = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[240]))) = P
	if P == 0 {
		goto a
	}
	l = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	aN = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aN
	Q = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[243]))) = Q
	if Q == 0 {
		goto a
	}
	R = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[245]))) = S
	if S == 0 {
		goto a
	}
	n = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248]))) = T
	if T == 0 {
		goto a
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = m.G1
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[249]))) = U
	if U != 0 {
		V = 0
		goto b
	}
a:
	V = -1
b:
	m.G0 = b + 32
	return V
}
func Fn5900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, F, ak, i, r, G, s, H, I, J, K, j, t int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, e, aK, aL, aM, aN int32
	var aO, o, X, Y, k, Z, p, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G25
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G25
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return int32(uint32(p) >> 31)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto l
	}
	Z = k
m:
	p = Z
	goto d
b:
	return 0
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if e != 0 {
		goto n
	}
	return -1
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	aj = m.G24
	if h != aj {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G24
	if F != ak {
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
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
u:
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
		goto u
	}
	k = x
	goto e
k:
	ac = m.G24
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
	if base.F64_lt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_lt(f, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
y:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if c != 0 {
		goto z
	}
	return -1
x:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto y
z:
	ae = m.G22
	if c == ae {
		goto g
	}
	af = m.G21
	if c == af {
		goto g
	}
	ag = m.G5
	if c != ag {
		goto A
	}
g:
	ah = m.G22
	l = base.B2i32(c == ah)
B:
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
A:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto B
q:
	ap = m.G26
	if h != ap {
		goto C
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G26
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto D
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
D:
	return int32(uint32(S) >> 31)
r:
	an = m.G25
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto E
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_gt(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
s:
	G = 3
	s = i & G
	H = r & G
	if !(uint32(s) <= uint32(H)) {
		p = -1
		goto d
	}
	if !(uint32(H) <= uint32(s)) {
		p = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(r)>>(uint(I)%32))) * (1 - s)
	if K != 0 {
		p = K
		goto d
	}
	j = J
	goto t
E:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto F
	}
	if base.F64_gt(g, float64(0)) == 0 {
		goto b
	}
	return 1
F:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto G
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
G:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
C:
	at = m.G30
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G30
	if T != au {
		goto I
	}
	av = Fn5910(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G31
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G31
	if U != az {
		goto J
	}
	aA = Fn5912(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G31
	if T != aw {
		goto c
	}
	ax = Fn5911(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G30
	if U != aB {
		goto c
	}
	aC = Fn5913(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G22
	if d == aD {
		goto h
	}
	aE = m.G21
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G22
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
n:
	aK = m.G22
	if e == aK {
		goto i
	}
	aL = m.G21
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G22
	o = base.B2i32(e == aN)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return o
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	o = aO
	goto N
l:
	Z = 0 - k
	goto m
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, ah, b, ai, t, u, C, v, aj, ak, d, n, al, am, an, o int32
	var D, c, E, ao, w, ap, i, F, p, aq, ar, as, G, H, I, at int32
	var au, av, J, e, K, aw, ax, x, y, L, N, O, P, f, j, Q int32
	var R, z, A, S, T, U, V, W, q, r, g, h, X, Y, Z, aa int32
	var ab, ac, ad, k, s, ae, af, ag, l int32
	var ay int64
	_, _ = an, as
	B = 0
	ah = m.G0
	b = ah - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	ai = m.G1
	ay = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[250])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	if l3 == B {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto a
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 104061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+122245, b)
	a = m.M
a:
	ag = m.G1
	Fn5788(m, ag+103961, 776, ag+2753)
	a = m.M
	l = 0
c:
	m.G0 = b + 64
	return l
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if s == 0 {
		l = k
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		l = k
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		l = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto c
b:
	ad = m.G1
	Fn5788(m, ad+103961, 777, ad+2753)
	a = m.M
	k = 0
	goto j
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
q:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = m.G27
	if aw == ax {
		goto r
	}
	f = 0
	j = c
	Q = b + 60
	R = -2147483648
s:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	A = Fn5779(m, j, Q, R, z)
	a = m.M
	if f == z {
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
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	W = 0
	if A != 0 {
		goto t
	}
	g = 0
	h = W
l:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if h == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	if g == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
u:
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto v
	}
	at = m.G13
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, I, au)
	a = m.M
	if av == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	J = Fn5791(m, w)
	a = m.M
	if J == 0 {
		goto b
	}
	e = J
	goto d
w:
	if d == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
g:
	E = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[251])))
	w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[252])))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ao, w, ap)
	a = m.M
	if i == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = F + 1
	e = i
	goto d
h:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	c = o
	goto g
i:
	v = 0
	aj = m.G1
	ak = Fn5889(m, l3, l1+l2<<2, b+56, v, b+52, l2, t, aj+104061, v)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ak < v {
		goto w
	}
	if l2 != 0 {
		c = d
		goto g
	}
	if d != 0 {
		c = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 104061
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 122704
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+122245, b+32)
	a = m.M
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	goto i
r:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
z:
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
A:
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
	f = y
	j = x
	Q = b + 56
	R = 1
	goto s
t:
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q == 0 {
		g = 0
		h = A
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = A
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r == 0 {
		g = q
		h = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = e
	k = r
	goto j
}
func Fn6086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[254])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 100298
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
	Fn5991(m, ab+100116, 103, ab+1799)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 100298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[255])))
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
	ak = Fn6073(m, l3, z, b+56, b+72, l2, l, aj+100298)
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
	af = Fn6073(m, l3, z, b+56, b+72, l2, l, ae+100298)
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
	Fn5973(m, c)
	a = m.M
	S = m.G1
	Fn5991(m, S+100116, 104, S+1799)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn5994(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn5995(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn6092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b, w, x, y, an, ao, ap, z, A, aq, ar, l, B, as, h int32
	var C, at, au, av, v, D, E, e, F, f, G, H, n, I, aw, J int32
	var K, i, ax, o, ay, az, aA, L, aB, N, O, P, Q, d, R, S int32
	var j, p, q, r, s, aC, c, aD, T, t, U, V, W, X, Y, Z int32
	var k, aa, ab, ac, ad, ae, af, g, ag, ah, ai, aj, u int32
	var ak, al int64
	_, _, _ = av, ax, aA
	am = m.G0
	b = am - 48
	m.G0 = b
	if l3 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto a
	}
	if w == 0 {
		goto f
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if an&4 == x {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	z = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	h = z
c:
	if h == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 53670
	at = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_Format(m, au, C+122660, b+32)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a:
	L = m.G1
	Fn5991(m, L+53458, 290, L+1799)
	a = m.M
	u = 0
d:
	m.G0 = b + 48
	return u
b:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto g
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		u = g
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		u = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = g
	goto d
h:
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = ae
	goto b
e:
	aa = m.G1
	Fn5991(m, aa+53458, 290, aa+1799)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		g = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	ad = 0
	if ac != 0 {
		g = ad
		goto b
	}
	ae = ad
	af = k
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = S + 1
q:
	j = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[259])))
	r = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	c = m.Env.X_PyObject_GC_New(m, aC)
	a = m.M
	if c == 0 {
		k = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aD = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aD + 3262
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
r:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(t)
	al = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = t
	if q == t {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	if r == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < V {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = V + 1
k:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = r
	if p == 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	if s == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = X + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = s
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		g = c
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z == 0 {
		ae = c
		af = d
		goto h
	}
	g = c
	goto b
n:
	aB = *(*int32)(unsafe.Add(a, uint32(n)+152))
	N = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if N != 0 {
		d = N
		goto i
	}
	O = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		k = O
		goto e
	}
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(Q))) = P + 1
	k = Q
	goto e
f:
	if l2 != 2 {
		goto s
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
t:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
u:
	H = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[256])))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[257])))
	if I < 1 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aw != 16 {
		goto n
	}
	J = m.G1
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[257]))) = K
	i = *(*int32)(unsafe.Add(a, uint32(J+953844+K<<2)+724))
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(i))) = ak
	ax = m.Env.PyObject_Init(m, i, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	d = i
	goto i
o:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	aq = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if aq == A {
		goto a
	}
	ar = m.Env.PyDict_Next(m, l3, b+40, b+44, int32(0))
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar != 1 {
		h = l
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		h = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = as
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 53670
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b)
	a = m.M
	goto a
}
func Fn6681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[264])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 70680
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
	Fn6592(m, ab+70643, 191, ab+1845)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 70680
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
	L = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[265])))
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
	O = m.Env.PySequence_Contains(m, c, h)
	a = m.M
	if O < 0 {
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
	if O == 1 {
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
	ak = Fn6643(m, l3, B, b+56, w, b+72, l2, l, aj+70680, w)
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
	af = Fn6643(m, l3, B, b+56, t, b+72, l2, l, ae+70680, t)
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
	Fn6571(m, c)
	a = m.M
	S = m.G1
	Fn6592(m, S+70643, 196, S+1845)
	a = m.M
	g = 0
	goto k
u:
	i = av
	goto v
}
func Fn6705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, g, E, q, F, r, G, s, H, t, ae, af, u int32
	var I, v, J, w, K, h, ag, ah, ai, x, aj, ak, L, N, y, z int32
	var al, A, B, c, d, am, an, ao, ap, O, aq, P, ar, i, Q, R int32
	var j, S, T, as, k, U, at, V, au, av, e, l, aw, ax, ay, n int32
	var W, X, o, Y, Z, p, aa, ab, ac, f int32
	var az, aA int64
	_, _ = ai, ay
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == C {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 92794
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	ac = m.G1
	Fn6592(m, ac+92576, 418, ac+1845)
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
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92794
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122245, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + z
	goto a
b:
	aq = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < P {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = P + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	as = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = as
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	at = m.G5
	if 1073741823 < U {
		f = at
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	au = m.G5
	if V != 0 {
		f = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	av = m.G5
	f = av
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto s
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn6643(m, l3, E, b+64, x, b+80, l2, g, aj+92794, x)
	a = m.M
	if ak < x {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ae = m.G1
	af = Fn6643(m, l3, E, b+64, t, b+80, l2, g, ae+92794, t)
	a = m.M
	if af < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto w
	}
	goto b
	goto b
}
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[269])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 100298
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
	Fn7159(m, ab+100243, 47, ab+2508)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 100298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[270])))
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
	ak = Fn7287(m, l3, z, b+56, b+72, l2, l, aj+100298)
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
	af = Fn7287(m, l3, z, b+56, b+72, l2, l, ae+100298)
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
	Fn7125(m, c)
	a = m.M
	S = m.G1
	Fn7159(m, S+100243, 48, S+2508)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn7162(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn7163(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn7310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7175(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn7307(m)
	a = m.M
	Fn7159(m, az+35496, 181, az+2508)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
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
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[271])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[272])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G27
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn7152(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn7186(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G28
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36199)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 115234
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+8717, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G28
	if p == aJ {
		goto z
	}
	aK = m.G29
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn7164(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn7326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7175(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn7307(m)
	a = m.M
	Fn7159(m, az+35496, 275, az+2508)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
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
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[271])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[273])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G27
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn7152(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn7186(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G28
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36199)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 115234
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+8717, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G28
	if p == aJ {
		goto z
	}
	aK = m.G29
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn7164(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn7327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7175(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn7307(m)
	a = m.M
	Fn7159(m, az+35496, 272, az+2508)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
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
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[271])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[273])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G27
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn7152(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn7186(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G28
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36199)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 115234
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+8717, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G28
	if p == aJ {
		goto z
	}
	aK = m.G29
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn7164(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn7786(m *base.Module) int32 {
	a := m.M
	var W, b, f, X, Y, q, r, Z, s, t, aa, u, g, ab, ac, v int32
	var h, ad, ae, w, i, af, x, j, ag, ah, y, z, ai, A, c, aj int32
	var ak, al, am, B, e, an, ao, ap, C, D, aq, E, k, ar, as, F int32
	var l, at, au, G, n, av, H, o, aw, ax, I, J, K, p, ay, az int32
	var L, N, aA, O, d, aB, aC, aD, aE, P, Q, aF, R, aG, aH, S int32
	var T, aI, U, V int32
	var aJ, aK, aL int64
	W = m.G0
	b = W - 16
	m.G0 = b
	f = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[280]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282]))) = v
	if v == 0 {
		goto a
	}
	h = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	aJ = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(aJ, int64(32))
	x = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[287]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[289]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[291]))) = A
	if A == 0 {
		goto a
	}
	c = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	B = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[294]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	C = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298]))) = C
	if C == 0 {
		goto a
	}
	D = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	E = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[299]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[303]))) = G
	if G == 0 {
		goto a
	}
	n = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	aK = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[306]))) = H
	if H == 0 {
		goto a
	}
	o = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	aL = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b))) = aL
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[310]))) = K
	if K == 0 {
		goto a
	}
	p = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	L = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[313]))) = L
	if L == 0 {
		goto a
	}
	N = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	O = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[315]))) = O
	if O == 0 {
		goto a
	}
	d = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	P = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	R = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[322]))) = R
	if R == 0 {
		goto a
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = m.G1
	S = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[323]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[324]))) = U
	if U != 0 {
		V = 0
		goto b
	}
a:
	V = -1
b:
	m.G0 = b + 16
	return V
}
func Fn8337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, c, ae, af, ag, ah, ai int32
	var l, D, E, aj, F, ak, i, r, G, s, H, I, J, K, j, t int32
	var L, u, v, w, al, am, x, N, an, y, O, ao, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, e, aK, aL, aM, aN int32
	var aO, o, X, Y, k, Z, p, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G25
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G25
	if z != ab {
		goto k
	}
	aP = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aQ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(aP, aQ) == 0 {
		goto b
	}
	return 1
a:
	return b
d:
	return int32(uint32(p) >> 31)
e:
	if k == 0 {
		b = t
		goto a
	}
	if i&2 != 0 {
		goto l
	}
	Z = k
m:
	p = Z
	goto d
b:
	return 0
f:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if e != 0 {
		goto n
	}
	return -1
o:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = aI - aJ
	goto e
c:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if d != 0 {
		goto p
	}
	return -1
j:
	aj = m.G24
	if h != aj {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = m.G24
	if F != ak {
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
	L = j<<2 + 8
	u = l0 + L
	v = l1 + L
	w = j
u:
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
		goto u
	}
	k = x
	goto e
k:
	ac = m.G24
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
	if base.F64_lt(f, base.F64_convert_i32_s(ad*(A-q&3))) == 0 {
		goto b
	}
	b = A
	goto a
v:
	if uint64(base.I64_reinterpret_f64(f)<<1) < 18437736874454810624 {
		goto w
	}
	if base.F64_lt(f, float64(0)) == 0 {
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
		goto b
	}
	if base.F64_lt(f, float64(1.073741824e+09)) != 0 {
		b = C
		goto a
	}
y:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if c != 0 {
		goto z
	}
	return -1
x:
	if B == 0 {
		return 1
	}
	if base.F64_gt(f, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto y
z:
	ae = m.G22
	if c == ae {
		goto g
	}
	af = m.G21
	if c == af {
		goto g
	}
	ag = m.G5
	if c != ag {
		goto A
	}
g:
	ah = m.G22
	l = base.B2i32(c == ah)
B:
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
A:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	l = ai
	goto B
q:
	ap = m.G26
	if h != ap {
		goto C
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G26
	if aq != ar {
		goto c
	}
	R = -1
	S = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if S != R {
		goto D
	}
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as != 0 {
		b = R
		goto a
	}
D:
	return int32(uint32(S) >> 31)
r:
	an = m.G25
	if F != an {
		goto c
	}
	g = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(y) {
		goto E
	}
	O = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_gt(g, base.F64_convert_i32_s(ao*(O-y&3))) != 0 {
		b = O
		goto a
	}
	goto b
s:
	G = 3
	s = i & G
	H = r & G
	if !(uint32(s) <= uint32(H)) {
		p = -1
		goto d
	}
	if !(uint32(H) <= uint32(s)) {
		p = 1
		goto d
	}
	I = 3
	J = int32(uint32(i) >> (uint(I) % 32))
	K = (J - int32(uint32(r)>>(uint(I)%32))) * (1 - s)
	if K != 0 {
		p = K
		goto d
	}
	j = J
	goto t
E:
	if uint64(base.I64_reinterpret_f64(g)<<1) < 18437736874454810624 {
		goto F
	}
	if base.F64_gt(g, float64(0)) == 0 {
		goto b
	}
	return 1
F:
	P = y & 3
	if base.F64_ge(g, float64(0)) == 0 {
		goto G
	}
	Q = 1
	if uint32(Q) < uint32(P) {
		b = Q
		goto a
	}
	if base.F64_lt(g, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto f
G:
	if P == 0 {
		goto b
	}
	if base.F64_gt(g, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
C:
	at = m.G30
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G30
	if T != au {
		goto I
	}
	av = Fn8338(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G31
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G31
	if U != az {
		goto J
	}
	aA = Fn8340(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G31
	if T != aw {
		goto c
	}
	ax = Fn8339(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G30
	if U != aB {
		goto c
	}
	aC = Fn8341(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G22
	if d == aD {
		goto h
	}
	aE = m.G21
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G22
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
n:
	aK = m.G22
	if e == aK {
		goto i
	}
	aL = m.G21
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G22
	o = base.B2i32(e == aN)
N:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		b = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	return o
M:
	aO = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	o = aO
	goto N
l:
	Z = 0 - k
	goto m
}
func Fn8349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8013(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn8151(m)
	a = m.M
	Fn8000(m, az+35496, 2989, az+3548)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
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
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[325])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[326])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G27
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn7993(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn8024(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G28
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36199)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 115234
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+8717, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G28
	if p == aJ {
		goto z
	}
	aK = m.G29
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn8003(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn8850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, y, aa, l, z, r, A, s, B, ab, ac, t, C, u, D int32
	var n, ad, ae, af, ag, ah, E, v, w, F, ai, G, H, x, f, g int32
	var aj, ak, al, am, I, an, J, d, h, ao, K, ap, aq, c, ar, as int32
	var at, L, au, av, i, N, O, P, e, Q, R, S, T, j, o, aw int32
	var ax, ay, p, U, V, q, W, X, Y, k int32
	var az int64
	_, _ = af, ay
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, n+122245, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	Y = m.G1
	Fn8732(m, Y+95493, 104, Y+2464)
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
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, o+122245, b+32)
	a = m.M
	goto b
q:
	j = f + 2
	goto a
r:
	j = f + 3
	goto a
e:
	an = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[329])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ao)+72))
	if K == 0 {
		goto s
	}
	ap = m.T0[K].(func(*base.Module, int32, int32) int32)(m, h, J)
	a = m.M
	c = ap
t:
	if c == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if as&16 == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if L == 0 {
		goto k
	}
	au = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = au
u:
	if i == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		e = i
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto l
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if d == 0 {
		k = e
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		k = e
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
m:
	E = (2 - l2) & 3
	if E == 0 {
		x = l2
		goto v
	}
	v = l2
	w = b + 72 + l2<<2
	F = E
w:
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	if ai == 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if aj == 0 {
		j = f
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ak != 0 {
		goto y
	}
	j = f + 1
	goto a
n:
	ag = m.G1
	ah = Fn8836(m, l3, z, b+56, b+72, l2, l, ag+95727)
	a = m.M
	if ah < 0 {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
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
	ab = m.G1
	ac = Fn8836(m, l3, z, b+56, b+72, l2, l, ab+95727)
	a = m.M
	if ac < 0 {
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	al = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if al == 0 {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if am == 0 {
		goto r
	}
	I = f + 4
	if I != 2 {
		f = I
		g = g + 16
		goto x
	}
	goto e
s:
	aq = m.Env.PyObject_GetAttr(m, h, J)
	a = m.M
	c = aq
	goto t
j:
	Fn8712(m, c)
	a = m.M
	P = m.G1
	Fn8732(m, P+95493, 105, P+2464)
	a = m.M
	e = 0
	goto g
k:
	av = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	i = av
	goto u
}
func Fn9004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	at = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[330])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 98573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 122704
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, p+122245, b)
	a = m.M
a:
	L = m.G1
	Fn8890(m, L+98338, 736, L+2197)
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
	Fn8890(m, V+98338, 736, V+2197)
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
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[333])))
	r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[334])))
	s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[335])))
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[336])))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[337])))
	c = m.Env.X_PyObject_GC_New(m, ar)
	a = m.M
	if c == 0 {
		j = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	as = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as + 4891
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
	o = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[331])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[332])))
	if C < 1 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 12 {
		goto n
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[332]))) = E
	h = *(*int32)(unsafe.Add(a, uint32(D+984164+E<<2)+uint32(_consts[338])))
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
	ah = Fn8994(m, l3, l1+l2<<2, b+64, b+76, l2, w, ag+98573)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 98573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, l+122245, b+32)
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
func Fn9132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, b, y, ad, k, z, q, A, r, B, ae, af, s, C, t, D int32
	var l, ag, ah, ai, aj, ak, E, u, v, F, al, G, H, w, d, e int32
	var am, an, ao, ap, I, aq, J, g, f, ar, K, as, at, c, L, au int32
	var av, N, O, x, P, Q, R, S, h, T, U, V, W, i, n, aw int32
	var ax, ay, o, X, Y, p, Z, aa, ab, j int32
	var az int64
	_, _ = ai, ay
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	y = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	az = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 65843
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, l+122245, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	Fn8890(m, ab+65702, 2614, ab+2197)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 65843
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+122245, b+32)
	a = m.M
	goto b
o:
	i = d + 2
	goto a
p:
	i = d + 3
	goto a
e:
	aq = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[341])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if K == 0 {
		goto q
	}
	as = m.T0[K].(func(*base.Module, int32, int32) int32)(m, f, J)
	a = m.M
	c = as
r:
	if c == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	N = m.Env.PyObject_VectorcallMethod(m, av, b+56, int32(-2147483646), int32(0))
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto g
	}
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		Q = x
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto g
	}
	Q = P
u:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if N != 0 {
		h = N
		goto v
	}
s:
	S = m.G1
	Fn8890(m, S+65702, 2623, S+2197)
	a = m.M
	h = 0
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if g == 0 {
		j = h
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		j = h
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		j = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = h
	goto d
k:
	E = (2 - l2) & 3
	if E == 0 {
		w = l2
		goto w
	}
	u = l2
	v = b + 72 + l2<<2
	F = E
x:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if al == 0 {
		i = u
		goto a
	}
	G = u + 1
	H = F + -1
	if H != 0 {
		u = G
		v = v + 4
		F = H
		goto x
	}
	w = G
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = w
	e = b + 72 + w<<2
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if am == 0 {
		i = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an != 0 {
		goto z
	}
	i = d + 1
	goto a
l:
	aj = m.G1
	ak = Fn8994(m, l3, z, b+56, b+72, l2, k, aj+65843)
	a = m.M
	if ak < 0 {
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
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ae = m.G1
	af = Fn8994(m, l3, z, b+56, b+72, l2, k, ae+65843)
	a = m.M
	if af < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto i
z:
	ao = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ao == 0 {
		goto o
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ap == 0 {
		goto p
	}
	I = d + 4
	if I != 2 {
		d = I
		e = e + 16
		goto y
	}
	goto e
q:
	at = m.Env.PyObject_GetAttr(m, f, J)
	a = m.M
	c = at
	goto r
}
func Fn9650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	aB = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[344])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 100298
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
	Fn9512(m, ab+100275, 41, ab+2533)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 100298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b+32)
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
	J = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[345])))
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
	ak = Fn9645(m, l3, z, b+56, b+72, l2, l, aj+100298)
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
	af = Fn9645(m, l3, z, b+56, b+72, l2, l, ae+100298)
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
	Fn9478(m, c)
	a = m.M
	S = m.G1
	Fn9512(m, S+100275, 42, S+2533)
	a = m.M
	e = 0
	goto g
k:
	if N == 0 {
		goto D
	}
	av = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if av != 0 {
		aw = Fn9516(m, c, d)
		a = m.M
		i = aw
		goto l
	}
D:
	ax = Fn9517(m, c, d)
	a = m.M
	i = ax
	goto l
}
func Fn9668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9528(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn9665(m)
	a = m.M
	Fn9512(m, az+35496, 141, az+2533)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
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
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[346])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[347])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G27
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn9505(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn9539(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G28
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36199)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 115234
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+8717, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G28
	if p == aJ {
		goto z
	}
	aK = m.G29
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn9515(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn9684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9528(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn9665(m)
	a = m.M
	Fn9512(m, az+35496, 216, az+2533)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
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
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[346])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[348])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G27
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn9505(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn9539(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G28
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36199)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 115234
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+8717, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G28
	if p == aJ {
		goto z
	}
	aK = m.G29
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn9515(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn9685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aA, d, b, aB, aC, aD, aE, aF, f, H, aG, aH, aI, p, aJ, aK int32
	var I, J, q, aL, K, r, L, N, O, aM, g, w, e, aN, P, aO int32
	var x, Q, y, R, S, z, A, T, h, B, U, V, aP, aQ, aR, i int32
	var W, X, Y, Z, aa, ab, l, ac, ad, s, ae, af, ag, aS, C, aT int32
	var n, ah, ai, aU, aV, aW, aj, c, aX, aY, D, E, ak, al, am, an int32
	var ao, o, j, ap, aZ, aq, ar, as, at, au, t, av, aw, k, u, ax int32
	var ay, F, a0, az, v, G int32
	_ = aI
	aA = m.G0
	d = aA - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aB {
	case 0:
		goto s
	case 1:
		goto t
	default:
		G = 0
	}
i:
	m.G0 = d + 16
	return G
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9528(m, l0)
	a = m.M
	G = v
	goto i
a:
	F = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if a0 == F {
		v = F
		goto c
	}
	az = m.G1
	Fn9665(m)
	a = m.M
	Fn9512(m, az+35496, 213, az+2533)
	a = m.M
	v = F
	goto c
j:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto a
b:
	if k == 0 {
		goto a
	}
	u = k
	goto j
k:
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
	ag = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[346])))
	C = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[348])))
	aT = *(*int32)(unsafe.Add(a, uint32(C)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aS, C, aT)
	a = m.M
	if n == 0 {
		goto u
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		c = n
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah + 1
	c = n
l:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G27
	if aX == aY {
		goto v
	}
	ao = d + 12
	o = c
	j = 0
	ap = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aZ
	aq = Fn9505(m, o, ao, ap)
	a = m.M
	if j == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto m
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if aq == 0 {
		k = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	G = aq
	goto i
d:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		v = Y
		goto c
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	v = aa
	goto c
o:
	U = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U != 0 {
		ab = T
		l = h
		ac = U
		ad = B
		goto k
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		i = h
		goto d
	}
	aP = m.G18
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = Fn9539(m, V, aQ)
	a = m.M
	if aR == 0 {
		k = h
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
h:
	aN = m.G28
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != aN {
		goto x
	}
	if P <= g {
		i = e
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(aO+g<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q < 1073741824 {
		S = Q
		z = x
		goto p
	}
	A = x
q:
	ab = g + 1
	l = e
	ac = A
	ad = 0
	goto k
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if l2 == L {
		k = r
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 0 {
		T = N
		h = r
		B = O
		goto o
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = N
	w = aM
	e = r
	goto h
s:
	aC = m.G5
	if l2 == aC {
		goto y
	}
	if l2 == 0 {
		goto a
	}
	aD = m.G1
	aE = m.G10
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	m.Env.PyErr_SetString(m, aF, aD+36199)
	a = m.M
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		H = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = H + 115234
		aG = m.G41
		aH = *(*int32)(unsafe.Add(a, uint32(aG)))
		aI = m.Env.PyErr_Format(m, aH, H+8717, d)
		a = m.M
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = m.G28
	if p == aJ {
		goto z
	}
	aK = m.G29
	if p != aK {
		goto A
	}
z:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		g = I
		w = p
		e = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	g = I
	w = p
	e = f
	goto h
A:
	q = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if q == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aL)+112))
	if K == 0 {
		u = q
		goto j
	}
	T = -1
	h = q
	B = K
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
	A = z
	goto q
x:
	if P <= g {
		i = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e+g<<2+16)))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		A = y
		goto q
	}
	S = R
	z = y
	goto p
u:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto B
	}
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_GivenExceptionMatches(m, ai, aV)
	a = m.M
	if aW == 0 {
		k = l
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
B:
	aj = Fn9515(m, C)
	a = m.M
	if aj == 0 {
		k = l
		goto b
	}
	c = aj
	goto l
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
C:
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < al {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = al + 1
D:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ao = d + 8
	o = D
	j = E
	ap = 2
	goto w
}
func Fn9779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ad, b, D, g, E, q, F, r, G, s, H, t, ae, af, u int32
	var I, v, J, w, K, h, ag, ah, ai, x, aj, ak, L, N, y, z int32
	var al, A, B, c, d, am, an, ao, ap, O, aq, P, ar, i, Q, R int32
	var j, S, T, as, k, U, at, V, au, av, e, l, aw, ax, ay, n int32
	var W, X, o, Y, Z, p, aa, ab, ac, f int32
	var az, aA int64
	_, _ = ai, ay
	C = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	D = m.G1
	az = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == C {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto c
	}
	if g == 0 {
		goto j
	}
	E = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, h+122245, b)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	ac = m.G1
	Fn9731(m, ac+101494, 24, ac+3107)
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
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 102021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	aw = m.G10
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, l+122245, b+32)
	a = m.M
	goto c
q:
	e = d + 2
	goto a
r:
	e = d + 3
	goto a
s:
	e = l2 + z
	goto a
b:
	aq = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < P {
		goto t
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = P + 1
t:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if j == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	as = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if k == 0 {
		f = as
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	at = m.G5
	if 1073741823 < U {
		f = at
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	au = m.G5
	if V != 0 {
		f = au
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	av = m.G5
	f = av
	goto e
m:
	L = 3
	N = l2 & L
	if N == L {
		B = l2
		goto u
	}
	y = b + 80 + l2<<2
	z = 0
v:
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if al == 0 {
		goto s
	}
	A = z + 1
	if N^A != 3 {
		y = y + 4
		z = A
		goto v
	}
	B = l2 + A
u:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + B<<2
	d = B
w:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		e = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto x
	}
	e = d + 1
	goto a
n:
	x = 0
	aj = m.G1
	ak = Fn9773(m, l3, E, b+64, x, b+80, l2, g, aj+102021, x)
	a = m.M
	if ak < x {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	t = 0
	ae = m.G1
	af = Fn9773(m, l3, E, b+64, t, b+80, l2, g, ae+102021, t)
	a = m.M
	if af < t {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	goto k
o:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	goto l
x:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	O = d + 4
	if O != 3 {
		c = c + 16
		d = O
		goto w
	}
	goto b
	goto b
}
func Fn9850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, d, f, g, k, l, c, n, h, i int32
	_ = l
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l = Fn9857(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn9851(m, l0, c, l1)
	a = m.M
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return n
}
func Fn9968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, b, A, ac, l, B, r, C, s, D, t, ad, ae, u, E, v int32
	var F, n, af, ag, ah, w, ai, aj, G, x, y, H, ak, I, J, z int32
	var f, g, al, am, an, ao, K, ap, L, d, h, aq, N, ar, as, c int32
	var at, au, av, O, aw, ax, i, P, Q, R, e, S, T, U, V, j int32
	var o, ay, az, aA, p, W, X, q, Y, Z, aa, k int32
	var aB int64
	_, _ = ah, aA
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	A = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	aB = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[352])))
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
	B = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, n+122245, b)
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
	Fn9830(m, aa+95264, 262, aa+2063)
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 27185
	ay = m.G10
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+122245, b+32)
	a = m.M
	goto b
q:
	j = f + 2
	goto a
r:
	j = f + 3
	goto a
e:
	ap = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[353])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if N == 0 {
		goto s
	}
	ar = m.T0[N].(func(*base.Module, int32, int32) int32)(m, h, L)
	a = m.M
	c = ar
t:
	if c == 0 {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&16 == 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if O == 0 {
		goto k
	}
	aw = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	i = aw
u:
	if i == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		e = i
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		e = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
g:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto l
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if d == 0 {
		k = e
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		k = e
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto d
m:
	G = (2 - l2) & 3
	if G == 0 {
		z = l2
		goto v
	}
	x = l2
	y = b + 72 + l2<<2
	H = G
w:
	ak = *(*int32)(unsafe.Add(a, uint32(y)))
	if ak == 0 {
		j = x
		goto a
	}
	I = x + 1
	J = H + -1
	if J != 0 {
		x = I
		y = y + 4
		H = J
		goto w
	}
	z = I
v:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = z
	g = b + 72 + z<<2
x:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if al == 0 {
		j = f
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if am != 0 {
		goto y
	}
	j = f + 1
	goto a
n:
	w = 0
	ai = m.G1
	aj = Fn9948(m, l3, B, b+56, w, b+72, l2, l, ai+95727, w)
	a = m.M
	if aj < w {
		goto b
	}
	goto m
h:
	if l2 != 2 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < E {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto e
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = 0
	ad = m.G1
	ae = Fn9948(m, l3, B, b+56, t, b+72, l2, l, ad+95727, t)
	a = m.M
	if ae < t {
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
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = C + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto i
y:
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if an == 0 {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ao == 0 {
		goto r
	}
	K = f + 4
	if K != 2 {
		f = K
		g = g + 16
		goto x
	}
	goto e
s:
	as = m.Env.PyObject_GetAttr(m, h, L)
	a = m.M
	c = as
	goto t
j:
	Fn9801(m, c)
	a = m.M
	R = m.G1
	Fn9830(m, R+95264, 263, R+2063)
	a = m.M
	e = 0
	goto g
k:
	ax = m.Env.PyObject_GetAttr(m, c, d)
	a = m.M
	i = ax
	goto u
}
func Fn10087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, z, ab, ac, q, A, ad, B, C, ae, D, af, i, r, E int32
	var s, F, G, H, I, j, t, J, u, v, w, ag, ah, x, K, ai int32
	var y, L, aj, N, O, c, ak, al, am, an, ao, l, P, Q, ap, aq int32
	var ar, R, S, as, at, T, au, av, aw, ax, ay, U, az, aA, aB, aC int32
	var d, aD, aE, aF, aG, aH, n, V, W, aI, aJ, k, X, o, e, aK int32
	var aL, aM, aN, aO, p, Y, Z, b int32
	var aP, aQ, f, g float64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = m.G25
	if h != aa {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G25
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
	ae = m.G24
	if h != ae {
		goto q
	}
	if l0 == l1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = m.G24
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
	ac = m.G24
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
	ap = m.G26
	if h != ap {
		goto y
	}
	if l0 == l1 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = m.G26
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
	ai = m.G25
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
	ak = m.G22
	if c == ak {
		goto g
	}
	al = m.G21
	if c == al {
		goto g
	}
	am = m.G5
	if c != am {
		goto F
	}
g:
	an = m.G22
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
	at = m.G30
	if h != at {
		goto H
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = m.G30
	if T != au {
		goto I
	}
	av = Fn10094(m, l0, l1)
	a = m.M
	return av
H:
	ay = m.G31
	if h != ay {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = m.G31
	if U != az {
		goto J
	}
	aA = Fn10096(m, l0, l1)
	a = m.M
	return aA
I:
	aw = m.G31
	if T != aw {
		goto c
	}
	ax = Fn10095(m, l0, l1)
	a = m.M
	return ax
J:
	aB = m.G30
	if U != aB {
		goto c
	}
	aC = Fn10097(m, l0, l1)
	a = m.M
	return aC
p:
	aD = m.G22
	if d == aD {
		goto h
	}
	aE = m.G21
	if d == aE {
		goto h
	}
	aF = m.G5
	if d != aF {
		goto K
	}
h:
	aG = m.G22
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
	aK = m.G22
	if e == aK {
		goto i
	}
	aL = m.G21
	if e == aL {
		goto i
	}
	aM = m.G5
	if e != aM {
		goto M
	}
i:
	aN = m.G22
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
func Fn11260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, af, b, ag, s, t, y, u, ah, ai, g, k, aj, ak, al, l int32
	var z, f, am, A, an, B, ao, n, ap, aq, ar, C, D, as, h, E int32
	var F, G, at, H, au, I, av, aw, c, J, K, ax, ay, d, L, v int32
	var N, O, P, az, aA, Q, R, S, o, T, U, aB, w, p, V, e int32
	var W, q, X, Y, Z, aa, ab, i, r, ac, ad, ae, j int32
	var aC int64
	_, _ = al, ar
	x = 0
	af = m.G0
	b = af - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	ag = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	if l3 == x {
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
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 47756
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 122704
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, n+122245, b)
	a = m.M
b:
	ae = m.G1
	Fn11121(m, ae+47716, 104, ae+2982)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
i:
	if h == 0 {
		goto a
	}
	E = m.Env.PyObject_Hash(m, h)
	a = m.M
	if E == -1 {
		o = h
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto k
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[356])))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if I == 0 {
		goto q
	}
	av = m.T0[I].(func(*base.Module, int32, int32) int32)(m, f, H)
	a = m.M
	c = av
r:
	if c == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
s:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ay, b+56, int32(-2147483647), K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto d
	}
	v = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		O = v
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto d
	}
	O = N
t:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	if d == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = m.G29
	if az != aA {
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q <= 1073741823 {
		goto v
	}
	e = d
e:
	W = m.Env.PyObject_Hash(m, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if W == -1 {
		goto w
	}
	if 1073741823 < q {
		goto l
	}
	X = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	Y = m.Env.PyLong_FromSsize_t(m, W+E)
	a = m.M
	if Y == 0 {
		goto a
	}
	i = Y
x:
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if r == 0 {
		j = i
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		j = i
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = i
	goto c
y:
	as = m.Env.PyObject_GetAttr(m, f, A)
	a = m.M
	h = as
	goto i
z:
	if g == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
f:
	am = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[355])))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an)+72))
	if B == 0 {
		goto y
	}
	ao = m.T0[B].(func(*base.Module, int32, int32) int32)(m, f, A)
	a = m.M
	h = ao
	goto i
g:
	if l2 != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	f = l
	goto f
h:
	u = 0
	ah = m.G1
	ai = Fn11252(m, l3, l1+l2<<2, b+56, u, b+52, l2, s, ah+47756, u)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ai < u {
		goto z
	}
	if l2 != 0 {
		f = g
		goto f
	}
	if g != 0 {
		f = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 47756
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 122704
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, k+122245, b+32)
	a = m.M
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	goto h
a:
	ab = m.G1
	Fn11121(m, ab+47716, 105, ab+2982)
	a = m.M
	i = 0
	goto x
m:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
n:
	if 1073741823 < w {
		e = p
		goto e
	}
	V = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		e = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
	goto e
C:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aB
	p = S
	goto n
j:
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U == 0 {
		aa = o
		goto m
	}
	goto a
q:
	aw = m.Env.PyObject_GetAttr(m, f, H)
	a = m.M
	c = aw
	goto r
u:
	S = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if S != 0 {
		goto C
	}
	o = d
	goto j
v:
	R = Q + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	w = R
	p = d
	goto n
w:
	if 1073741823 < q {
		goto a
	}
	Z = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto a
	}
	aa = e
	goto m
}
func Fn11308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ad, b, E, j, F, r, G, s, H, t, I, u, ae, af, v int32
	var J, w, K, x, L, k, ag, ah, ai, y, aj, ak, N, O, z, A int32
	var al, B, C, c, d, am, an, ao, ap, P, e, f, g, l, Q, R int32
	var S, T, U, V, h, n, aq, ar, as, o, W, X, p, Y, Z, q int32
	var aa, ab, ac, i int32
	var at, au int64
	_, _ = ai, as
	D = 0
	ad = m.G0
	b = ad - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	E = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[358])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[359])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	if l3 == D {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto j
	}
	F = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 95252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+122245, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if p == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Z
	if Z != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn11121(m, ac+95225, 374, ac+2982)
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
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		goto d
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 95252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, n+122245, b+32)
	a = m.M
	goto c
q:
	h = d + 2
	goto a
r:
	h = d + 3
	goto a
s:
	h = l2 + A
	goto a
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	l = Fn11309(m, e, f, g)
	a = m.M
	if e == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto h
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if f == 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if g == 0 {
		i = l
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		i = l
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		i = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = l
	goto e
m:
	N = 3
	O = l2 & N
	if O == N {
		C = l2
		goto t
	}
	z = b + 80 + l2<<2
	A = 0
u:
	al = *(*int32)(unsafe.Add(a, uint32(z)))
	if al == 0 {
		goto s
	}
	B = A + 1
	if O^B != 3 {
		z = z + 4
		A = B
		goto u
	}
	C = l2 + B
t:
	if uint32(l2) < 3 {
		goto b
	}
	c = b + 80 + C<<2
	d = C
v:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am == 0 {
		h = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if an != 0 {
		goto w
	}
	h = d + 1
	goto a
n:
	y = 0
	aj = m.G1
	ak = Fn11252(m, l3, F, b+64, y, b+80, l2, j, aj+95252, y)
	a = m.M
	if ak < y {
		goto c
	}
	goto m
j:
	if l2 != 3 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	u = 0
	ae = m.G1
	af = Fn11252(m, l3, F, b+64, u, b+80, l2, j, ae+95252, u)
	a = m.M
	if af < u {
		goto c
	}
	if 2 < uint32(l2) {
		goto b
	}
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	goto k
o:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	goto l
w:
	ao = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ao == 0 {
		goto q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ap == 0 {
		goto r
	}
	P = d + 4
	if P != 3 {
		c = c + 16
		d = P
		goto v
	}
	goto b
	goto b
}
