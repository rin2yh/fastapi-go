//go:build !arm64 && !amd64

package p131

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p130"
	"unsafe"
)

func Fn603(m *base.Module) int32 {
	a := m.M
	var O, b, t, c, k, P, Q, R, S, T, u, l, U, V, W, X int32
	var Y, v, n, Z, aa, ab, ac, ad, w, o, ae, af, ag, ah, ai, x int32
	var h, aj, ak, al, am, an, ao, y, i, ap, z, aq, ar, as, at, A int32
	var j, au, B, av, aw, ax, ay, C, f, az, aA, aB, aC, aD, aE, aF int32
	var D, p, aG, aH, aI, aJ, aK, E, g, aL, aM, aN, aO, aP, aQ, aR int32
	var F, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, G, e, a3 int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, H, I, J, r, K int32
	var s, L, N, q int32
	var bf int64
	O = m.G0
	b = O - 96
	m.G0 = b
	t = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		q = t
		goto b
	}
	k = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[3])))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	u = Fn620(m, b+44, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5]))) = u
	if u == 0 {
		goto a
	}
	l = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[2])))
	X = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[3])))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	v = Fn620(m, b+40, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = v
	if v == 0 {
		goto a
	}
	n = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2])))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	w = Fn620(m, b+36, b+48, ab, ac, ad, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13]))) = w
	if w == 0 {
		goto a
	}
	o = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	x = Fn620(m, b+32, b+48, ag, ah, ai, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	am = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
	an = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
	y = Fn620(m, b+28, b+48, am, an, ao, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))) = y
	if y == 0 {
		goto a
	}
	i = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	aq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	A = Fn620(m, b+24, b+48, ar, as, at, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))) = A
	if A == 0 {
		goto a
	}
	j = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	B = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	av = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	C = Fn620(m, b+20, b+48, aw, ax, ay, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = C
	if C == 0 {
		goto a
	}
	f = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	D = Fn620(m, b+16, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))) = D
	if D == 0 {
		goto a
	}
	p = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[41])))
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	E = Fn620(m, b+12, b+48, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[43]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	F = Fn620(m, b+8, b+48, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aU
	bf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = bf
	aV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	G = Fn620(m, b+4, b+48, a1, a0, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = G
	if G == 0 {
		goto a
	}
	e = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	H = Fn620(m, b, b+48, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = H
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
	m.G0 = b + 96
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
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G34
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+58330)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn652(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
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
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn636(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G28
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+68179)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[68])))
	if a2 != a3 {
		goto E
	}
	ag = Fn649(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G23
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G23
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn641(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[69])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn611(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn635(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn637(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+61687)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+48154)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+96973, b)
	a = m.M
	v = l
	goto ab
D:
	Fn637(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn2233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ah, b, ai, u, v, z, aj, ak, h, n, al, am, an, o, A int32
	var c, B, C, ao, ap, e, D, E, p, aq, ar, as, F, G, at, H int32
	var I, au, av, aw, ax, J, q, K, L, ay, w, N, az, aA, i, aB int32
	var aC, aD, O, P, Q, r, x, aE, aF, aG, R, S, aH, aI, d, T int32
	var U, aJ, aK, V, aL, W, aM, aN, aO, aP, j, s, t, X, Y, k int32
	var Z, aa, ab, ac, ad, f, g, ae, af, ag, l int32
	var aQ int64
	var aR float64
	_, _ = an, as
	y = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ai = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == y {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 46244
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 107423
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, p+106803, b)
	a = m.M
a:
	ag = m.G1
	Fn2071(m, ag+46218, 559, ag+2406)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		l = f
		goto d
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = f
	goto d
q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		f = j
		g = c
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		f = j
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
	g = c
	goto b
c:
	Z = m.G1
	Fn2071(m, Z+46218, k, Z+2406)
	a = m.M
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab != 0 {
		f = aa
		g = ab
		goto b
	}
	l = aa
	goto d
r:
	at = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[72])))
	if e != H {
		goto s
	}
	q = 1
e:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if q == 0 {
		goto t
	}
	ay = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[75])))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		f = w
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[75])))
	f = aA
	g = c
	goto b
u:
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
f:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
v:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, ap, b+64, int32(-2147483647), C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto j
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if e != 0 {
		goto r
	}
	k = 560
	goto c
g:
	if l2 != 1 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	c = o
	goto f
h:
	aj = m.G1
	ak = Fn2161(m, l3, l1+l2<<2, b+64, b+60, l2, u, aj+46244)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak < 0 {
		goto u
	}
	if l2 != 0 {
		c = h
		goto f
	}
	if h != 0 {
		c = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 46244
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 107423
	al = m.G16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, n+106803, b+32)
	a = m.M
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto h
k:
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < X {
		k = t
		goto c
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	if Y != 0 {
		k = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = t
	goto c
s:
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = m.G27
	if I == au {
		av = *(*int32)(unsafe.Add(a, uint32(e)+8))
		q = av & 1
		goto e
	}
	aw = m.G25
	if I == aw {
		aR = *(*float64)(unsafe.Add(a, uint32(e)+8))
		q = base.F64_eq(aR, float64(0))
		goto e
	}
	ax = m.Env.PyObject_RichCompare(m, e, H, int32(2))
	a = m.M
	J = Fn2173(m, ax)
	a = m.M
	if 0 <= J {
		q = J
		goto e
	}
	s = e
	t = 560
	goto k
t:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
		aB = m.G1
		aC = m.G6
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		m.Env.PyErr_SetString(m, aD, aB+53166)
		a = m.M
		k = 562
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = O + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	P = b + 68
	Q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[73])))
	x = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[74])))
	if x != aE {
		goto z
	}
	R = 24
A:
	S = *(*int32)(unsafe.Add(a, uint32(r+R)))
	if S == 0 {
		goto l
	}
	aH = m.T0[S].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, P, -2147483646, 0)
	a = m.M
	d = aH
B:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto m
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if d != 0 {
		goto C
	}
	k = 562
	goto c
l:
	aI = m.Env.PyObject_VectorcallDict(m, r, P, int32(-2147483646), int32(0))
	a = m.M
	d = aI
	goto B
z:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+85)))
	if aF&8 == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)+28))
	R = aG
	goto A
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aK = m.G11
	if aJ != aK {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if V <= aL>>1 {
		goto E
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = W
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+W<<2)))
	j = aN
n:
	if j != 0 {
		goto q
	}
	s = d
	t = 562
	goto k
D:
	aP = Fn2215(m, d)
	a = m.M
	j = aP
	goto n
E:
	aO = Fn2214(m, d)
	a = m.M
	j = aO
	goto n
}
func Fn2555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, B, as, u, v, C, w, D, at, au, E, av, F, aw, G int32
	var x, ax, j, ay, az, aA, k, H, I, l, J, y, z, K, aB, L int32
	var aC, N, f, O, n, A, P, aD, Q, R, c, aE, g, aF, S, T int32
	var U, aG, aH, aI, o, V, W, X, aJ, Y, Z, aa, ab, d, ac, ad int32
	var aK, p, aL, aM, ae, aN, q, af, ag, h, ah, ai, aj, ak, al, am int32
	var e, r, an, ao, s, ap, aq, i int32
	var aO, t int64
	_, _, _, _ = aA, aE, aF, aI
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	B = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aO = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aO
	if l3 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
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
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 38492
	aF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto r
	}
	S = g + 7696
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto t
	}
	T = 2
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto v
	}
	U = g + 29060
w:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aG = m.G16
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, g+106803, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn2454(m, X+38476, 32, X+1298)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		i = e
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		i = e
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = e
	goto c
l:
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	e = am
	goto a
h:
	ah = m.G1
	Fn2454(m, ah+38476, 32, ah+1298)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		e = 0
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	ak = 0
	if aj != 0 {
		e = ak
		goto a
	}
	al = h
	am = ak
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ac {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 1
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
y:
	aK = m.G2
	p = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[80])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[83])))
	q = Fn2546(m, aL, aK+1230, aM, d, ae, ae, aN)
	a = m.M
	if q == 0 {
		h = d
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		e = q
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag == 0 {
		al = d
		am = q
		goto l
	}
	e = q
	goto a
n:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	Y = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if Y != 0 {
		d = Y
		goto m
	}
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		h = Z
		goto h
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	h = ab
	goto h
d:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[78])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[79])))
	if P < 1 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aD != 36 {
		goto n
	}
	Q = m.G1
	R = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[79]))) = R
	c = *(*int32)(unsafe.Add(a, uint32(Q+928724+R<<2)+464))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	aE = m.Env.PyObject_Init(m, c, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto m
i:
	switch l2 + -1 {
	case 0:
		y = 0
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
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
j:
	at = m.G1
	au = Fn2544(m, l3, l1+l2<<2, b+56, b+72, l2, u, at+38492)
	a = m.M
	if au < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		x = E
		goto A
	}
	av = m.G14
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < F {
		goto B
	}
	aw = m.G14
	*(*int32)(unsafe.Add(a, uint32(aw))) = F + 1
B:
	G = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	x = G
A:
	if l2 != 0 {
		f = x
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ax != 0 {
		f = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 38492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 107423
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, j+106803, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if y != 0 {
		f = y
		goto d
	}
	aB = m.G14
	L = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < L {
		goto F
	}
	aC = m.G14
	*(*int32)(unsafe.Add(a, uint32(aC))) = L + 1
F:
	N = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	f = N
	goto d
z:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = l
	goto o
r:
	S = g + 8377
	goto s
t:
	T = 1
	goto u
v:
	U = g + 107423
	goto w
}
func Fn3427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, aH, aI, aJ, aK, aL, c, L, aM, d, aN, aO, aP, aQ, N int32
	var aR, O, x, P, y, z, Q, R, A, S, aS, h, T, B, C, U int32
	var aT, V, D, f, aU, aV, aW, p, E, W, F, X, aX, Y, G, Z int32
	var aY, aa, i, H, aZ, I, a0, ab, ac, ad, q, ae, af, a1, a2, a3 int32
	var ag, a4, a5, a6, j, ah, ai, a7, aj, ak, r, al, am, k, an, ao int32
	var a8, ap, aq, ar, a9, as, ba, bb, bc, bd, be, s, bf, J, at, au int32
	var bg, bh, bi, bj, t, av, aw, bk, bl, bm, bn, ax, ay, bo, K, g int32
	var l, az, aA, aB, bp, bq, br, bs, bt, bu, bv, bw, n, o, u, bx int32
	var v, aC, aD, w, aE, aF, e int32
	_, _, _ = a6, bt, bx
	aG = m.G0
	b = aG - 64
	m.G0 = b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aI)
	if aH == 0 {
		goto w
	}
	aJ = m.G1
	aK = m.G34
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+58330)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aM = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l1 == d {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+84))
	if -1 < aO {
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aP&64 == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < N {
		goto m
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aR&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a0 = Fn3430(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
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
	if 0 <= a0 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aE = Fn3414(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aE != 1 {
		goto D
	}
	e = aF
	goto b
f:
	a9 = m.G5
	if l3 == a9 {
		s = 0
		goto i
	}
	as = 0
	if l3 == as {
		s = as
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bb = m.G28
	if ba == bb {
		s = l3
		goto i
	}
	bc = m.G1
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+68179)
	a = m.M
	goto a
C:
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[84])))
	if a2 != a3 {
		goto E
	}
	ag = Fn3427(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a8)
	e = k
	goto b
g:
	aZ = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = aZ
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aS = m.G23
	h = base.B2i32(d == aS)
	goto c
G:
	C = d + 16
	U = B
K:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aT {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if -1 < aV {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aW&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if aX == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aY = m.G23
	if f == aY {
		i = p
		goto e
	}
	goto d
S:
	Fn3419(m, l0)
	a = m.M
	goto f
E:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[85])))
	a6 = m.Env.PyObject_GetOptionalAttr(m, c, a5, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	r = Fn3393(m, j, b+32|4, ak+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		k = r
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	ap = 0
	aq = Fn3413(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ap)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq == 1 {
		e = ar
		goto b
	}
	Fn3415(m, aq, ar, 0)
	a = m.M
	e = ap
	goto b
i:
	bf = m.G5
	if l2 == bf {
		goto W
	}
	J = l2
X:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if au&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = at
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	bx = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < au {
		goto s
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bj&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	av = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if av&1073741824 == 0 {
		ax = av
		goto t
	}
	aw = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = aw
	u = l1
	goto k
Z:
	bg = m.G1
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+61687)
	a = m.M
	goto a
s:
	bu = m.G1
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	m.Env.PyErr_SetString(m, bw, bu+48154)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if bp&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ax&67108864 == 0 {
		goto af
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ay {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ay + 1
	g = l2
	goto l
ag:
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+84))
	ax = bn
	goto t
ac:
	bl = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bl
	goto v
ad:
	bk = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bk + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = aw
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bo = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bo
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	bq = m.G1
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+96973, b)
	a = m.M
	v = l
	goto ab
D:
	Fn3415(m, aE, aF, 0)
	a = m.M
	e = w
	goto b
}
func Fn4314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, l, G, v, H, w, I, av, aw, x, J, y, K int32
	var n, ax, ay, az, aA, aB, L, z, A, N, aC, O, P, B, g, h int32
	var aD, aE, aF, aG, Q, R, o, C, D, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, E, aL, ab, aM, p, ac, ad, i int32
	var ae, af, ag, ah, ai, aj, e, q, ak, al, r, am, an, j, s, aN int32
	var aO, aP, t, ao, ap, u, aq, ar, as, k int32
	var aQ, f int64
	_, _, _ = az, aI, aP
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 11344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn4167(m, as+11324, 64, as+843)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 11344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+106803, b+32)
	a = m.M
	goto b
r:
	j = g + 2
	goto a
s:
	j = g + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[88])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[89])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 56 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[89]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+942820+U<<2)+608))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	aI = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aK = m.G2
	E = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[90])))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[91])))
	aM = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	p = Fn4298(m, aK+2228, aL, d, ab, ab, aM)
	a = m.M
	if p == 0 {
		i = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = p
		aj = d
		goto m
	}
	e = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = B
	h = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 0 {
		j = g
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 0 {
		goto z
	}
	j = g + 1
	goto a
o:
	aA = m.G1
	aB = Fn4296(m, l3, G, b+56, b+72, l2, l, aA+11344)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn4296(m, l3, G, b+56, b+72, l2, l, av+11344)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aG == 0 {
		goto s
	}
	Q = g + 4
	if Q != 2 {
		g = Q
		h = h + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn4167(m, ae+11324, 64, ae+843)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn4605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, ak, b, al, r, y, am, an, e, z, ao, ap, aq, ar, as, s int32
	var at, au, av, aw, A, B, C, ax, t, ay, j, D, E, az, aA, aB int32
	var F, c, aC, G, aD, H, aE, aF, h, aG, aH, u, v, I, J, K int32
	var L, N, k, i, O, d, P, Q, R, S, T, U, aI, aJ, aK, aL int32
	var g, V, n, W, aM, aN, X, Y, Z, aa, ab, ac, ad, ae, o, aO int32
	var aP, aQ, af, aR, w, p, ag, f, q, ah, ai, aj, l int32
	var aS int64
	_, _, _ = as, aw, aQ
	x = 0
	ak = m.G0
	b = ak - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	al = m.G1
	aS = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	if l3 == x {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	y = 0
	am = m.G1
	an = Fn4584(m, l3, l1+l2<<2, b+72, b+68, y, r, am+69190)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an < y {
		goto r
	}
	if e != 0 {
		goto s
	}
	z = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 69190
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	aq = m.G16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, z+96915, b+48)
	a = m.M
a:
	aj = m.G1
	Fn4497(m, aj+69162, 135, aj+1938)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		l = f
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		l = f
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		l = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = f
	goto d
i:
	if 1073741823 < w {
		f = p
		goto b
	}
	ag = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		f = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = p
	goto b
c:
	af = m.G1
	Fn4497(m, af+69162, 138, af+1938)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aR
	p = 0
	goto i
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 69190
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 29060
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, o+106803, b+16)
	a = m.M
	goto a
s:
	C = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[95])))
	t = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[96])))
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ax, t, ay)
	a = m.M
	if j == 0 {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		c = j
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	c = j
j:
	aC = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[97])))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if H == 0 {
		goto u
	}
	aE = m.T0[H].(func(*base.Module, int32, int32) int32)(m, e, G)
	a = m.M
	h = aE
v:
	if h == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = m.G32
	if aG == aH {
		goto x
	}
	N = b + 76
	k = c
	i = 0
	O = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	d = Fn4495(m, k, N, O)
	a = m.M
	if i == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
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
	if d == 0 {
		goto f
	}
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[98])))
	if aJ == 0 {
		goto m
	}
	aK = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[99])))
	g = Fn4490(m, aL)
	a = m.M
	if g == 0 {
		goto c
	}
	V = m.Env.PyObject_IsInstance(m, d, g)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if V == -1 {
		goto z
	}
	if 1073741823 < n {
		goto n
	}
	W = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if V != 0 {
		goto m
	}
	aM = m.G12
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	X = 0
	Fn4532(m, aN, X, X)
	a = m.M
	goto c
r:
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
g:
	if l2 != 0 {
		goto h
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 69190
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	au = m.G16
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = m.Env.PyErr_Format(m, av, s+96915, b)
	a = m.M
	goto a
o:
	f = 0
	goto b
f:
	ae = m.G1
	Fn4497(m, ae+69162, 137, ae+1938)
	a = m.M
	goto o
t:
	E = m.Env.PyErr_Occurred(m)
	a = m.M
	if E == 0 {
		goto A
	}
	az = m.G20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, E, aA)
	a = m.M
	if aB == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	F = Fn4500(m, t)
	a = m.M
	if F == 0 {
		goto f
	}
	c = F
	goto j
u:
	aF = m.Env.PyObject_GetAttr(m, e, G)
	a = m.M
	h = aF
	goto v
w:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ad = m.G1
	Fn4497(m, ad+69162, 137, ad+1938)
	a = m.M
	goto o
x:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
B:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto q
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	N = b + 72
	k = u
	i = v
	O = 2
	goto y
z:
	if 1073741823 < n {
		goto c
	}
	aa = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto c
m:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(Y <= 1073741823) {
		f = d
		goto b
	}
	Z = Y + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	w = Z
	p = d
	goto i
}
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, z, at, A, C, au, av, e, j, k, l, D, n, E, aw int32
	var F, G, d, ax, B, ay, az, aA, aB, aC, H, I, J, K, o, aD int32
	var aE, aF, c, L, N, O, P, aG, p, aH, aI, Q, aJ, q, R, S int32
	var h, T, U, V, W, X, Y, f, r, Z, aa, s, ab, ac, t, ad int32
	var ae, u, af, ag, v, ah, aK, aL, aM, aN, aO, ai, aj, w, ak, al int32
	var x, am, an, y, ao, ap, aq, i int32
	var ar, aP, aQ, g int64
	_, _, _, _ = ax, aB, aF, aO
	as = m.G0
	b = as - 112
	m.G0 = b
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	z = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	aP = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	C = 0
	au = m.G1
	av = Fn4926(m, l3, l1+l2<<2, b+64, b+96, C, A, au+38675)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if av < C {
		goto q
	}
	if e != 0 {
		goto r
	}
	v = b + 64
d:
	ah = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 38675
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aL
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, ah+96915, b+48)
	a = m.M
q:
	if e == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto e
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aq = m.G1
	Fn4659(m, aq+38648, 693, aq+1823)
	a = m.M
	i = 0
c:
	m.G0 = b + 112
	return i
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto h
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ac
	if ac != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto j
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		i = f
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		i = f
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	i = f
	goto c
n:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	f = X
	goto b
k:
	T = m.G1
	Fn4659(m, T+38648, 693, T+1823)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < U {
		f = 0
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	W = 0
	if V != 0 {
		f = W
		goto b
	}
	X = W
	Y = h
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = L + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < O {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
v:
	aG = m.G2
	p = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	Q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	q = Fn4943(m, aH, aG+2553, aI, c, Q, Q, aJ)
	a = m.M
	if q == 0 {
		h = c
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		f = q
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S == 0 {
		X = q
		Y = c
		goto n
	}
	f = q
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o + 38675
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 29060
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+106803, b+16)
	a = m.M
	goto a
p:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+152))
	H = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if H != 0 {
		c = H
		goto o
	}
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		h = I
		goto k
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	h = K
	goto k
l:
	if l2 != 0 {
		goto m
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 38675
	ay = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, B+96915, b)
	a = m.M
	goto a
r:
	j = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if j == 0 {
		v = b + 64 | 4
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == 0 {
		v = b + 64 | 8
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		v = b + 64 | 12
		goto d
	}
	D = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	if E < 1 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aw != 48 {
		goto p
	}
	F = m.G1
	G = E + -1
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[109]))) = G
	d = *(*int32)(unsafe.Add(a, uint32(F+946148+G<<2)+3608))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(d))) = g
	ax = m.Env.PyObject_Init(m, d, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto o
}
func Fn5272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, k, F, v, G, w, H, av, aw, x, I, y, J int32
	var l, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, e, f int32
	var aD, aE, aF, aG, P, Q, n, C, D, R, aH, S, T, g, aI, aJ int32
	var U, V, W, X, c, Y, Z, aK, o, aL, aM, aa, aN, p, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, i, s int32
	var aO, aP, aQ, t, an, ao, u, ap, aq, ar, j int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42496
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29060
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn5172(m, ar+42469, 11, ar+1420)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 42496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+106803, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	Q = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[112])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[113])))
	if R < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[113]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+952212+T<<2)+408))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	aI = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	p = Fn5275(m, aL, aK+2840, aM, c, aa, aa, aN)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		i = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	aA = m.G1
	aB = Fn5273(m, l3, F, b+56, b+72, l2, k, aA+42496)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5273(m, l3, F, b+56, b+72, l2, k, av+42496)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn5172(m, ad+42469, 11, ad+1420)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn5282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, k, F, v, G, w, H, av, aw, x, I, y, J int32
	var l, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, e, f int32
	var aD, aE, aF, aG, P, Q, n, C, D, R, aH, S, T, g, aI, aJ int32
	var U, V, W, X, c, Y, Z, aK, o, aL, aM, aa, aN, p, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, i, s int32
	var aO, aP, aQ, t, an, ao, u, ap, aq, ar, j int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29060
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn5172(m, ar+42773, 20, ar+1420)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 42800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+106803, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	Q = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	if R < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[119]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+952212+T<<2)+444))
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	aI = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	p = Fn5275(m, aL, aK+2841, aM, c, aa, aa, aN)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		i = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	aA = m.G1
	aB = Fn5273(m, l3, F, b+56, b+72, l2, k, aA+42800)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5273(m, l3, F, b+56, b+72, l2, k, av+42800)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn5172(m, ad+42773, 20, ad+1420)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn5284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, k, F, v, G, w, H, av, aw, x, I, y, J int32
	var l, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, e, f int32
	var aD, aE, aF, aG, P, Q, n, C, D, R, aH, S, T, g, aI, aJ int32
	var U, V, W, X, c, Y, Z, aK, o, aL, aM, aa, aN, p, ab, ac int32
	var h, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, i, s int32
	var aO, aP, aQ, t, an, ao, u, ap, aq, ar, j int32
	var aR, as int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 42641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 29060
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, l+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn5172(m, ar+42614, 29, ar+1420)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 42641
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, s+106803, b+32)
	a = m.M
	goto b
r:
	i = e + 2
	goto a
s:
	i = e + 3
	goto a
e:
	Q = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[124])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[125])))
	if R < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aH != 16 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[125]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+952212+T<<2)+480))
	as = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(g))) = as
	aI = m.Env.PyObject_Init(m, g, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aK = m.G2
	o = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	p = Fn5275(m, aL, aK+2842, aM, c, aa, aa, aN)
	a = m.M
	if p == 0 {
		h = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		j = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		i = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if aD == 0 {
		i = e
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aE != 0 {
		goto z
	}
	i = e + 1
	goto a
o:
	aA = m.G1
	aB = Fn5273(m, l3, F, b+56, b+72, l2, k, aA+42641)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	av = m.G1
	aw = Fn5273(m, l3, F, b+56, b+72, l2, k, av+42641)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aG == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn5172(m, ad+42614, 29, ad+1420)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+152))
	U = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		h = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	h = X
	goto h
}
func Fn5638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, b, aI, aJ, aK, aL, aM, c, L, aN, d, aO, aP, aQ, aR, N int32
	var aS, O, x, P, y, z, Q, R, A, S, aT, h, T, B, C, U int32
	var aU, V, D, f, aV, aW, aX, p, E, W, F, X, aY, Y, G, Z int32
	var aZ, aa, i, H, a0, I, a1, ab, ac, ad, q, ae, af, a2, a3, a4 int32
	var ag, a5, a6, a7, j, ah, ai, a8, aj, ak, al, r, am, an, k, ao int32
	var ap, a9, aq, ar, as, ba, at, bb, bc, bd, be, bf, s, bg, J, au int32
	var av, bh, bi, bj, bk, t, aw, ax, bl, bm, bn, bo, ay, az, bp, K int32
	var g, l, aA, aB, aC, bq, br, bs, bt, bu, bv, bw, bx, n, o, u int32
	var by, v, aD, aE, w, aF, aG, e int32
	_, _, _ = a7, bu, by
	aH = m.G0
	b = aH - 64
	m.G0 = b
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aJ)
	if aI == 0 {
		goto w
	}
	aK = m.G1
	aL = m.G34
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.Env.PyErr_SetString(m, aM, aK+58330)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
w:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
x:
	aN = m.G35
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	if l1 == d {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if -1 < aP {
		goto g
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if aQ&64 == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	if -1 < N {
		goto m
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aS&64 == 0 {
		goto m
	}
	O = 1
	if l1 == d {
		h = O
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if x == 0 {
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 <= P {
		goto A
	}
	T = 0
B:
	I = T
n:
	if I == 0 {
		goto C
	}
y:
	a1 = Fn5641(m, c)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ad
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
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
	if 0 <= a1 {
		goto f
	}
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	aF = Fn5626(m, l0, w, b+32)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(w)
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aF != 1 {
		goto D
	}
	e = aG
	goto b
f:
	ba = m.G5
	if l3 == ba {
		s = 0
		goto i
	}
	at = 0
	if l3 == at {
		s = at
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = m.G28
	if bb == bc {
		s = l3
		goto i
	}
	bd = m.G1
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+68179)
	a = m.M
	goto a
C:
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[128])))
	if a3 != a4 {
		goto E
	}
	ag = Fn5638(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	k = ag
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if k == 0 {
		goto F
	}
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a9)
	e = k
	goto b
g:
	a0 = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	I = a0
	goto n
m:
	if N&67108864 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= B {
		goto G
	}
	H = 0
q:
	I = H
	goto n
c:
	T = h
	goto B
z:
	A = l1
H:
	if A == 0 {
		goto I
	}
	S = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if S != d {
		A = S
		goto H
	}
	h = O
	goto c
A:
	y = x + 16
	z = P + -1
J:
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	R = base.B2i32(Q == d)
	if Q == d {
		h = R
		goto c
	}
	if z != 0 {
		y = y + 4
		z = z + -1
		goto J
	}
	h = R
	goto c
I:
	aT = m.G23
	h = base.B2i32(d == aT)
	goto c
G:
	C = d + 16
	U = B
K:
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if l1 == aU {
		goto L
	}
	V = U + -1
	if V != 0 {
		C = C + 4
		U = V
		goto K
	}
	D = 0
M:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+D<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if -1 < aW {
		goto d
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aX&64 == 0 {
		goto d
	}
	p = 1
	if l1 == f {
		i = p
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if E == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if W < 1 {
		goto d
	}
	F = E + 16
	X = W
O:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if aY == f {
		i = p
		goto e
	}
	Y = X + -1
	if Y == 0 {
		goto d
	}
	F = F + 4
	X = Y
	goto O
L:
	H = 1
	goto q
e:
	H = i
	goto q
P:
	i = 0
	goto e
d:
	aa = D + 1
	if aa != B {
		D = aa
		goto M
	}
	goto P
N:
	G = l1
Q:
	if G == 0 {
		goto R
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if Z != f {
		G = Z
		goto Q
	}
	i = p
	goto e
R:
	aZ = m.G23
	if f == aZ {
		i = p
		goto e
	}
	goto d
S:
	Fn5631(m, l0)
	a = m.M
	goto f
E:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[129])))
	a7 = m.Env.PyObject_GetOptionalAttr(m, c, a6, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j != 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto S
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	e = aj
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto U
	}
	ak = 1
V:
	al = 0
	r = Fn5607(m, j, b+32|4, ak+base.B2i32(l3 != al)|-2147483648, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		k = r
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		k = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = r
	goto j
U:
	ak = 2
	goto V
F:
	aq = 0
	ar = Fn5625(m, l0, b+60)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ar == 1 {
		e = as
		goto b
	}
	Fn5627(m, ar, as, 0)
	a = m.M
	e = aq
	goto b
i:
	bg = m.G5
	if l2 == bg {
		goto W
	}
	J = l2
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if av&1073741824 == 0 {
		goto Y
	}
	if J != 0 {
		goto Z
	}
	n = l1
	o = 0
	u = au
k:
	m.Env.PyErr_SetObject(m, u, n)
	a = m.M
	if s == 0 {
		goto aa
	}
	by = m.Env.PyException_SetTraceback(m, n, s)
	a = m.M
aa:
	if o == 0 {
		goto a
	}
	v = o
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
W:
	J = 0
	goto X
Y:
	if -1 < av {
		goto s
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bk&64 == 0 {
		goto s
	}
	if J == 0 {
		goto ac
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(t)+84))
	if aw&1073741824 == 0 {
		ay = aw
		goto t
	}
	ax = 0
	if t != l1 {
		goto ad
	}
	n = l2
	o = ax
	u = l1
	goto k
Z:
	bh = m.G1
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.Env.PyErr_SetString(m, bj, bh+61687)
	a = m.M
	goto a
s:
	bv = m.G1
	bw = m.G16
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	m.Env.PyErr_SetString(m, bx, bv+48154)
	a = m.M
	goto a
l:
	l = m.Env.PyObject_Call(m, l1, g, int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if l == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+87)))
	if bq&64 == 0 {
		goto ae
	}
	n = l
	o = l
	u = l1
	goto k
v:
	if K == 0 {
		goto a
	}
	g = K
	goto l
t:
	if ay&67108864 == 0 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < az {
		g = l2
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = az + 1
	g = l2
	goto l
ag:
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+84))
	ay = bo
	goto t
ac:
	bm = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	K = bm
	goto v
ad:
	bl = m.Env.PyObject_IsSubclass(m, t, l1)
	a = m.M
	switch bl + 1 {
	case 0:
		goto a
	case 1:
		goto ag
	default:
		n = l2
		o = ax
		u = t
		goto k
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bp = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	K = bp
	goto v
ae:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	br = m.G1
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+96973, b)
	a = m.M
	v = l
	goto ab
D:
	Fn5627(m, aF, aG, 0)
	a = m.M
	e = w
	goto b
}
func Fn6576(m *base.Module, l0 int32) {
	a := m.M
	var au, av, aw, ax, ay, az, aA, b, z, A, c, B, C, d, D, E int32
	var e, F, G, f, H, I, g, J, K, h, L, N, i, O, P, j int32
	var Q, R, k, S, T, l, U, V, n, W, X, o, Y, Z, p, aa int32
	var ab, q, ac, ad, r, ae, af, s, ag, ah, t, ai, aj, u, ak, al int32
	var v, am, an, w, ao, ap, x, aq, ar, aB, as, y, aC, at, aD int32
	au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+196))
	if av == 0 {
		goto a
	}
	aw = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if aw != 0 {
		goto a
	}
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+24))
	if az != ax+3478 {
		goto a
	}
	aA = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if aA != 0 {
		goto x
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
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
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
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
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto e
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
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
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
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
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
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
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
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
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto i
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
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
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto j
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto l
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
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
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto m
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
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
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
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
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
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
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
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
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	if ah != 0 {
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
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aj
	if aj != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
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
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aB = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[130])))
	if 7 < y {
		goto y
	}
	aC = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if aC != 96 {
		goto y
	}
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[130]))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(at+961620+y<<2)+uint32(_consts[131]))) = l0
	return
x:
	return
y:
	aD = *(*int32)(unsafe.Add(a, uint32(as)+160))
	m.T0[aD].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto x
}
func Fn6892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, G, av, l, H, v, I, w, J, x, aw, ax, y, K, z int32
	var L, n, ay, az, aA, A, aB, aC, N, B, C, O, aD, P, Q, D int32
	var e, f, aE, aF, aG, aH, R, S, o, E, F, T, aI, U, V, g int32
	var aJ, aK, W, X, Y, Z, c, aa, ab, aL, h, aM, aN, aO, aP, aQ int32
	var p, ac, ad, i, ae, af, ag, ah, ai, aj, d, q, ak, al, r, am int32
	var an, j, s, aR, aS, aT, t, ao, ap, u, aq, ar, as, k int32
	var aU, at int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 67734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn6255(m, as+67697, 2313, as+2714)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 67734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+106803, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	S = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[134])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[135])))
	if T < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 16 {
		goto l
	}
	U = m.G1
	V = T + -1
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[135]))) = V
	g = *(*int32)(unsafe.Add(a, uint32(U+961620+V<<2)+uint32(_consts[136])))
	at = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	p = Fn6695(m, aM, aL+3535, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		d = p
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad == 0 {
		ai = p
		aj = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		k = d
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	N = (2 - l2) & 3
	if N == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	O = N
x:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = B
		goto a
	}
	P = B + 1
	Q = O + -1
	if Q != 0 {
		B = P
		C = C + 4
		O = Q
		goto x
	}
	D = P
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = D
	f = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn6687(m, l3, H, b+56, A, b+72, l2, l, aB+67734, A)
	a = m.M
	if aC < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aw = m.G1
	ax = Fn6687(m, l3, H, b+56, x, b+72, l2, l, aw+67734, x)
	a = m.M
	if ax < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	R = e + 4
	if R != 2 {
		e = R
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	d = ai
	goto f
h:
	ae = m.G1
	Fn6255(m, ae+67697, 2313, ae+2714)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		d = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	ah = 0
	if ag != 0 {
		d = ah
		goto f
	}
	ai = ah
	aj = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	W = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if W != 0 {
		c = W
		goto t
	}
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		i = X
		goto h
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	i = Z
	goto h
}
func Fn6900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, v, J, w, K, x, aw, ax, y, L, z int32
	var N, n, ay, az, aA, A, aB, aC, O, B, C, P, aD, Q, R, D int32
	var e, f, aE, aF, aG, aH, S, T, o, E, F, U, aI, V, W, g int32
	var aJ, aK, X, Y, Z, aa, c, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, d, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, G int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 15688
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106803, b)
	a = m.M
c:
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
	Fn6255(m, at+15651, 2377, at+2714)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 15688
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+106803, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[144])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[145])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 24 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[145]))) = W
	g = *(*int32)(unsafe.Add(a, uint32(V+961620+W<<2)+uint32(_consts[146])))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	p = Fn6695(m, aM, aL+3539, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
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
		k = d
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = B
		goto a
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto x
	}
	D = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = D
	f = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn6687(m, l3, I, b+56, A, b+72, l2, l, aB+15688, A)
	a = m.M
	if aC < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aw = m.G1
	ax = Fn6687(m, l3, I, b+56, x, b+72, l2, l, aw+15688, x)
	a = m.M
	if ax < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn6255(m, af+15651, 2377, af+2714)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		c = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn7117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7008(m, aq+93961, 142, aq+808)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[152])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[153])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[153]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+971268+T<<2)+592))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	p = Fn7119(m, aK, aJ+4001, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7109(m, l3, F, b+56, b+72, l2, l, az+94911)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7109(m, l3, F, b+56, b+72, l2, l, au+94911)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7008(m, ac+93961, 142, ac+808)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7008(m, aq+94357, 230, aq+808)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[159])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[160])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[160]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+971268+T<<2)+628))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[162])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	p = Fn7119(m, aK, aJ+4002, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7109(m, l3, F, b+56, b+72, l2, l, az+94911)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7109(m, l3, F, b+56, b+72, l2, l, au+94911)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7008(m, ac+94357, 230, ac+808)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7008(m, aq+94754, 318, aq+808)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[163])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[164])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[164]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+971268+T<<2)+664))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[165])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[158])))
	p = Fn7119(m, aK, aJ+4003, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7109(m, l3, F, b+56, b+72, l2, l, az+94911)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7109(m, l3, F, b+56, b+72, l2, l, au+94911)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7008(m, ac+94754, 318, ac+808)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn7155(m, ar+94473, 94, ar+2472)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[169])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[170])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[170]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+972180+U<<2)+760))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[172])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	p = Fn7270(m, aK, aJ+4090, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7261(m, l3, G, b+56, b+72, l2, l, az+94911)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7261(m, l3, G, b+56, b+72, l2, l, au+94911)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn7155(m, ad+94473, 94, ad+2472)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn7283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn7155(m, ar+94315, 305, ar+2472)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[176])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[177])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[177]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+972180+U<<2)+832))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	p = Fn7270(m, aK, aJ+4092, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7261(m, l3, G, b+56, b+72, l2, l, az+94911)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7261(m, l3, G, b+56, b+72, l2, l, au+94911)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn7155(m, ad+94315, 305, ad+2472)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn7286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn7155(m, ar+94007, 408, ar+2472)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[181])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[181]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+972180+U<<2)+868))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[173])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[183])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	p = Fn7270(m, aK, aJ+4093, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7261(m, l3, G, b+56, b+72, l2, l, az+94911)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7261(m, l3, G, b+56, b+72, l2, l, au+94911)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn7155(m, ad+94007, 408, ad+2472)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn7295(m *base.Module) int32 {
	a := m.M
	var H, b, r, c, k, I, J, K, L, N, O, P, s, h, Q, R int32
	var S, T, U, V, W, X, Y, t, i, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, u, f, ai, aj, ak, al, am, an, ao, ap, aq, v, g, ar int32
	var as, at, au, av, aw, ax, ay, az, w, j, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, x, l, aJ, aK, aL, aM, aN, y, e, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, z, d, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, A, n, bd, be, bf, bg, B, C, D int32
	var p, E, q, F, G, o int32
	var bh, bi, bj int64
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
	k = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	N = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	s = Fn7313(m, b+44, b+48, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191]))) = s
	if s == 0 {
		goto a
	}
	h = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	t = Fn7313(m, b+40, b+48, W, X, Y, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195]))) = t
	if t == 0 {
		goto a
	}
	i = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[190])))
	u = Fn7313(m, b+36, b+48, af, ag, ah, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197]))) = u
	if u == 0 {
		goto a
	}
	f = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	bh = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bh
	an = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	v = Fn7313(m, b+32, b+48, ao, ap, aq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206]))) = v
	if v == 0 {
		goto a
	}
	g = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	av = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	bi = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bi
	aw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[208])))
	w = Fn7313(m, b+28, b+48, ax, ay, az, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209]))) = w
	if w == 0 {
		goto a
	}
	j = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	x = Fn7313(m, b+24, b+48, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[188])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[218])))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	y = Fn7313(m, b+20, b+48, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[220]))) = y
	if y == 0 {
		goto a
	}
	e = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	z = Fn7313(m, b+16, b+48, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226]))) = z
	if z == 0 {
		goto a
	}
	d = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[188])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	A = Fn7313(m, b+12, b+48, ba, bb, bc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230]))) = A
	if A == 0 {
		goto a
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	bj = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_rotl(bj, int64(32))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[188])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[204])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	B = Fn7313(m, b+8, b+48, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233]))) = B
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
func Fn7426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, E, at, l, F, v, G, w, H, au, av, x, I, y, J int32
	var n, aw, ax, ay, az, aA, K, z, A, L, aB, N, O, B, e, f int32
	var aC, aD, aE, aF, P, Q, o, C, D, R, aG, S, T, g, aH, aI int32
	var U, V, W, X, c, Y, Z, aJ, h, aK, aL, aM, aN, aO, p, aa int32
	var ab, i, ac, ad, ae, af, ag, ah, d, q, ai, aj, r, ak, al, j int32
	var s, aP, aQ, aR, t, am, an, u, ao, ap, aq, k int32
	var aS, ar int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	E = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aq = m.G1
	Fn7312(m, aq+94880, 423, aq+3488)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	Q = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[236])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[237])))
	if R < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 20 {
		goto l
	}
	S = m.G1
	T = R + -1
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[237]))) = T
	g = *(*int32)(unsafe.Add(a, uint32(S+973140+T<<2)+780))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ar
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[239])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	p = Fn7428(m, aK, aJ+4184, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		d = p
		goto f
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab == 0 {
		ag = p
		ah = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		k = d
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	L = K
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto x
	}
	B = N
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn7418(m, l3, F, b+56, b+72, l2, l, az+94911)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7418(m, l3, F, b+56, b+72, l2, l, au+94911)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	P = e + 4
	if P != 2 {
		e = P
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	d = ag
	goto f
h:
	ac = m.G1
	Fn7312(m, ac+94880, 423, ac+3488)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		d = 0
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	af = 0
	if ae != 0 {
		d = af
		goto f
	}
	ag = af
	ah = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	U = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if U != 0 {
		c = U
		goto t
	}
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		i = V
		goto h
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	i = X
	goto h
}
func Fn7432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn7312(m, ar+94261, 536, ar+3488)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[241])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[242])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[242]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+973140+U<<2)+816))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[243])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	p = Fn7428(m, aK, aJ+4185, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7418(m, l3, G, b+56, b+72, l2, l, az+94911)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7418(m, l3, G, b+56, b+72, l2, l, au+94911)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn7312(m, ad+94261, 536, ad+3488)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn7437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, f, g int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, e, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn7312(m, ar+94198, 642, ar+3488)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 94911
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[244])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[245])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 28 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[245]))) = U
	e = *(*int32)(unsafe.Add(a, uint32(T+973140+U<<2)+852))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	aH = m.Env.PyObject_Init(m, e, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
t:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[238])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[240])))
	p = Fn7428(m, aK, aJ+4186, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aD != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	az = m.G1
	aA = Fn7418(m, l3, G, b+56, b+72, l2, l, az+94911)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn7418(m, l3, G, b+56, b+72, l2, l, au+94911)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aF == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn7312(m, ad+94198, 642, ad+3488)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn8424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, H, as, o, I, w, J, x, K, at, au, y, L, z, N int32
	var p, av, aw, ax, ay, az, O, A, B, P, aA, Q, R, C, g, h int32
	var aB, aC, aD, aE, S, T, q, D, E, U, aF, V, W, i, aG, aH int32
	var X, Y, Z, aa, ab, c, ac, ad, j, aI, aJ, aK, aL, d, F, G int32
	var ae, k, e, f, af, ag, r, ah, ai, s, aj, ak, l, t, aM, aN int32
	var aO, u, al, am, v, an, ao, ap, n int32
	var aP, aq int64
	_, _, _ = ax, aG, aO
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aP
	if l3 == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto i
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto j
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 42971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 29060
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, p+106803, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	ap = m.G1
	Fn8163(m, ap+42955, 313, ap+1010)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 42971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29060
	aM = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+106803, b+32)
	a = m.M
	goto b
r:
	l = g + 2
	goto a
s:
	l = g + 3
	goto a
e:
	T = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[249])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[250])))
	if U < 1 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aF != 16 {
		goto k
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[250]))) = W
	i = *(*int32)(unsafe.Add(a, uint32(V+979972+W<<2)+2732))
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(i))) = aq
	aG = m.Env.PyObject_Init(m, i, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, i)
	a = m.M
	c = i
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ad {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ad + 1
v:
	j = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[251])))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[252])))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253])))
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	d = Fn8157(m, j+845124, 8, aI, c, aJ, aK, aL)
	a = m.M
	if d != 0 {
		goto w
	}
	F = 314
	G = c
l:
	ae = m.G1
	Fn8163(m, ae+42955, F, ae+1010)
	a = m.M
	e = 0
	f = G
f:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto m
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		n = e
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		n = e
		goto d
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		n = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		C = l2
		goto x
	}
	A = l2
	B = b + 72 + l2<<2
	P = O
y:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if aA == 0 {
		l = A
		goto a
	}
	Q = A + 1
	R = P + -1
	if R != 0 {
		A = Q
		B = B + 4
		P = R
		goto y
	}
	C = Q
x:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = C
	h = b + 72 + C<<2
z:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB == 0 {
		l = g
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aC != 0 {
		goto A
	}
	l = g + 1
	goto a
o:
	ay = m.G1
	az = Fn8352(m, l3, I, b+56, b+72, l2, o, ay+42971)
	a = m.M
	if az < 0 {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	at = m.G1
	au = Fn8352(m, l3, I, b+56, b+72, l2, o, at+42971)
	a = m.M
	if au < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto j
A:
	aD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aD == 0 {
		goto r
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aE == 0 {
		goto s
	}
	S = g + 4
	if S != 2 {
		g = S
		h = h + 16
		goto z
	}
	goto e
w:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= k {
		e = d
		f = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	if k == 1073741823 {
		e = d
		f = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		e = d
		f = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = d
	f = c
	goto f
k:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+152))
	X = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if X != 0 {
		c = X
		goto t
	}
	Y = 313
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		F = Y
		G = Z
		goto l
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	F = Y
	G = ab
	goto l
}
func Fn8805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, an, b, ao, t, u, z, ap, aq, f, o, ar, as, at, p, A int32
	var e, B, au, v, av, j, C, q, aw, ax, ay, D, E, F, az, aA int32
	var aB, G, d, aC, H, aD, I, aE, aF, c, J, K, aG, L, aH, N int32
	var aI, aJ, g, aK, O, aL, P, aM, aN, h, aO, aP, w, x, Q, R int32
	var S, T, k, i, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, r int32
	var af, ag, ah, ai, aj, l, s, ak, al, am, n int32
	var aQ int64
	_, _ = at, ay
	y = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	ao = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aQ
	if l3 == y {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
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
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 88547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107423
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, q+106803, b)
	a = m.M
b:
	am = m.G1
	Fn8606(m, am+88528, 935, am+1614)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		n = l
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		n = l
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		n = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = l
	goto c
a:
	aj = m.G1
	Fn8606(m, aj+88528, 937, aj+1614)
	a = m.M
	l = 0
	goto i
d:
	aC = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[258])))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if I == 0 {
		goto t
	}
	aE = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, H)
	a = m.M
	c = aE
u:
	if c == 0 {
		r = d
		goto j
	}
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
	aG = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[259])))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	N = *(*int32)(unsafe.Add(a, uint32(aH)+72))
	if N == 0 {
		goto v
	}
	aI = m.T0[N].(func(*base.Module, int32, int32) int32)(m, e, L)
	a = m.M
	g = aI
w:
	if g == 0 {
		goto l
	}
	aK = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[260])))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aL)+72))
	if P == 0 {
		goto x
	}
	aM = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	h = aM
y:
	if h == 0 {
		r = g
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = m.G32
	if aO == aP {
		goto z
	}
	k = c
	i = 0
	U = b + 68
	V = -2147483646
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	W = Fn8592(m, k, U, V)
	a = m.M
	if i == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto m
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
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
	if W == 0 {
		goto a
	}
	l = W
	goto i
B:
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		goto C
	}
	az = m.G20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_GivenExceptionMatches(m, F, aA)
	a = m.M
	if aB == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
C:
	G = Fn8602(m, v)
	a = m.M
	if G == 0 {
		goto a
	}
	d = G
	goto d
D:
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
f:
	B = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[256])))
	v = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[257])))
	av = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, au, v, av)
	a = m.M
	if j == 0 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		d = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
	d = j
	goto d
g:
	if l2 != 1 {
		goto s
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	e = p
	goto f
h:
	ap = m.G1
	aq = Fn8707(m, l3, l1+l2<<2, b+64, b+60, l2, t, ap+88547)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aq < 0 {
		goto D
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 88547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 107423
	ar = m.G16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, o+106803, b+32)
	a = m.M
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto h
t:
	aF = m.Env.PyObject_GetAttr(m, d, H)
	a = m.M
	c = aF
	goto u
l:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
j:
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if c == 0 {
		goto a
	}
	goto l
v:
	aJ = m.Env.PyObject_GetAttr(m, e, L)
	a = m.M
	g = aJ
	goto w
x:
	aN = m.Env.PyObject_GetAttr(m, e, O)
	a = m.M
	h = aN
	goto y
z:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
G:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
H:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto q
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	k = w
	i = x
	U = b + 64
	V = 3
	goto A
}
func Fn8809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, ay, b, az, C, D, N, aA, aB, i, t, aC, aD, aE, u, O int32
	var c, aF, P, aG, Q, aH, v, aI, aJ, aK, R, S, aL, j, T, U int32
	var E, V, aM, aN, W, X, Y, aO, w, aP, x, aQ, aR, k, q, F int32
	var l, Z, aa, ab, aS, ac, aT, ad, aU, aV, n, p, ae, af, ag, ah int32
	var y, ai, aj, aW, aX, d, G, H, ak, aY, al, aZ, am, a0, a1, o int32
	var z, an, ao, ap, aq, ar, as, r, I, J, K, e, f, g, h, at int32
	var au, A, B, av, aw, ax, s int32
	var a2 int64
	_, _ = aE, aK
	L = 0
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	az = m.G1
	a2 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a2
	if l3 == L {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 96524
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 107423
	aI = m.G16
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, v+106803, b)
	a = m.M
b:
	ax = m.G1
	Fn8606(m, ax+96505, 954, ax+1614)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
h:
	T = 956
	U = 0
	if j != 0 {
		goto r
	}
	E = 0
	e = E
	f = E
	g = E
	h = T
a:
	Fn8577(m, f)
	a = m.M
	Fn8577(m, g)
	a = m.M
	Fn8577(m, e)
	a = m.M
	at = m.G1
	Fn8606(m, at+96505, h, at+1614)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au == 0 {
		s = U
		goto d
	}
	A = au
	B = U
s:
	av = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < av {
		s = B
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aw
	if aw != 0 {
		s = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = B
	goto d
t:
	aL = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	j = aL
	goto h
u:
	if i == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
e:
	aF = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[259])))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+72))
	if Q == 0 {
		goto t
	}
	aH = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	j = aH
	goto h
f:
	if l2 != 1 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < O {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	c = u
	goto e
g:
	aA = m.G1
	aB = Fn8707(m, l3, l1+l2<<2, b+64, b+76, l2, C, aA+96524)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB < 0 {
		goto u
	}
	if l2 != 0 {
		c = i
		goto e
	}
	if i != 0 {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 96524
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 107423
	aC = m.G16
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, t+106803, b+32)
	a = m.M
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto g
r:
	V = 0
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[261])))
	W = Fn8737(m, j, aN)
	a = m.M
	if W < V {
		I = V
		J = j
		K = T
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	aO = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[259])))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto x
	}
	if x == 0 {
		goto y
	}
	aQ = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	k = aQ
z:
	q = 957
	F = 0
	if k != 0 {
		goto A
	}
	I = 0
	J = F
	K = q
i:
	e = I
	f = J
	g = 0
	h = K
	goto a
c:
	A = c
	B = r
	goto s
k:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	r = as
	goto c
x:
	if x == 0 {
		goto B
	}
	aW = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, w)
	a = m.M
	d = aW
C:
	G = 959
	H = 0
	if d != 0 {
		goto D
	}
	ak = 0
	e = ak
	f = ak
	g = H
	h = G
	goto a
y:
	aR = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	k = aR
	goto z
A:
	l = m.Env.PyNumber_Negative(m, k)
	a = m.M
	if l == 0 {
		Z = 0
		e = Z
		f = k
		g = Z
		h = q
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto l
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ab
	if ab != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	aS = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[260])))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ad == 0 {
		goto E
	}
	aU = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, c, ac)
	a = m.M
	n = aU
F:
	if n != 0 {
		goto G
	}
	e = 0
	f = F
	g = l
	h = q
	goto a
E:
	aV = m.Env.PyObject_GetAttr(m, c, ac)
	a = m.M
	n = aV
	goto F
G:
	p = m.Env.PyNumber_FloorDivide(m, l, n)
	a = m.M
	if p == 0 {
		e = 0
		f = n
		g = l
		h = q
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto m
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ag {
		goto n
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	if ah != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	y = m.Env.PyNumber_Negative(m, p)
	a = m.M
	if y == 0 {
		I = p
		J = F
		K = q
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		r = y
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj == 0 {
		ar = p
		as = y
		goto k
	}
	r = y
	goto c
B:
	aX = m.Env.PyObject_GetAttr(m, c, w)
	a = m.M
	d = aX
	goto C
D:
	aY = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[260])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if am == 0 {
		goto H
	}
	a0 = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	o = a0
I:
	if o != 0 {
		goto J
	}
	e = 0
	f = d
	g = H
	h = G
	goto a
H:
	a1 = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	o = a1
	goto I
J:
	z = m.Env.PyNumber_FloorDivide(m, d, o)
	a = m.M
	if z == 0 {
		e = o
		f = d
		g = H
		h = G
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto o
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		r = z
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		r = z
		goto c
	}
	ar = o
	as = z
	goto k
}
func Fn10278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, l, I, v, J, w, K, x, aw, ax, y, L, z int32
	var N, n, ay, az, aA, A, aB, aC, O, B, C, P, aD, Q, R, D int32
	var e, f, aE, aF, aG, aH, S, T, o, E, F, U, aI, V, W, g int32
	var aJ, aK, X, Y, Z, aa, c, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var p, ad, ae, i, af, ag, ah, ai, aj, ak, d, q, al, am, r, an int32
	var ao, j, s, aR, aS, aT, t, ap, aq, u, ar, as, at, k int32
	var aU, G int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 71963
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, n+106803, b)
	a = m.M
c:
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
	Fn10050(m, at+71936, 1133, at+1036)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 71963
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aR = m.G16
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, s+106803, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	T = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[264])))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[265])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aI != 24 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[265]))) = W
	g = *(*int32)(unsafe.Add(a, uint32(V+1013140+W<<2)+2816))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	aJ = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	p = Fn10260(m, aM, aL+5715, aN, c, aO, aP, aQ)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		d = p
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae == 0 {
		aj = p
		ak = c
		goto m
	}
	d = p
f:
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
		k = d
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		k = d
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto w
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD == 0 {
		j = B
		goto a
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto x
	}
	D = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = D
	f = b + 72 + D<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if aE == 0 {
		j = e
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aF != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	A = 0
	aB = m.G1
	aC = Fn10151(m, l3, I, b+56, A, b+72, l2, l, aB+71963, A)
	a = m.M
	if aC < A {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aw = m.G1
	ax = Fn10151(m, l3, I, b+56, x, b+72, l2, l, aw+71963, x)
	a = m.M
	if ax < x {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aH == 0 {
		goto s
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = aj
	goto f
h:
	af = m.G1
	Fn10050(m, af+71936, 1133, af+1036)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		d = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		d = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(o)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if X != 0 {
		c = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn10711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, as, b, F, u, v, G, w, H, x, I, at, au, J, av, j int32
	var K, y, L, aw, N, ax, O, z, ay, k, az, aA, aB, l, P, Q int32
	var n, R, S, o, T, A, B, C, U, aC, p, V, D, aD, W, aE int32
	var X, c, q, f, E, aF, Y, aG, d, Z, aH, aI, aa, ab, ac, e int32
	var aJ, ad, ae, af, aK, aL, aM, r, ag, ah, s, ai, aj, ak, al, g int32
	var am, an, ao, ap, t, aq, ar, h int32
	var aN, aO int64
	_, _, _ = aB, aJ, aM
	i = 0
	as = m.G0
	b = as - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	F = m.G1
	aN = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aO
	if l3 == i {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 73863
	aJ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto t
	}
	ad = e + 7696
u:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 1 {
		goto v
	}
	ae = 3
w:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	if l2 < 1 {
		goto x
	}
	af = e + 29060
y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	aK = m.G16
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, e+106803, b)
	a = m.M
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto e
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	ak = m.G1
	Fn10640(m, ak+73835, 141, ak+3015)
	a = m.M
	h = 0
b:
	m.G0 = b + 112
	return h
l:
	if f == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		h = g
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		h = g
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		h = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = g
	goto b
n:
	al = m.G1
	Fn10640(m, al+73835, 147, al+3015)
	a = m.M
	g = E
	goto l
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	aF = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	Y = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG
	d = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[275])))
	if d == E {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
z:
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[276])))
	aa = m.Env.PyObject_Vectorcall(m, aI, b+80|4, int32(-2147483645), d)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if aa == 0 {
		goto n
	}
	g = aa
	goto l
h:
	switch l2 + -1 {
	case 0:
		A = 0
		B = i
		goto p
	case 1:
		S = i
		goto q
	case 2:
		goto A
	default:
		goto s
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if l == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
i:
	at = m.G1
	au = Fn10696(m, l3, l1+l2<<2, b+80, b+64, l2, u, at+73863)
	a = m.M
	if au < 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J != 0 {
		y = J
		goto B
	}
	av = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[273])))
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	y = j
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L != 0 {
		z = L
		goto D
	}
	aw = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < N {
		goto E
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = N + 1
E:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	z = O
D:
	if l2 != 0 {
		c = y
		q = z
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay != 0 {
		c = y
		q = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 73863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 107423
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, k+106803, b+32)
	a = m.M
	goto d
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	goto i
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	goto j
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	goto k
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	if A != 0 {
		D = A
		goto J
	}
	aC = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[273])))
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	D = p
J:
	if B != 0 {
		c = D
		q = B
		goto c
	}
	aD = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < W {
		goto L
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = W + 1
L:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	c = D
	q = X
	goto c
q:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	A = o
	B = S
	goto p
A:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	S = n
	goto q
t:
	ad = e + 8377
	goto u
v:
	ae = 1
	goto w
x:
	af = e + 107423
	goto y
}
func Fn11004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, av, b, aw, y, z, J, A, ax, ay, l, r, az, aA, aB, s int32
	var K, j, B, e, L, aC, aD, N, t, aE, aF, aG, O, P, Q, R int32
	var u, aH, S, C, c, v, f, d, aI, aJ, T, aK, D, U, E, V int32
	var W, F, G, X, Y, aL, aM, aN, Z, aa, ab, ac, H, w, g, ad int32
	var ae, aO, af, aP, ag, aQ, aR, n, aS, ah, ai, o, p, aj, ak, h int32
	var i, al, am, an, ao, ap, aq, ar, k, x, as, at, au, q int32
	var aT int64
	_, _ = aB, aG
	I = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	aw = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == I {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 26161
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107423
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+106803, b)
	a = m.M
a:
	au = m.G1
	Fn10762(m, au+26130, 347, au+3421)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		q = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		q = k
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		q = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = k
	goto e
d:
	ar = m.G1
	Fn10762(m, ar+26130, 352, ar+3421)
	a = m.M
	k = B
	goto c
b:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if i == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if h == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
h:
	f = C
	d = 0
i:
	if v != 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G11
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI != aJ {
		goto v
	}
	if T <= f {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aK+f<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if U < 1073741824 {
		W = U
		F = D
		goto o
	}
	G = D
p:
	w = f + 1
	g = G
w:
	if d == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aO = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[278])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ag == 0 {
		goto x
	}
	aQ = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	n = aQ
y:
	if n != 0 {
		goto z
	}
	o = 0
	p = g
q:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		h = o
		i = c
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		h = o
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
	i = c
	goto b
A:
	R = 0
	u = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if u != 0 {
		goto B
	}
	h = R
	i = 0
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	Q = 0
	C = Q
	c = j
	v = Q
	goto h
D:
	if l == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	B = 0
	e = m.Env.PySet_New(m, B)
	a = m.M
	if e == B {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aC = m.G11
	if L == aC {
		goto E
	}
	aD = m.G13
	if L != aD {
		goto A
	}
E:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N <= 1073741823 {
		goto C
	}
	C = 0
	c = j
	v = 0
	goto h
l:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	j = s
	goto k
m:
	A = 0
	ax = m.G1
	ay = Fn10951(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, ax+26161, A)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay < A {
		goto D
	}
	if l2 != 0 {
		j = l
		goto k
	}
	if l != 0 {
		j = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 26161
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107423
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+106803, b+32)
	a = m.M
	goto a
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
B:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if S == 0 {
		h = R
		i = u
		goto b
	}
	C = -1
	c = u
	v = S
	goto h
H:
	H = 0
	if d == H {
		h = H
		i = c
		goto b
	}
	o = H
	p = d
	goto q
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if d != 0 {
		goto I
	}
	k = e
	goto c
u:
	X = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if X != 0 {
		w = f
		g = X
		goto w
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto f
	}
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn10785(m, Y, aM)
	a = m.M
	if aN == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
	G = F
	goto p
v:
	if T <= f {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		G = E
		goto p
	}
	W = V
	F = E
	goto o
I:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ab <= 1073741823) {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto c
x:
	aR = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	n = aR
	goto y
z:
	aS = m.Env.PySet_Add(m, e, n)
	a = m.M
	if aS != 0 {
		o = n
		p = g
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		f = w
		d = g
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		f = w
		d = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = w
	d = g
	goto i
}
func Fn11005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, av, b, aw, y, z, J, A, ax, ay, l, r, az, aA, aB, s int32
	var K, j, B, e, L, aC, aD, N, t, aE, aF, aG, O, P, Q, R int32
	var u, aH, S, C, c, v, f, d, aI, aJ, T, aK, D, U, E, V int32
	var W, F, G, X, Y, aL, aM, aN, Z, aa, ab, ac, H, w, g, ad int32
	var ae, aO, af, aP, ag, aQ, aR, n, aS, ah, ai, o, p, aj, ak, h int32
	var i, al, am, an, ao, ap, aq, ar, k, x, as, at, au, q int32
	var aT int64
	_, _ = aB, aG
	I = 0
	av = m.G0
	b = av - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	aw = m.G1
	aT = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	if l3 == I {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 20247
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 107423
	aE = m.G16
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, t+106803, b)
	a = m.M
a:
	au = m.G1
	Fn10762(m, au+20174, 354, au+3421)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		q = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		q = k
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	if at != 0 {
		q = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = k
	goto e
d:
	ar = m.G1
	Fn10762(m, ar+20174, 359, ar+3421)
	a = m.M
	k = B
	goto c
b:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if i == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if h == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
h:
	f = C
	d = 0
i:
	if v != 0 {
		goto u
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = m.G11
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI != aJ {
		goto v
	}
	if T <= f {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(aK+f<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if U < 1073741824 {
		W = U
		F = D
		goto o
	}
	G = D
p:
	w = f + 1
	g = G
w:
	if d == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto j
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aO = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[279])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ag == 0 {
		goto x
	}
	aQ = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, g, af)
	a = m.M
	n = aQ
y:
	if n != 0 {
		goto z
	}
	o = 0
	p = g
q:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		h = o
		i = c
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		h = o
		i = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
	i = c
	goto b
A:
	R = 0
	u = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if u != 0 {
		goto B
	}
	h = R
	i = 0
	goto b
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	Q = 0
	C = Q
	c = j
	v = Q
	goto h
D:
	if l == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	B = 0
	e = m.Env.PySet_New(m, B)
	a = m.M
	if e == B {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aC = m.G11
	if L == aC {
		goto E
	}
	aD = m.G13
	if L != aD {
		goto A
	}
E:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if N <= 1073741823 {
		goto C
	}
	C = 0
	c = j
	v = 0
	goto h
l:
	if l2 != 1 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	j = s
	goto k
m:
	A = 0
	ax = m.G1
	ay = Fn10951(m, l3, l1+l2<<2, b+64, A, b+76, l2, y, ax+20247, A)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ay < A {
		goto D
	}
	if l2 != 0 {
		j = l
		goto k
	}
	if l != 0 {
		j = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 20247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 107423
	az = m.G16
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, r+106803, b+32)
	a = m.M
	goto a
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
B:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if S == 0 {
		h = R
		i = u
		goto b
	}
	C = -1
	c = u
	v = S
	goto h
H:
	H = 0
	if d == H {
		h = H
		i = c
		goto b
	}
	o = H
	p = d
	goto q
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if d != 0 {
		goto I
	}
	k = e
	goto c
u:
	X = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if X != 0 {
		w = f
		g = X
		goto w
	}
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto f
	}
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn10785(m, Y, aM)
	a = m.M
	if aN == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
	G = F
	goto p
v:
	if T <= f {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		G = E
		goto p
	}
	W = V
	F = E
	goto o
I:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ab <= 1073741823) {
		k = e
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = e
	goto c
x:
	aR = m.Env.PyObject_GetAttr(m, g, af)
	a = m.M
	n = aR
	goto y
z:
	aS = m.Env.PySet_Add(m, e, n)
	a = m.M
	if aS != 0 {
		o = n
		p = g
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		f = w
		d = g
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		f = w
		d = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = w
	d = g
	goto i
}
func Fn11073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, b, F, as, l, G, t, H, u, I, v, at, au, w, J, x int32
	var K, n, av, aw, ax, y, ay, az, L, z, A, N, aA, O, P, B int32
	var d, e, aB, aC, aD, aE, Q, R, aF, aG, C, aH, g, S, T, aI int32
	var aJ, aK, U, c, aL, aM, D, E, V, W, X, Y, f, Z, h, aa int32
	var ab, ac, ad, ae, af, ag, ah, i, o, ai, aj, p, ak, al, j, q int32
	var aN, aO, aP, r, am, an, s, ao, ap, aq, k int32
	var aQ int64
	_, _ = ax, aP
	ar = m.G0
	b = ar - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	aQ = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[281])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aQ
	if l3 == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto i
	}
	G = l1 + l2<<2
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 45328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	av = m.G16
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, n+106803, b)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	aq = m.G1
	Fn10762(m, aq+45300, 871, aq+3421)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 45328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 29060
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, q+106803, b+32)
	a = m.M
	goto b
s:
	j = d + 2
	goto a
t:
	j = d + 3
	goto a
e:
	R = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[282])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[283])))
	aH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, aG, C, aH)
	a = m.M
	if g == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		c = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	c = g
k:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = m.G32
	if aL == aM {
		goto v
	}
	f = 0
	Z = b + 60
	h = c
	aa = -2147483647
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ab = 0
	ac = Fn10754(m, h, Z, aa, ab)
	a = m.M
	if f == ab {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto g
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if ac != 0 {
		i = ac
		goto x
	}
m:
	ah = m.G1
	Fn10762(m, ah+45300, 873, ah+3421)
	a = m.M
	i = 0
x:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		k = i
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		k = i
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		k = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = i
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto y
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
z:
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if aA == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto z
	}
	B = O
y:
	if uint32(l2+1) < 3 {
		goto e
	}
	d = B
	e = b + 72 + B<<2
A:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB == 0 {
		j = d
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aC != 0 {
		goto B
	}
	j = d + 1
	goto a
p:
	y = 0
	ay = m.G1
	az = Fn10951(m, l3, G, b+56, y, b+72, l2, l, ay+45328, y)
	a = m.M
	if az < y {
		goto b
	}
	goto n
i:
	if l2 != 2 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto e
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	v = 0
	at = m.G1
	au = Fn10951(m, l3, G, b+56, v, b+72, l2, l, at+45328, v)
	a = m.M
	if au < v {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < H {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto j
B:
	aD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aD == 0 {
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aE == 0 {
		goto t
	}
	Q = d + 4
	if Q != 2 {
		d = Q
		e = e + 16
		goto A
	}
	goto e
u:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto G
	}
	aI = m.G20
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_GivenExceptionMatches(m, T, aJ)
	a = m.M
	if aK == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	U = Fn10769(m, C)
	a = m.M
	if U == 0 {
		goto m
	}
	c = U
	goto k
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
H:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
I:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	f = E
	Z = b + 56
	h = D
	aa = 2
	goto w
}
func Fn11459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, au, b, d, y, z, h, A, B, av, u, v, C, D, E, aw int32
	var ax, g, F, G, H, I, J, K, L, N, O, P, p, Q, q, ay int32
	var az, aA, c, R, aB, S, aC, aD, aE, j, T, U, e, V, W, f int32
	var w, aF, X, aG, aH, Y, aI, aJ, aK, aL, Z, r, aa, ab, ac, ad int32
	var ae, af, ag, ah, k, l, ai, aM, x, s, aj, n, ak, al, am, an int32
	var ao, t, aN, aO, aP, ap, aq, ar, as, at, o int32
	var aQ int64
	_, _, _ = aA, aE, aP
	i = 0
	au = m.G0
	b = au - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == i {
		o = i
		goto b
	}
	y = 1
	if y < l2 {
		goto r
	}
	z = y
s:
	h = m.Env.PyTuple_FromArray(m, l1+4, z+-1)
	a = m.M
	if h != 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		o = i
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B == 0 {
		ao = i
		goto f
	}
	o = i
b:
	m.G0 = b + 96
	return o
a:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	at = m.G1
	Fn11386(m, at+41725, 131, at+1730)
	a = m.M
	o = i
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 41899
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 107423
	aN = m.G16
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, t+106803, b+48)
	a = m.M
	goto a
f:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = ao
	goto b
t:
	av = m.G1
	aQ = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[284])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aQ
	if l3 == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	if l2 == 0 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < C {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = C + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
u:
	D = 1
	if l2 < D {
		goto w
	}
	E = D
x:
	aw = m.G1
	ax = Fn11447(m, l3, l1+l2<<2, b+80, d, b+92, E, u, aw+41899, 1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax < 0 {
		goto y
	}
	if 0 < l2 {
		c = g
		goto d
	}
	F = (1 - l2) & 7
	if F == 0 {
		K = l2
		goto z
	}
	G = l2
	H = F
A:
	if g == 0 {
		goto i
	}
	I = G + 1
	J = H + -1
	if J != 0 {
		G = I
		H = J
		goto A
	}
	K = I
z:
	if uint32(l2+6) < 7 {
		c = g
		goto d
	}
	L = K + -1
B:
	if g == 0 {
		goto i
	}
	N = L + 8
	if N != 0 {
		L = N
		goto B
	}
	c = g
d:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aB = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if aB != 0 {
		goto C
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 79840
	aC = m.G17
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, S+67870, b+32)
	a = m.M
D:
	T = 0
	k = T
	l = T
c:
	Fn11373(m, k)
	a = m.M
	Fn11373(m, l)
	a = m.M
	ai = m.G1
	Fn11386(m, ai+41725, 133, ai+1730)
	a = m.M
	if c != 0 {
		goto E
	}
	n = 0
e:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		o = n
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		o = n
		goto b
	}
	ao = n
	goto f
r:
	z = l2
	goto s
j:
	if l2 < 1 {
		goto F
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Q {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Q + 1
	c = p
	goto d
w:
	E = l2
	goto x
y:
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
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 41899
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 107423
	ay = m.G16
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, q+106803, b)
	a = m.M
	goto a
l:
	if 1073741823 < x {
		n = s
		goto e
	}
	aj = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		n = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = s
	goto e
G:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	e = m.Env.PyNumber_Add(m, j, h)
	a = m.M
	if e != 0 {
		goto I
	}
	k = j
	l = 0
	goto c
C:
	j = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if j != 0 {
		goto G
	}
	goto D
I:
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
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		k = 0
		l = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(R)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aF)+64))
	if X == 0 {
		goto J
	}
	aG = m.G1
	aH = m.Env.Py_EnterRecursiveCall(m, aG+14034)
	a = m.M
	if aH != 0 {
		k = f
		l = e
		goto c
	}
	Y = m.T0[X].(func(*base.Module, int32, int32, int32) int32)(m, w, e, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Y != 0 {
		r = Y
		goto n
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI != 0 {
		k = f
		l = e
		goto c
	}
	aJ = m.G1
	aK = m.G24
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	m.Env.PyErr_SetString(m, aL, aJ+53319)
	a = m.M
	k = f
	l = e
	goto c
n:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag <= 1073741823 {
		goto K
	}
	n = c
	goto e
J:
	Z = m.Env.PyObject_Call(m, w, e, f)
	a = m.M
	if Z == 0 {
		k = f
		l = e
		goto c
	}
	r = Z
	goto n
K:
	ah = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	x = ah
	s = c
	goto l
E:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	x = aM
	s = 0
	goto l
}
func Fn11596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, e, f int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, g, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 23964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn11477(m, ar+23927, 133, ar+1690)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 23964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[287])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[288])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[288]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+1025876+U<<2)+536))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[290])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[291])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[292])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[293])))
	p = Fn11575(m, aK, aJ+6561, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn11573(m, l3, G, b+56, b+72, l2, l, az+23964)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn11573(m, l3, G, b+56, b+72, l2, l, au+23964)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn11477(m, ad+23927, 133, ad+1690)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn12045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, F, au, l, G, w, H, x, I, av, aw, y, J, z, K int32
	var n, ax, ay, az, aA, aB, L, A, B, N, aC, O, P, C, f, g int32
	var aD, aE, aF, aG, Q, R, o, D, E, S, aH, T, U, c, aI, aJ int32
	var V, W, X, Y, d, Z, aa, aK, p, aL, aM, ab, aN, q, ac, ad int32
	var h, ae, af, ag, ah, ai, aj, e, r, ak, al, s, am, an, i, t int32
	var aO, aP, aQ, u, ao, ap, v, aq, ar, as, j int32
	var aR, k int64
	_, _, _ = az, aI, aQ
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	aR = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aR
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 72469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, n+106803, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	as = m.G1
	Fn11819(m, as+72459, 197, as+1278)
	a = m.M
	j = 0
d:
	m.G0 = b + 80
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 72469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 29060
	aO = m.G16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, t+106803, b+32)
	a = m.M
	goto b
r:
	i = f + 2
	goto a
s:
	i = f + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[296])))
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[297])))
	if S < 1 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aH != 40 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[297]))) = U
	c = *(*int32)(unsafe.Add(a, uint32(T+1027700+U<<2)+3856))
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	aI = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
v:
	aK = m.G2
	p = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[298])))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[299])))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[300])))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[301])))
	q = Fn12024(m, aL, aK+6766, aM, d, ab, ab, aN)
	a = m.M
	if q == 0 {
		h = d
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = q
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		ai = q
		aj = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		j = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		j = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	if an != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = e
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		C = l2
		goto w
	}
	A = l2
	B = b + 72 + l2<<2
	N = L
x:
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if aC == 0 {
		i = A
		goto a
	}
	O = A + 1
	P = N + -1
	if P != 0 {
		A = O
		B = B + 4
		N = P
		goto x
	}
	C = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = C
	g = b + 72 + C<<2
y:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		i = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto z
	}
	i = f + 1
	goto a
o:
	aA = m.G1
	aB = Fn12005(m, l3, G, b+56, b+72, l2, l, aA+72469)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	av = m.G1
	aw = Fn12005(m, l3, G, b+56, b+72, l2, l, av+72469)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto s
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ai
	goto f
h:
	ae = m.G1
	Fn11819(m, ae+72459, 197, ae+1278)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		e = 0
		goto f
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 0
	if ag != 0 {
		e = ah
		goto f
	}
	ai = ah
	aj = h
	goto m
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		d = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		h = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	h = Y
	goto h
}
func Fn12152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, b, F, at, l, G, v, H, w, I, au, av, x, J, y, K int32
	var n, aw, ax, ay, az, aA, L, z, A, N, aB, O, P, B, e, f int32
	var aC, aD, aE, aF, Q, R, o, C, D, S, aG, T, U, g, aH, aI int32
	var V, W, X, Y, c, Z, aa, aJ, h, aK, aL, aM, aN, aO, p, ab int32
	var ac, i, ad, ae, af, ag, ah, ai, d, q, aj, ak, r, al, am, j int32
	var s, aP, aQ, aR, t, an, ao, u, ap, aq, ar, k int32
	var aS, E int64
	_, _, _ = ay, aH, aR
	as = m.G0
	b = as - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	aS = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	G = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 72971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	aw = m.G16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+106803, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	ar = m.G1
	Fn11819(m, ar+72948, 788, ar+1278)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 72971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 29060
	aP = m.G16
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, s+106803, b+32)
	a = m.M
	goto b
r:
	j = e + 2
	goto a
s:
	j = e + 3
	goto a
e:
	R = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[304])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[305])))
	if S < 1 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aG != 24 {
		goto l
	}
	T = m.G1
	U = S + -1
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[305]))) = U
	g = *(*int32)(unsafe.Add(a, uint32(T+1027700+U<<2)+4000))
	E = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	aH = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
v:
	aJ = m.G2
	h = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[298])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[306])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	p = Fn12024(m, aK, aJ+6770, aL, c, aM, aN, aO)
	a = m.M
	if p == 0 {
		i = c
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		d = p
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac == 0 {
		ah = p
		ai = c
		goto m
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if q == 0 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		k = d
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		k = d
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = d
	goto d
n:
	L = (2 - l2) & 3
	if L == 0 {
		B = l2
		goto w
	}
	z = l2
	A = b + 72 + l2<<2
	N = L
x:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if aB == 0 {
		j = z
		goto a
	}
	O = z + 1
	P = N + -1
	if P != 0 {
		z = O
		A = A + 4
		N = P
		goto x
	}
	B = O
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = B
	f = b + 72 + B<<2
y:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if aC == 0 {
		j = e
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aD != 0 {
		goto z
	}
	j = e + 1
	goto a
o:
	az = m.G1
	aA = Fn12005(m, l3, G, b+56, b+72, l2, l, az+72971)
	a = m.M
	if aA < 0 {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	au = m.G1
	av = Fn12005(m, l3, G, b+56, b+72, l2, l, au+72971)
	a = m.M
	if av < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < H {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto k
z:
	aE = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aE == 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aF == 0 {
		goto s
	}
	Q = e + 4
	if Q != 2 {
		e = Q
		f = f + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	d = ah
	goto f
h:
	ad = m.G1
	Fn11819(m, ad+72948, 788, ad+1278)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		d = 0
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	ag = 0
	if af != 0 {
		d = ag
		goto f
	}
	ah = ag
	ai = i
	goto m
l:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+152))
	V = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if V != 0 {
		c = V
		goto t
	}
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		i = W
		goto h
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	i = Y
	goto h
}
func Fn12208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, y, z, F, av, aw, h, q, ax, ay, az, r, G int32
	var c, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, e, t, L int32
	var N, aH, O, aI, P, aJ, aK, i, Q, j, R, S, T, U, aL, A int32
	var u, aM, aN, aO, V, d, W, X, aP, Y, aQ, Z, aR, aS, f, aT int32
	var v, aU, aV, aW, aa, g, ab, ac, aX, aY, ad, aZ, a0, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, B, C, D, k, l, n, o, ao, ap int32
	var w, x, aq, ar, as, p int32
	var a1 int64
	_, _ = az, aF
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	au = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == E {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 50860
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107423
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106803, b)
	a = m.M
a:
	as = m.G1
	Fn11819(m, as+50836, 1464, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 1466
	L = 0
	if e != 0 {
		goto r
	}
	N = 0
	C = N
	D = N
h:
	k = C
	l = D
	n = 0
	o = t
c:
	Fn11778(m, n)
	a = m.M
	Fn11778(m, l)
	a = m.M
	Fn11778(m, k)
	a = m.M
	ao = m.G1
	Fn11819(m, ao+50836, o, ao+1278)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		p = L
		goto b
	}
	w = ap
	x = L
s:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		p = x
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		p = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = x
	goto b
t:
	aG = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = aG
	goto g
u:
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
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[310])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = aC
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto d
f:
	av = m.G1
	aw = Fn12005(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+50860)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto u
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 50860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107423
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106803, b+32)
	a = m.M
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto f
r:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[311])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto x
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aJ
y:
	if i != 0 {
		goto z
	}
	Q = 0
	k = Q
	l = Q
	n = e
	o = t
	goto c
x:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	j = Fn11812(m, e, b+76, -2147483647)
	a = m.M
	if j == 0 {
		k = 0
		l = i
		n = e
		o = t
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aL = m.G1
	A = 0
	u = m.Env.PyObject_Str(m, j)
	a = m.M
	if u == A {
		C = j
		D = A
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[312])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn12006(m, u, aM)
	a = m.M
	if V == 0 {
		C = j
		D = A
		goto h
	}
	d = V
A:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aP = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[313])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Z == 0 {
		goto B
	}
	aR = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	f = aR
C:
	if f != 0 {
		goto D
	}
	B = 0
l:
	k = B
	l = d
	n = 0
	o = 1467
	goto c
B:
	aS = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	f = aS
	goto C
D:
	aT = m.G1
	v = m.Env.PyObject_Str(m, f)
	a = m.M
	if v == 0 {
		B = f
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[312])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn12006(m, v, aU)
	a = m.M
	if aa == 0 {
		B = f
		goto l
	}
	g = aa
E:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = 25
	ag = 31
	ah = 2
	ai = 7
	aj = Fn12049(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
	a = m.M
	if aj == 0 {
		k = 0
		l = d
		n = g
		o = t
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = c
	x = aj
	goto s
}
func Fn12209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, y, z, F, av, aw, h, q, ax, ay, az, r, G int32
	var c, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, e, t, L int32
	var N, aH, O, aI, P, aJ, aK, i, Q, j, R, S, T, U, aL, A int32
	var u, aM, aN, aO, V, d, W, X, aP, Y, aQ, Z, aR, aS, f, aT int32
	var v, aU, aV, aW, aa, g, ab, ac, aX, aY, ad, aZ, a0, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, B, C, D, k, l, n, o, ao, ap int32
	var w, x, aq, ar, as, p int32
	var a1 int64
	_, _ = az, aF
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	au = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == E {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 55085
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107423
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106803, b)
	a = m.M
a:
	as = m.G1
	Fn11819(m, as+55061, 1469, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 1471
	L = 0
	if e != 0 {
		goto r
	}
	N = 0
	C = N
	D = N
h:
	k = C
	l = D
	n = 0
	o = t
c:
	Fn11778(m, n)
	a = m.M
	Fn11778(m, l)
	a = m.M
	Fn11778(m, k)
	a = m.M
	ao = m.G1
	Fn11819(m, ao+55061, o, ao+1278)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		p = L
		goto b
	}
	w = ap
	x = L
s:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		p = x
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		p = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = x
	goto b
t:
	aG = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = aG
	goto g
u:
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
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[310])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = aC
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto d
f:
	av = m.G1
	aw = Fn12005(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+55085)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto u
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 55085
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107423
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106803, b+32)
	a = m.M
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto f
r:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[311])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto x
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aJ
y:
	if i != 0 {
		goto z
	}
	Q = 0
	k = Q
	l = Q
	n = e
	o = t
	goto c
x:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	j = Fn11812(m, e, b+76, -2147483647)
	a = m.M
	if j == 0 {
		k = 0
		l = i
		n = e
		o = t
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aL = m.G1
	A = 0
	u = m.Env.PyObject_Str(m, j)
	a = m.M
	if u == A {
		C = j
		D = A
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[312])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn12006(m, u, aM)
	a = m.M
	if V == 0 {
		C = j
		D = A
		goto h
	}
	d = V
A:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aP = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[315])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Z == 0 {
		goto B
	}
	aR = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	f = aR
C:
	if f != 0 {
		goto D
	}
	B = 0
l:
	k = B
	l = d
	n = 0
	o = 1472
	goto c
B:
	aS = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	f = aS
	goto C
D:
	aT = m.G1
	v = m.Env.PyObject_Str(m, f)
	a = m.M
	if v == 0 {
		B = f
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[312])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn12006(m, v, aU)
	a = m.M
	if aa == 0 {
		B = f
		goto l
	}
	g = aa
E:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = 25
	ag = 31
	ah = 2
	ai = 7
	aj = Fn12049(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
	a = m.M
	if aj == 0 {
		k = 0
		l = d
		n = g
		o = t
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = c
	x = aj
	goto s
}
func Fn12210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, y, z, F, av, aw, h, q, ax, ay, az, r, G int32
	var c, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, e, t, L int32
	var N, aH, O, aI, P, aJ, aK, i, Q, j, R, S, T, U, aL, A int32
	var u, aM, aN, aO, V, d, W, X, aP, Y, aQ, Z, aR, aS, f, aT int32
	var v, aU, aV, aW, aa, g, ab, ac, aX, aY, ad, aZ, a0, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, B, C, D, k, l, n, o, ao, ap int32
	var w, x, aq, ar, as, p int32
	var a1 int64
	_, _ = az, aF
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	au = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == E {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 54842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107423
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106803, b)
	a = m.M
a:
	as = m.G1
	Fn11819(m, as+54818, 1474, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 1476
	L = 0
	if e != 0 {
		goto r
	}
	N = 0
	C = N
	D = N
h:
	k = C
	l = D
	n = 0
	o = t
c:
	Fn11778(m, n)
	a = m.M
	Fn11778(m, l)
	a = m.M
	Fn11778(m, k)
	a = m.M
	ao = m.G1
	Fn11819(m, ao+54818, o, ao+1278)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		p = L
		goto b
	}
	w = ap
	x = L
s:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		p = x
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		p = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = x
	goto b
t:
	aG = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = aG
	goto g
u:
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
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[310])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = aC
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto d
f:
	av = m.G1
	aw = Fn12005(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+54842)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto u
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 54842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107423
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106803, b+32)
	a = m.M
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto f
r:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[311])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto x
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aJ
y:
	if i != 0 {
		goto z
	}
	Q = 0
	k = Q
	l = Q
	n = e
	o = t
	goto c
x:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	j = Fn11812(m, e, b+76, -2147483647)
	a = m.M
	if j == 0 {
		k = 0
		l = i
		n = e
		o = t
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aL = m.G1
	A = 0
	u = m.Env.PyObject_Str(m, j)
	a = m.M
	if u == A {
		C = j
		D = A
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[312])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn12006(m, u, aM)
	a = m.M
	if V == 0 {
		C = j
		D = A
		goto h
	}
	d = V
A:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aP = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[316])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Z == 0 {
		goto B
	}
	aR = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	f = aR
C:
	if f != 0 {
		goto D
	}
	B = 0
l:
	k = B
	l = d
	n = 0
	o = 1477
	goto c
B:
	aS = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	f = aS
	goto C
D:
	aT = m.G1
	v = m.Env.PyObject_Str(m, f)
	a = m.M
	if v == 0 {
		B = f
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[312])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn12006(m, v, aU)
	a = m.M
	if aa == 0 {
		B = f
		goto l
	}
	g = aa
E:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = 25
	ag = 31
	ah = 2
	ai = 7
	aj = Fn12049(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
	a = m.M
	if aj == 0 {
		k = 0
		l = d
		n = g
		o = t
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = c
	x = aj
	goto s
}
func Fn12262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, y, z, F, av, aw, h, q, ax, ay, az, r, G int32
	var c, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, e, t, L int32
	var N, aH, O, aI, P, aJ, aK, i, Q, j, R, S, T, U, aL, A int32
	var u, aM, aN, aO, V, d, W, X, aP, Y, aQ, Z, aR, aS, f, aT int32
	var v, aU, aV, aW, aa, g, ab, ac, aX, aY, ad, aZ, a0, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, B, C, D, k, l, n, o, ao, ap int32
	var w, x, aq, ar, as, p int32
	var a1 int64
	_, _ = az, aF
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	au = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == E {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 50860
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107423
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106803, b)
	a = m.M
a:
	as = m.G1
	Fn11819(m, as+50797, 2258, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 2260
	L = 0
	if e != 0 {
		goto r
	}
	N = 0
	C = N
	D = N
h:
	k = C
	l = D
	n = 0
	o = t
c:
	Fn11778(m, n)
	a = m.M
	Fn11778(m, l)
	a = m.M
	Fn11778(m, k)
	a = m.M
	ao = m.G1
	Fn11819(m, ao+50797, o, ao+1278)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		p = L
		goto b
	}
	w = ap
	x = L
s:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		p = x
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		p = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = x
	goto b
t:
	aG = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = aG
	goto g
u:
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
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[310])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = aC
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto d
f:
	av = m.G1
	aw = Fn12005(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+50860)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto u
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 50860
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107423
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106803, b+32)
	a = m.M
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto f
r:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[311])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto x
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aJ
y:
	if i != 0 {
		goto z
	}
	Q = 0
	k = Q
	l = Q
	n = e
	o = t
	goto c
x:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	j = Fn11812(m, e, b+76, -2147483647)
	a = m.M
	if j == 0 {
		k = 0
		l = i
		n = e
		o = t
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aL = m.G1
	A = 0
	u = m.Env.PyObject_Str(m, j)
	a = m.M
	if u == A {
		C = j
		D = A
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[312])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn12006(m, u, aM)
	a = m.M
	if V == 0 {
		C = j
		D = A
		goto h
	}
	d = V
A:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aP = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[313])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Z == 0 {
		goto B
	}
	aR = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	f = aR
C:
	if f != 0 {
		goto D
	}
	B = 0
l:
	k = B
	l = d
	n = 0
	o = 2261
	goto c
B:
	aS = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	f = aS
	goto C
D:
	aT = m.G1
	v = m.Env.PyObject_Str(m, f)
	a = m.M
	if v == 0 {
		B = f
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[312])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn12006(m, v, aU)
	a = m.M
	if aa == 0 {
		B = f
		goto l
	}
	g = aa
E:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = 25
	ag = 31
	ah = 2
	ai = 7
	aj = Fn12049(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
	a = m.M
	if aj == 0 {
		k = 0
		l = d
		n = g
		o = t
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = c
	x = aj
	goto s
}
func Fn12263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, y, z, F, av, aw, h, q, ax, ay, az, r, G int32
	var c, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, e, t, L int32
	var N, aH, O, aI, P, aJ, aK, i, Q, j, R, S, T, U, aL, A int32
	var u, aM, aN, aO, V, d, W, X, aP, Y, aQ, Z, aR, aS, f, aT int32
	var v, aU, aV, aW, aa, g, ab, ac, aX, aY, ad, aZ, a0, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, B, C, D, k, l, n, o, ao, ap int32
	var w, x, aq, ar, as, p int32
	var a1 int64
	_, _ = az, aF
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	au = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == E {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 55085
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107423
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106803, b)
	a = m.M
a:
	as = m.G1
	Fn11819(m, as+55024, 2263, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 2265
	L = 0
	if e != 0 {
		goto r
	}
	N = 0
	C = N
	D = N
h:
	k = C
	l = D
	n = 0
	o = t
c:
	Fn11778(m, n)
	a = m.M
	Fn11778(m, l)
	a = m.M
	Fn11778(m, k)
	a = m.M
	ao = m.G1
	Fn11819(m, ao+55024, o, ao+1278)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		p = L
		goto b
	}
	w = ap
	x = L
s:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		p = x
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		p = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = x
	goto b
t:
	aG = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = aG
	goto g
u:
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
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[310])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = aC
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto d
f:
	av = m.G1
	aw = Fn12005(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+55085)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto u
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 55085
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107423
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106803, b+32)
	a = m.M
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto f
r:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[311])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto x
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aJ
y:
	if i != 0 {
		goto z
	}
	Q = 0
	k = Q
	l = Q
	n = e
	o = t
	goto c
x:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	j = Fn11812(m, e, b+76, -2147483647)
	a = m.M
	if j == 0 {
		k = 0
		l = i
		n = e
		o = t
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aL = m.G1
	A = 0
	u = m.Env.PyObject_Str(m, j)
	a = m.M
	if u == A {
		C = j
		D = A
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[312])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn12006(m, u, aM)
	a = m.M
	if V == 0 {
		C = j
		D = A
		goto h
	}
	d = V
A:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aP = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[315])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Z == 0 {
		goto B
	}
	aR = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	f = aR
C:
	if f != 0 {
		goto D
	}
	B = 0
l:
	k = B
	l = d
	n = 0
	o = 2266
	goto c
B:
	aS = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	f = aS
	goto C
D:
	aT = m.G1
	v = m.Env.PyObject_Str(m, f)
	a = m.M
	if v == 0 {
		B = f
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[312])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn12006(m, v, aU)
	a = m.M
	if aa == 0 {
		B = f
		goto l
	}
	g = aa
E:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = 25
	ag = 31
	ah = 2
	ai = 7
	aj = Fn12049(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
	a = m.M
	if aj == 0 {
		k = 0
		l = d
		n = g
		o = t
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = c
	x = aj
	goto s
}
func Fn12264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, at, b, au, y, z, F, av, aw, h, q, ax, ay, az, r, G int32
	var c, aA, H, aB, I, aC, s, aD, aE, aF, J, K, aG, e, t, L int32
	var N, aH, O, aI, P, aJ, aK, i, Q, j, R, S, T, U, aL, A int32
	var u, aM, aN, aO, V, d, W, X, aP, Y, aQ, Z, aR, aS, f, aT int32
	var v, aU, aV, aW, aa, g, ab, ac, aX, aY, ad, aZ, a0, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, B, C, D, k, l, n, o, ao, ap int32
	var w, x, aq, ar, as, p int32
	var a1 int64
	_, _ = az, aF
	E = 0
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	au = m.G1
	a1 = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	if l3 == E {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto a
	}
	if y == 0 {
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
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 54842
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 107423
	aD = m.G16
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, s+106803, b)
	a = m.M
a:
	as = m.G1
	Fn11819(m, as+54780, 2268, as+1278)
	a = m.M
	p = 0
b:
	m.G0 = b + 80
	return p
g:
	t = 2270
	L = 0
	if e != 0 {
		goto r
	}
	N = 0
	C = N
	D = N
h:
	k = C
	l = D
	n = 0
	o = t
c:
	Fn11778(m, n)
	a = m.M
	Fn11778(m, l)
	a = m.M
	Fn11778(m, k)
	a = m.M
	ao = m.G1
	Fn11819(m, ao+54780, o, ao+1278)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == 0 {
		p = L
		goto b
	}
	w = ap
	x = L
s:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		p = x
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ar
	if ar != 0 {
		p = x
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = x
	goto b
t:
	aG = m.Env.PyObject_GetAttr(m, c, H)
	a = m.M
	e = aG
	goto g
u:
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
	aA = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[310])))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	if I == 0 {
		goto t
	}
	aC = m.T0[I].(func(*base.Module, int32, int32) int32)(m, c, H)
	a = m.M
	e = aC
	goto g
e:
	if l2 != 1 {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto d
f:
	av = m.G1
	aw = Fn12005(m, l3, l1+l2<<2, b+56, b+52, l2, y, av+54842)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aw < 0 {
		goto u
	}
	if l2 != 0 {
		c = h
		goto d
	}
	if h != 0 {
		c = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 54842
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 107423
	ax = m.G16
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+106803, b+32)
	a = m.M
	goto a
p:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = F + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto f
r:
	aH = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[311])))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	if P == 0 {
		goto x
	}
	aJ = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	i = aJ
y:
	if i != 0 {
		goto z
	}
	Q = 0
	k = Q
	l = Q
	n = e
	o = t
	goto c
x:
	aK = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	i = aK
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	j = Fn11812(m, e, b+76, -2147483647)
	a = m.M
	if j == 0 {
		k = 0
		l = i
		n = e
		o = t
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto i
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto j
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aL = m.G1
	A = 0
	u = m.Env.PyObject_Str(m, j)
	a = m.M
	if u == A {
		C = j
		D = A
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[312])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aO = m.G33
	if aN == aO {
		d = u
		goto A
	}
	V = Fn12006(m, u, aM)
	a = m.M
	if V == 0 {
		C = j
		D = A
		goto h
	}
	d = V
A:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto k
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aP = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[316])))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if Z == 0 {
		goto B
	}
	aR = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	f = aR
C:
	if f != 0 {
		goto D
	}
	B = 0
l:
	k = B
	l = d
	n = 0
	o = 2271
	goto c
B:
	aS = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	f = aS
	goto C
D:
	aT = m.G1
	v = m.Env.PyObject_Str(m, f)
	a = m.M
	if v == 0 {
		B = f
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[312])))
	aV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = m.G33
	if aV == aW {
		g = v
		goto E
	}
	aa = Fn12006(m, v, aU)
	a = m.M
	if aa == 0 {
		B = f
		goto l
	}
	g = aa
E:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = 25
	ag = 31
	ah = 2
	ai = 7
	aj = Fn12049(m, b+56, 3, aZ+a0+1, ae<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ae)>>(uint(ah)%32))&ai|(ad<<(uint(af)%32)>>(uint(ag)%32)+int32(uint32(ad)>>(uint(ah)%32))&ai))
	a = m.M
	if aj == 0 {
		k = 0
		l = d
		n = g
		o = t
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	w = c
	x = aj
	goto s
}
