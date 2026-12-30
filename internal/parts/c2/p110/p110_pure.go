//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p109"
	"unsafe"
)

func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aI, b, I, aJ, s, J, y, K, z, L, A, aK, aL, B, N, C int32
	var O, t, aM, aN, aO, D, aP, aQ, P, E, F, Q, aR, R, S, G int32
	var j, k, aS, aT, aU, aV, T, aW, U, d, c, aX, V, aY, aZ, W int32
	var H, a0, X, a1, Y, a2, a3, e, a4, Z, a5, aa, a6, a7, ab, ac int32
	var ad, a8, ae, a9, af, ba, bb, f, bc, ag, bd, ah, be, bf, ai, aj int32
	var ak, bg, al, bh, am, bi, bj, g, bk, an, bl, ao, bm, bn, ap, aq int32
	var ar, as, at, au, l, n, av, aw, h, ax, ay, o, p, az, aA, i int32
	var u, aB, aC, q, v, bo, bp, bq, w, aD, aE, x, aF, aG, aH, r int32
	var br int64
	_, _ = aO, bq
	aI = m.G0
	b = aI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ
	br = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	if l3 == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto i
	}
	J = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, t+104387, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aH = m.G1
	Fn225(m, aH+72572, 57, aH+2828)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21106
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, v+104387, b+32)
	a = m.M
	goto c
t:
	q = j + 2
	goto b
u:
	q = j + 3
	goto b
f:
	aW = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[2])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(aX)+76))
	if V == 0 {
		goto v
	}
	aY = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, U, d)
	a = m.M
	W = aY
w:
	H = 0
	if H <= W {
		goto x
	}
	h = 58
a:
	ax = m.G1
	Fn225(m, ax+72572, h, ax+2828)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		i = H
		goto h
	}
	o = H
	p = ay
k:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		i = o
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		i = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = o
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		r = i
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aB {
		r = i
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aC
	if aC != 0 {
		r = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	r = i
	goto e
l:
	P = (2 - l2) & 3
	if P == 0 {
		G = l2
		goto y
	}
	E = l2
	F = b + 72 + l2<<2
	Q = P
z:
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if aR == 0 {
		q = E
		goto b
	}
	R = E + 1
	S = Q + -1
	if S != 0 {
		E = R
		F = F + 4
		Q = S
		goto z
	}
	G = R
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = G
	k = b + 72 + G<<2
A:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if aS == 0 {
		q = j
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aT != 0 {
		goto B
	}
	q = j + 1
	goto b
q:
	D = 0
	aP = m.G1
	aQ = Fn351(m, l3, J, b+56, D, b+72, l2, s, aP+77019, D)
	a = m.M
	if aQ < D {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aK = m.G1
	aL = Fn351(m, l3, J, b+56, A, b+72, l2, s, aK+77019, A)
	a = m.M
	if aL < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
B:
	aU = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aU == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if aV == 0 {
		goto u
	}
	T = j + 4
	if T != 2 {
		j = T
		k = k + 16
		goto A
	}
	goto f
v:
	aZ = m.Env.PyObject_SetAttr(m, c, U, d)
	a = m.M
	W = aZ
	goto w
x:
	a0 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[3])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if Y == 0 {
		goto G
	}
	a2 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	e = a2
H:
	if e != 0 {
		goto I
	}
	h = 59
	goto a
G:
	a3 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	e = a3
	goto H
I:
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[4])))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+76))
	if aa == 0 {
		goto J
	}
	a6 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, c, Z, e)
	a = m.M
	ab = a6
K:
	if 0 <= ab {
		goto L
	}
	l = e
	n = 59
m:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		h = n
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		h = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
	goto a
J:
	a7 = m.Env.PyObject_SetAttr(m, c, Z, e)
	a = m.M
	ab = a7
	goto K
L:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	a8 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5])))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if af == 0 {
		goto M
	}
	ba = m.T0[af].(func(*base.Module, int32, int32) int32)(m, d, ae)
	a = m.M
	f = ba
N:
	if f != 0 {
		goto O
	}
	h = 60
	goto a
M:
	bb = m.Env.PyObject_GetAttr(m, d, ae)
	a = m.M
	f = bb
	goto N
O:
	bc = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[6])))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bd)+76))
	if ah == 0 {
		goto P
	}
	be = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, c, ag, f)
	a = m.M
	ai = be
Q:
	if 0 <= ai {
		goto R
	}
	l = f
	n = 60
	goto m
P:
	bf = m.Env.PyObject_SetAttr(m, c, ag, f)
	a = m.M
	ai = bf
	goto Q
R:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bg = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[7])))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if am == 0 {
		goto S
	}
	bi = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	g = bi
T:
	if g != 0 {
		goto U
	}
	h = 61
	goto a
S:
	bj = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	g = bj
	goto T
U:
	bk = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if ao == 0 {
		goto V
	}
	bm = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, g)
	a = m.M
	ap = bm
W:
	if 0 <= ap {
		goto X
	}
	l = g
	n = 61
	goto m
V:
	bn = m.Env.PyObject_SetAttr(m, c, an, g)
	a = m.M
	ap = bn
	goto W
X:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		o = as
		p = c
		goto k
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	o = au
	p = c
	goto k
}
func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, d, c, H, p, q, r, I, g, s, J, t, u, v, h, w int32
	var K, L, N, O, e, j, x, y, P, Q, R, S, f, k, z, A int32
	var T, B, C, D, U, i, l, V, W, X, n, o, Y, E, F, Z int32
	var aa, b int32
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G37
	if c != H {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto g
	}
	q = 0
h:
	r = q + l1
	if uint32(p) <= uint32(r) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(I+r<<2)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	b = g
a:
	m.G0 = d + 16
	return b
b:
	aa = Fn371(m, l0, l1)
	a = m.M
	b = aa
	goto a
f:
	J = m.G32
	if c != J {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto j
	}
	u = 0
k:
	v = u + l1
	if uint32(t) <= uint32(v) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+v<<2+16)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 1
	b = h
	goto a
g:
	q = p
	goto h
i:
	K = m.G10
	if c != K {
		goto l
	}
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)+56))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if e != 0 {
		goto m
	}
	b = 0
	goto a
j:
	u = t
	goto k
l:
	P = m.G38
	if c != P {
		goto n
	}
	Q = m.G38
	R = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	f = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if f != 0 {
		goto o
	}
	b = 0
	goto a
m:
	j = m.T0[O].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		b = j
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = j
	goto a
n:
	T = *(*int32)(unsafe.Add(a, uint32(c)+84))
	B = T & 96
	if B == 32 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if D == 0 {
		goto c
	}
	U = Fn369(m, l0, D, l1)
	a = m.M
	b = U
	goto a
o:
	k = m.T0[S].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		b = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		b = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = k
	goto a
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l == 0 {
		goto e
	}
	if -1 < l1 {
		n = l1
		o = l
		goto d
	}
	if l2 == 0 {
		n = l1
		o = l
		goto d
	}
	V = Fn370(m, l0, i, d+12)
	a = m.M
	if V != -1 {
		goto p
	}
	b = 0
	goto a
e:
	if B != 32 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if F == 0 {
		goto b
	}
	Z = Fn369(m, l0, F, l1)
	a = m.M
	b = Z
	goto a
d:
	Y = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, n)
	a = m.M
	b = Y
	goto a
p:
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = X
	o = W
	goto d
}
func Fn385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aO, b, aP, C, D, Q, E, aQ, aR, k, u, aS, aT, aU, v int32
	var R, c, S, l, aV, F, n, aW, T, G, w, aX, aY, aZ, U, V int32
	var W, H, X, a0, r, d, e, a1, Y, a2, Z, a3, a4, q, aa, a5 int32
	var a6, a7, ab, x, ac, ad, ae, af, ag, ah, I, ai, a8, aj, a9, ba int32
	var o, J, y, ak, al, am, p, bb, an, bc, ao, bd, be, ap, aq, ar int32
	var bf, as, bg, at, bh, bi, K, f, g, z, au, av, h, s, A, aw int32
	var ax, B, ay, az, aA, aB, aC, aD, aE, L, aF, aG, N, aH, aI, O int32
	var aJ, aK, i, j, aL, aM, aN, t int32
	var bj int64
	_, _ = aU, aZ
	P = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	aP = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == P {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104795
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, w+104387, b)
	a = m.M
a:
	aN = m.G1
	Fn225(m, aN+86758, 210, aN+2828)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
n:
	a1 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[9])))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if Z == 0 {
		goto v
	}
	a3 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	q = a3
w:
	if q != 0 {
		goto x
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	a5 = m.G4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = Fn224(m, l, a6)
	a = m.M
	if a7 != 0 {
		goto y
	}
	Fn227(m, l, d, r, e)
	a = m.M
	h = aa
	s = 212
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if h == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aC = m.G1
	Fn225(m, aC+86758, s, aC+2828)
	a = m.M
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aE != 0 {
		i = aE
		j = aD
		goto b
	}
	t = aD
	goto c
z:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = W + 1
A:
	H = *(*int32)(unsafe.Add(a, uint32(n)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
B:
	a0 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	r = n
	d = H
	e = a0
	goto n
C:
	if k == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
i:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = aV
D:
	n = *(*int32)(unsafe.Add(a, uint32(F)))
	if n == 0 {
		goto E
	}
	aW = m.G5
	if n != aW {
		goto z
	}
E:
	T = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if T != 0 {
		F = T
		goto D
	}
	G = 0
	r = G
	d = G
	e = G
	goto n
l:
	if l2 != 1 {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	c = v
	goto i
m:
	E = 0
	aQ = m.G1
	aR = Fn351(m, l3, l1+l2<<2, b+56, E, b+68, l2, C, aQ+86934, E)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aR < E {
		goto C
	}
	if l2 != 0 {
		c = k
		goto i
	}
	if k != 0 {
		c = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 86934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, u+104387, b+32)
	a = m.M
	goto a
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto m
v:
	a4 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	q = a4
	goto w
b:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		t = j
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aM
	if aM != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = j
	goto c
H:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	Fn227(m, l, d, r, e)
	a = m.M
	i = c
	j = K
	goto b
y:
	I = m.G1
	Fn225(m, I+86758, 212, I+2828)
	a = m.M
	Fn226(m, l, b+56, b+76, b+72)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[10])))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto I
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = a9
J:
	J = 0
	y = 214
	if o == J {
		f = J
		g = y
		goto e
	}
	ak = m.Env.PyObject_Hash(m, o)
	a = m.M
	if ak != -1 {
		goto K
	}
	f = o
	g = y
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn227(m, l, d, r, e)
	a = m.M
	if z == 0 {
		h = f
		s = g
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		h = f
		s = g
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		h = f
		s = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = f
	s = g
	goto d
x:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+92))
	x = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = r
	if x == 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ac {
		goto j
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if e == 0 {
		i = c
		j = q
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		i = c
		j = q
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		i = c
		j = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	j = q
	goto b
I:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = ba
	goto J
K:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto r
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	p = m.Env.PyLong_FromSsize_t(m, ak)
	a = m.M
	if p == 0 {
		f = J
		g = y
		goto e
	}
	bb = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[9])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if ao == 0 {
		goto L
	}
	bd = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, c, an, p)
	a = m.M
	ap = bd
M:
	if 0 <= ap {
		goto N
	}
	f = p
	g = y
	goto e
L:
	be = m.Env.PyObject_SetAttr(m, c, an, p)
	a = m.M
	ap = be
	goto M
N:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[9])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto O
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	K = bh
P:
	if K != 0 {
		goto H
	}
	f = 0
	g = 215
	goto e
O:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	K = bi
	goto P
}
func Fn429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aQ, b, aR, F, G, N, H, aS, aT, l, u, aU, aV, aW, v int32
	var O, c, aX, P, aY, Q, aZ, w, a0, a1, a2, R, S, a3, f, x int32
	var T, a4, a5, a6, a7, U, V, W, X, Y, a8, Z, a9, aa, ba, bb int32
	var g, bc, bd, be, bf, ab, ac, ad, ae, af, bg, ag, bh, ah, bi, bj int32
	var j, n, bk, ai, bl, aj, bm, bn, o, I, ak, al, am, an, h, bo int32
	var ao, bp, ap, bq, br, d, bs, bt, aq, ar, as, bu, J, y, at, k int32
	var z, au, av, aw, ax, bv, ay, bw, az, bx, by, e, aA, bz, bA, aB int32
	var aC, aD, bB, aE, K, aF, aG, aH, aI, A, B, C, D, aJ, aK, aL int32
	var p, q, r, s, aM, i, E, aN, aO, aP, t int32
	var bC int64
	_, _ = aW, a2
	L = 0
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	aR = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == L {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 9912
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104795
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, w+104387, b)
	a = m.M
a:
	aP = m.G1
	Fn225(m, aP+9861, 375, aP+2828)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
k:
	x = 379
	T = 0
	if f == T {
		D = x
		goto d
	}
	a4 = m.G12
	if f == a4 {
		goto l
	}
	a5 = m.G11
	if f == a5 {
		goto l
	}
	a6 = m.G5
	if f != a6 {
		goto z
	}
l:
	a7 = m.G12
	W = base.B2i32(f == a7)
A:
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
	if W != 0 {
		goto B
	}
	a8 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5])))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if aa == 0 {
		goto C
	}
	ba = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	g = ba
D:
	if g == 0 {
		D = x
		goto d
	}
	bc = m.G12
	if g == bc {
		goto n
	}
	bd = m.G11
	if g == bd {
		goto n
	}
	be = m.G5
	if g != be {
		goto E
	}
n:
	bf = m.G12
	ad = base.B2i32(g == bf)
F:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if ad == 0 {
		goto G
	}
B:
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto H
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	j = bi
I:
	n = 380
	if j == 0 {
		D = n
		goto d
	}
	bk = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aj == 0 {
		goto J
	}
	bm = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	o = bm
K:
	if o != 0 {
		goto L
	}
	A = 0
	B = j
	C = n
f:
	p = A
	q = B
	r = 0
	s = C
e:
	Fn206(m, q)
	a = m.M
	Fn206(m, p)
	a = m.M
	Fn206(m, r)
	a = m.M
	aM = m.G1
	Fn225(m, aM+9861, s, aM+2828)
	a = m.M
	i = T
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = i
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aN {
		t = i
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aO
	if aO != 0 {
		t = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = i
	goto c
M:
	a3 = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	f = a3
	goto k
N:
	if l == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
g:
	aX = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[3])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if Q == 0 {
		goto M
	}
	aZ = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	f = aZ
	goto k
i:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	c = v
	goto g
j:
	H = 0
	aS = m.G1
	aT = Fn351(m, l3, l1+l2<<2, b+64, H, b+76, l2, F, aS+9912, H)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aT < H {
		goto N
	}
	if l2 != 0 {
		c = l
		goto g
	}
	if l != 0 {
		c = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 9912
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, u+104387, b+32)
	a = m.M
	goto a
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < N {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = N + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto j
p:
	aL = 0
	p = aJ
	q = aL
	r = aL
	s = aK
	goto e
d:
	aJ = 0
	aK = D
	goto p
z:
	U = 0
	V = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if V < U {
		A = U
		B = f
		C = x
		goto f
	}
	W = V
	goto A
q:
	aI = 0
	p = aI
	q = aI
	r = aG
	s = aH
	goto e
G:
	bv = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[7])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if az == 0 {
		goto Q
	}
	bx = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	e = bx
R:
	aA = 382
	if e == 0 {
		D = aA
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G32
	if bz != bA {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB <= 1073741823 {
		goto T
	}
	i = e
	goto b
C:
	bb = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	g = bb
	goto D
E:
	ab = 0
	ac = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ab <= ac {
		ad = ac
		goto F
	}
	p = 0
	q = g
	r = ab
	s = x
	goto e
H:
	bj = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	j = bj
	goto I
J:
	bn = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	o = bn
	goto K
L:
	I = Fn415(m, j, o)
	a = m.M
	if I == 0 {
		A = o
		B = j
		C = n
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		aG = I
		aH = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	bo = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[7])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if ap == 0 {
		goto U
	}
	bq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	d = bq
V:
	if d == 0 {
		aJ = h
		aK = n
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bt = m.G32
	if bs != bt {
		goto W
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if aq <= 1073741823 {
		goto X
	}
	k = d
h:
	z = m.Env.PyNumber_Add(m, h, k)
	a = m.M
	if z == 0 {
		A = h
		B = k
		C = n
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if aw <= 1073741823 {
		goto Y
	}
	i = z
	goto b
U:
	br = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	d = br
	goto V
u:
	if 1073741823 < J {
		k = y
		goto h
	}
	at = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		k = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = y
	goto h
W:
	as = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if as != 0 {
		goto Z
	}
	p = h
	q = 0
	r = d
	s = n
	goto e
X:
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	J = ar
	y = d
	goto u
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	J = bu
	y = as
	goto u
Y:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		i = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = z
	goto b
Q:
	by = m.Env.PyObject_GetAttr(m, c, ay)
	a = m.M
	e = by
	goto R
v:
	if 1073741823 < K {
		goto w
	}
	aF = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	i = aE
	goto b
S:
	aD = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if aD == 0 {
		aG = e
		aH = aA
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	aE = aD
	K = bB
	goto v
T:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	aE = e
	K = aC
	goto v
}
func Fn478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, F, aF, y, z, G, A, aG, aH, H, aI, I, aJ, J, i int32
	var aK, o, aL, aM, aN, p, K, L, B, N, aO, O, aP, aQ, aR, q int32
	var aS, aT, aU, r, P, Q, R, S, s, C, aV, aW, T, l, j, U int32
	var aX, t, aY, f, V, W, aZ, a0, a1, X, Y, Z, a2, a3, a4, aa int32
	var g, a5, ab, a6, ac, a7, a8, d, u, ad, ae, a9, ba, af, ag, D int32
	var ah, ai, aj, ak, al, h, bb, am, bc, an, bd, be, e, v, ao, ap int32
	var bf, bg, aq, ar, E, as, at, au, av, aw, ax, ay, c, az, k, w int32
	var aA, aB, x, aC, aD, n int32
	var bh int64
	_, _ = aN, aU
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	F = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bh
	if l3 == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto e
	}
	if y == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 9403
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 104795
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, q+104387, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if r == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	R = m.G1
	Fn225(m, R+9390, 862, R+2828)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		n = k
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		n = k
		goto d
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	n = k
	goto d
a:
	az = m.G1
	Fn225(m, az+9390, c, az+2828)
	a = m.M
	k = 0
	goto g
b:
	U = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[13])))
	t = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, aX, t, aY)
	a = m.M
	if l == 0 {
		goto w
	}
	if f == 0 {
		goto x
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		h = f
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V + 1
	h = f
m:
	bb = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[15])))
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if an == 0 {
		goto y
	}
	bd = m.T0[an].(func(*base.Module, int32, int32) int32)(m, h, am)
	a = m.M
	e = bd
z:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto A
	}
	if 1073741823 < v {
		goto n
	}
	ao = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ap + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	aq = m.Env.PyObject_VectorcallMethod(m, bg, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto i
	}
	E = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		at = E
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto i
	}
	at = as
C:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if aq != 0 {
		k = aq
		goto g
	}
	c = 870
	goto a
o:
	S = m.G12
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C = base.B2i32(i == S)
	if i == S {
		l = C
		j = s
		goto b
	}
	aV = m.G11
	if i == aV {
		l = C
		j = s
		goto b
	}
	aW = m.G5
	if i == aW {
		l = C
		j = s
		goto b
	}
	T = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= T {
		l = T
		j = s
		goto b
	}
	c = 869
	goto a
k:
	if l2 != 1 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aO = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < O {
		goto E
	}
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(aP))) = O + 1
E:
	aQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l = 1
	j = aR
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = L
	if L != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
l:
	A = 0
	aG = m.G1
	aH = Fn351(m, l3, l1+l2<<2, b+56, A, b+72, l2, y, aG+9403, A)
	a = m.M
	if aH < A {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H != 0 {
		i = H
		goto F
	}
	aI = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < I {
		goto G
	}
	aJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I + 1
G:
	J = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	i = J
F:
	if l2 != 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 9403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104795
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, o+104387, b+32)
	a = m.M
	goto e
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	goto l
p:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	c = ax
	goto a
w:
	if f == 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		g = f
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	g = f
q:
	a5 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[15])))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ac == 0 {
		goto J
	}
	a7 = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, g, ab)
	a = m.M
	d = a7
K:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto L
	}
	if 1073741823 < u {
		goto r
	}
	ad = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	af = m.Env.PyObject_VectorcallMethod(m, ba, b+56, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto j
	}
	D = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		ai = D
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah
N:
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if af != 0 {
		k = af
		goto g
	}
	c = 871
	goto a
x:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto s
	}
	aZ = m.G17
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_GivenExceptionMatches(m, W, a0)
	a = m.M
	if a1 != 0 {
		goto O
	}
	c = 870
	goto a
s:
	X = Fn244(m, t)
	a = m.M
	if X != 0 {
		h = X
		goto m
	}
	c = 870
	goto a
O:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
I:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto t
	}
	a2 = m.G17
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_GivenExceptionMatches(m, Z, a3)
	a = m.M
	if a4 != 0 {
		goto P
	}
	c = 871
	goto a
t:
	aa = Fn244(m, t)
	a = m.M
	if aa != 0 {
		g = aa
		goto q
	}
	c = 871
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
J:
	a8 = m.Env.PyObject_GetAttr(m, g, ab)
	a = m.M
	d = a8
	goto K
L:
	if !(u <= 1073741823) {
		c = 871
		goto a
	}
	ak = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	al = 871
	if ak == 0 {
		ax = al
		ay = g
		goto p
	}
	c = al
	goto a
y:
	be = m.Env.PyObject_GetAttr(m, h, am)
	a = m.M
	e = be
	goto z
A:
	if !(v <= 1073741823) {
		c = 870
		goto a
	}
	av = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	aw = 870
	if av != 0 {
		c = aw
		goto a
	}
	ax = aw
	ay = h
	goto p
}
func Fn506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, F, aK, w, x, G, y, H, z, aL, aM, I, aN, J, aO int32
	var K, A, aP, o, aQ, aR, aS, p, L, N, q, O, B, C, P, aT int32
	var Q, aU, R, r, d, S, T, aV, D, aW, j, U, i, aX, V, W int32
	var X, aY, aZ, a0, s, Y, Z, aa, ab, a1, a2, a3, ac, e, a4, ad int32
	var a5, ae, a6, a7, c, af, ag, ah, a8, g, ai, a9, ba, k, aj, ak int32
	var al, am, an, ao, ap, l, f, aq, ar, as, at, au, av, aw, ax, bb int32
	var bc, ay, az, aA, aB, aC, aD, E, aE, t, u, aF, aG, h, v, aH int32
	var aI, n int32
	var bd int64
	_, _, _ = aS, aX, a0
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	F = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	bd = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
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
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 46237
	aX = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	V = i + 4536
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 1 {
		goto D
	}
	W = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	if l2 < 1 {
		goto F
	}
	X = i + 21106
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, i+104387, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	aa = m.G1
	Fn225(m, aa+46224, 1131, aa+2828)
	a = m.M
	n = 0
c:
	m.G0 = b + 80
	return n
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		n = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		n = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		n = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = h
	goto c
o:
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		h = t
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	if aG != 0 {
		h = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = t
	goto d
a:
	aD = m.G1
	Fn225(m, aD+46224, 1137, aD+2828)
	a = m.M
	E = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == E {
		h = E
		goto d
	}
	t = E
	u = aE
	goto o
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483646), int32(0))
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto q
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if ay != 0 {
		t = ay
		u = d
		goto o
	}
	goto a
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if f == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if f == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
t:
	l = 0
	f = ap
	goto r
e:
	ap = 0
	goto t
k:
	a4 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[15])))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if ae == 0 {
		goto I
	}
	a6 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, e, ad)
	a = m.M
	c = a6
J:
	if c != 0 {
		goto K
	}
	l = e
	f = 0
	goto r
L:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto M
	}
	a1 = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ab, a2)
	a = m.M
	if a3 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ac = Fn244(m, D)
	a = m.M
	if ac == 0 {
		goto e
	}
	e = ac
	goto k
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S + 1
N:
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	aW = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aV, D, aW)
	a = m.M
	if j == 0 {
		goto L
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		e = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = U + 1
	e = j
	goto k
l:
	switch l2 + -1 {
	case 0:
		B = 0
		goto u
	case 1:
		goto O
	default:
		goto A
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	z = 0
	aL = m.G1
	aM = Fn351(m, l3, l1+l2<<2, b+64, z, b+56, l2, w, aL+46237, z)
	a = m.M
	if aM < z {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I != 0 {
		A = I
		goto P
	}
	aN = m.G11
	J = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < J {
		goto Q
	}
	aO = m.G11
	*(*int32)(unsafe.Add(a, uint32(aO))) = J + 1
Q:
	K = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	A = K
P:
	if l2 != 0 {
		r = A
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP != 0 {
		r = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 46237
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 104795
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, o+104387, b+32)
	a = m.M
	goto g
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < H {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = H + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	goto m
z:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < G {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = G + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto n
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	if B != 0 {
		r = B
		goto f
	}
	aT = m.G11
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < Q {
		goto U
	}
	aU = m.G11
	*(*int32)(unsafe.Add(a, uint32(aU))) = Q + 1
U:
	R = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	r = R
	goto f
O:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < O {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = O + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	B = q
	goto u
B:
	V = i + 5039
	goto C
D:
	W = 1
	goto E
F:
	X = i + 104795
	goto G
I:
	a7 = m.Env.PyObject_GetAttr(m, e, ad)
	a = m.M
	c = a7
	goto J
K:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto v
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a8 = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[20])))
	if g == 0 {
		ap = c
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
X:
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[22])))
	k = m.Env.PyObject_VectorcallMethod(m, ba, b+64, int32(-2147483646), g)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if k != 0 {
		goto H
	}
	goto e
	goto e
}
func Fn512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aM, b, aN, w, x, J, y, aO, aP, i, p, aQ, aR, aS, q int32
	var K, z, L, aT, N, A, aU, O, aV, r, aW, aX, aY, P, Q, aZ int32
	var c, R, S, B, a0, T, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, s, U, V, bc, bd, g, C, W, X, Y, Z, be, D, bf, j int32
	var aa, ab, bg, bh, bi, ac, f, E, bj, bk, k, bl, bm, F, G, ad int32
	var ae, af, ag, l, ah, ai, bn, aj, n, t, ak, al, am, an, ao, ap int32
	var o, aq, ar, as, at, au, av, aw, H, ax, ay, az, aA, aB, d, e int32
	var h, u, aC, aD, aE, aF, aG, aH, aI, v, aJ, aK, aL int32
	var bo int64
	_, _ = aS, aY
	I = 0
	aM = m.G0
	b = aM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aN = m.G1
	bo = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bo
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
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 41488
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 104795
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+104387, b)
	a = m.M
b:
	aL = m.G1
	Fn225(m, aL+41475, 1176, aL+2828)
	a = m.M
c:
	m.G0 = b + 80
	return 0
k:
	R = 1180
	S = 0
	if c != 0 {
		goto x
	}
	d = 0
	e = S
	h = R
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	aG = m.G1
	Fn225(m, aG+41475, h, aG+2828)
	a = m.M
	if d == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
y:
	aZ = m.Env.PyObject_GetAttr(m, A, N)
	a = m.M
	c = aZ
	goto k
z:
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	aT = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	O = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if O == L {
		goto y
	}
	aV = m.T0[O].(func(*base.Module, int32, int32) int32)(m, A, N)
	a = m.M
	c = aV
	goto k
i:
	if l2 != 1 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = K + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	z = q
	goto g
j:
	y = 0
	aO = m.G1
	aP = Fn351(m, l3, l1+l2<<2, b+64, y, b+60, l2, w, aO+41488, y)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP < y {
		goto z
	}
	if l2 != 0 {
		z = i
		goto g
	}
	if i != 0 {
		z = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 41488
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, p+104387, b+32)
	a = m.M
	goto b
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto j
x:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G25
	if B != a0 {
		goto C
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
E:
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
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[25])))
	g = Fn435(m, b+76, bd)
	a = m.M
	if g != 0 {
		goto F
	}
	d = 0
	e = S
	h = R
	goto a
m:
	d = g
	e = 0
	h = 1181
	goto a
n:
	d = aA
	e = 0
	h = aB
	goto a
o:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aA = ax
	aB = az
	goto n
G:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at < 1073741824 {
		goto H
	}
	au = m.G1
	Fn225(m, au+41475, 1180, au+2828)
	a = m.M
	goto d
C:
	a1 = m.G24
	if B != a1 {
		goto I
	}
	a2 = m.G24
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+44))
	a4 = m.T0[a3].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = a4
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	if s == 0 {
		goto G
	}
	goto E
I:
	a5 = m.G23
	if B == a5 {
		a6 = m.G23
		a7 = *(*int32)(unsafe.Add(a, uint32(a6)+44))
		a8 = m.T0[a7].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = a8
		goto p
	}
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[24])))
	bb = m.Env.PyObject_Format(m, c, ba)
	a = m.M
	s = bb
	goto p
F:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	Z = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[13])))
	D = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[26])))
	bf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, be, D, bf)
	a = m.M
	if j == Y {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		f = j
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	f = j
r:
	E = 1181
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[27])))
	k = m.Env.PyUnicode_Concat(m, g, bk)
	a = m.M
	if k == 0 {
		d = g
		e = f
		h = E
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = m.G22
	if bl == bm {
		goto K
	}
	l = f
	ah = b + 68
	ai = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	aj = 0
	n = Fn236(m, l, ah, ai, aj)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == aj {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if n == 0 {
		aA = g
		aB = E
		goto n
	}
	o = 0
	Fn273(m, n, o, o, o)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		d = g
		e = o
		h = E
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = 1181
	if ar == 0 {
		ax = g
		ay = n
		az = as
		goto o
	}
	d = g
	e = o
	h = as
	goto a
J:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto M
	}
	bg = m.G17
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_GivenExceptionMatches(m, ab, bh)
	a = m.M
	if bi == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ac = Fn244(m, D)
	a = m.M
	if ac == 0 {
		goto m
	}
	f = ac
	goto r
K:
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
N:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
O:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	l = G
	ah = b + 64
	ai = 2
	goto L
H:
	av = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	aw = 1180
	H = 0
	if av != 0 {
		d = H
		e = H
		h = aw
		goto a
	}
	ax = H
	ay = c
	az = aw
	goto o
}
func Fn537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aL, b, aM, y, z, J, A, aN, aO, i, t, aP, aQ, aR, u int32
	var K, d, L, aS, B, aT, k, N, v, aU, aV, aW, O, P, Q, aX int32
	var aY, aZ, R, f, a0, S, a1, T, a2, a3, e, w, U, V, W, a4 int32
	var a5, c, X, C, Y, Z, aa, a6, ab, a7, a8, a9, ba, l, D, ac int32
	var ad, bb, ae, bc, bd, be, bf, bg, af, bh, ag, bi, n, bj, ah, E int32
	var bk, bl, ai, bm, bn, o, F, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, bo, bp, G, H, at, au, av, aw, j, ax, p, ay, az, aA, aB int32
	var aC, aD, aE, g, h, aF, q, r, aG, aH, x, aI, aJ, aK, s int32
	var bq int64
	_, _ = aR, aW
	I = 0
	aL = m.G0
	b = aL - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	aM = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bq
	if l3 == I {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 50450
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104795
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, v+104387, b)
	a = m.M
b:
	aK = m.G1
	Fn225(m, aK+50437, 1456, aK+2828)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
o:
	if q == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		s = r
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		s = r
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = r
	goto c
a:
	aF = m.G1
	Fn225(m, aF+50437, h, aF+2828)
	a = m.M
	q = g
	r = 0
	goto o
d:
	g = 0
	h = 1460
	goto a
g:
	a0 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[15])))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if T == 0 {
		goto v
	}
	a2 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	e = a2
w:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if e == 0 {
		goto x
	}
	if 1073741823 < w {
		goto p
	}
	U = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
y:
	W = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a5, b+56, int32(-2147483646), int32(0))
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto h
	}
	C = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		Z = C
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y
z:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	if c == 0 {
		goto d
	}
	a6 = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[29])))
	if c == ab {
		goto i
	}
	a7 = m.G5
	if c == a7 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G25
	if a8 != a9 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ba != 1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = l & 32
	ac = int32(uint32(l)>>2) & 7
	if ac == 1 {
		goto B
	}
	if ac != 2 {
		goto C
	}
	if D == 0 {
		goto D
	}
	if l&64 != 0 {
		goto E
	}
	ad = 28
F:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad))))
	n = bb
e:
	if n == 126 {
		goto i
	}
j:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
G:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = m.G22
	if bo == bp {
		goto H
	}
	j = 0
	ax = b + 60
	p = d
	ay = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	az = 0
	aA = Fn236(m, p, ax, ay, az)
	a = m.M
	if j == az {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if aA != 0 {
		q = c
		r = aA
		goto o
	}
	g = c
	h = 1463
	goto a
J:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto K
	}
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Q, aY)
	a = m.M
	if aZ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	R = Fn244(m, B)
	a = m.M
	if R == 0 {
		goto d
	}
	f = R
	goto g
L:
	if i == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	L = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[13])))
	B = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	aT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aS, B, aT)
	a = m.M
	if k == 0 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		f = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = N + 1
	f = k
	goto g
m:
	if l2 != 1 {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	d = u
	goto l
n:
	A = 0
	aN = m.G1
	aO = Fn351(m, l3, l1+l2<<2, b+56, A, b+52, l2, y, aN+50450, A)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aO < A {
		goto L
	}
	if l2 != 0 {
		d = i
		goto l
	}
	if i != 0 {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 50450
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104795
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, t+104387, b+32)
	a = m.M
	goto b
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto n
v:
	a3 = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	e = a3
	goto w
r:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	g = ap
	h = aq
	goto a
x:
	if 1073741823 < w {
		goto d
	}
	am = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	an = 1460
	ao = 0
	if am != 0 {
		g = ao
		h = an
		goto a
	}
	ap = ao
	aq = an
	ar = f
	goto r
i:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	ai = 1462
	bm = m.G6
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	o = Fn236(m, bn, b+60, -2147483647, E)
	a = m.M
	if o == E {
		g = c
		h = ai
		goto a
	}
	F = 0
	Fn273(m, o, F, F, F)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		g = c
		h = ai
		goto a
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	al = 1462
	if ak == 0 {
		ap = c
		aq = al
		ar = o
		goto r
	}
	g = c
	h = al
	goto a
A:
	bj = m.Env.PyObject_RichCompare(m, c, ab, int32(2))
	a = m.M
	ah = Fn359(m, bj)
	a = m.M
	if 0 <= ah {
		goto O
	}
	g = c
	h = 1461
	goto a
C:
	if D == 0 {
		goto P
	}
	if l&64 != 0 {
		goto Q
	}
	af = 28
R:
	ag = c + af
S:
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	n = bi
	goto e
D:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	n = bg
	goto e
B:
	if D == 0 {
		goto T
	}
	if l&64 != 0 {
		goto U
	}
	ae = 28
V:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae))))
	n = bc
	goto e
E:
	ad = 20
	goto F
T:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	n = be
	goto e
U:
	ae = 20
	goto V
P:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ag = bh
	goto S
Q:
	af = 20
	goto R
O:
	if ah == 0 {
		goto j
	}
	goto i
H:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = at + 1
W:
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
X:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto s
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	j = H
	ax = b + 56
	p = G
	ay = 2
	goto I
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, J, aH, q, K, x, L, y, N, z, aI, aJ, A, O, B int32
	var P, r, aK, aL, aM, C, aN, aO, Q, D, E, R, aP, S, T, F int32
	var e, f, aQ, aR, aS, aT, U, c, V, aU, W, aV, G, aW, i, X int32
	var Y, aX, aY, aZ, Z, d, a0, a1, H, I, aa, ab, ac, ad, ae, g int32
	var j, af, ag, h, ah, ai, aj, ak, k, al, am, a2, a3, an, ao, ap int32
	var aq, ar, l, as, at, au, av, aw, n, s, ax, ay, t, az, aA, o int32
	var u, a4, a5, a6, v, aB, aC, w, aD, aE, aF, p int32
	var a7 int64
	_, _ = aM, a6
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	a7 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto k
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 42034
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+104387, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aF = m.G1
	Fn702(m, aF+42007, 76, aF+1578)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 42034
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, u+104387, b+32)
	a = m.M
	goto b
y:
	o = e + 2
	goto a
z:
	o = e + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	W = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = X + 1
	d = i
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G22
	if a0 == a1 {
		goto C
	}
	ae = b + 60
	g = 0
	j = d
	af = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ag = 0
	h = Fn701(m, j, ae, af, ag)
	a = m.M
	if g == ag {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		goto h
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if h == 0 {
		goto i
	}
	k = Fn812(m, h, aU)
	a = m.M
	if k == 0 {
		l = h
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto r
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if an != 0 {
		n = an
		goto E
	}
f:
	aw = m.G1
	Fn702(m, aw+42007, 78, aw+1578)
	a = m.M
	n = 0
E:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = n
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		p = n
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		p = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = n
	goto d
s:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto F
	}
	D = l2
	E = b + 72 + l2<<2
	R = Q
G:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP == 0 {
		o = D
		goto a
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto G
	}
	F = S
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	e = F
	f = b + 72 + F<<2
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ == 0 {
		o = e
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 0 {
		goto I
	}
	o = e + 1
	goto a
v:
	C = 0
	aN = m.G1
	aO = Fn785(m, l3, K, b+56, C, b+72, l2, q, aN+42034, C)
	a = m.M
	if aO < C {
		goto b
	}
	goto s
k:
	if l2 != 2 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = 0
	aI = m.G1
	aJ = Fn785(m, l3, K, b+56, z, b+72, l2, q, aI+42034, z)
	a = m.M
	if aJ < z {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto s
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto l
I:
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aS == 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aT == 0 {
		goto z
	}
	U = e + 4
	if U != 2 {
		e = U
		f = f + 16
		goto H
	}
	goto e
o:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if l == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto f
i:
	l = 0
	goto o
B:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto N
	}
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, Y, aY)
	a = m.M
	if aZ == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	Z = Fn709(m, G)
	a = m.M
	if Z == 0 {
		goto i
	}
	d = Z
	goto m
C:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
P:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ae = b + 56
	g = I
	j = H
	af = 2
	goto D
}
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, b, f, a8, a9, ba, bb, bc, bd, k, X, g, be, Y, Z, w int32
	var s, D, E, bf, n, c, x, F, bg, bh, G, aa, y, ab, ac, o int32
	var ad, ae, bi, bj, h, af, ag, bk, bl, bm, bn, ah, ai, aj, ak, al int32
	var am, an, ao, ap, p, aq, ar, bo, bp, i, as, at, bq, br, bs, bt int32
	var au, av, aw, ax, H, ay, bu, az, z, aA, aB, l, j, aC, aD, aE int32
	var aF, bv, aG, aH, bw, d, bx, e, by, bz, bA, bB, aI, bC, aJ, I int32
	var aK, J, K, aL, aM, L, aN, bD, t, aO, N, O, aP, bE, aQ, P int32
	var q, bF, bG, bH, A, Q, aR, R, aS, bI, aT, S, aU, bJ, aV, u int32
	var T, bK, U, B, aW, aX, C, aY, aZ, a0, bL, bM, r, v, a1, a2 int32
	var bN, bO, a3, a4, a5, a6, V, W int32
	a7 = m.G0
	b = a7 - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a8 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		W = 0
	}
n:
	m.G0 = b + 32
	return W
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn913(m, l0)
	a = m.M
	W = V
	goto n
a:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bv == 0 {
		goto F
	}
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+88))
	if aH != 0 {
		goto G
	}
	d = 0
H:
	bx = m.G27
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	if d == e {
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+84))
	if -1 < bz {
		goto i
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if bA&64 == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bB)+84))
	if -1 < aI {
		goto o
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if bC&64 == 0 {
		goto o
	}
	aJ = 1
	if d == e {
		t = aJ
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if I == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if 1 <= aK {
		goto K
	}
	aO = 0
L:
	U = aO
p:
	if U == 0 {
		goto b
	}
I:
	Fn887(m, aG, b+16, b+28, b+24)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if C == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a0 + 38495
	bL = m.G6
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	r = m.Env.PyObject_CallFunction(m, bM, a0+21106, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != 0 {
		goto M
	}
	if v == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 == 0 {
		a5 = v
		goto q
	}
b:
	a6 = m.G1
	Fn886(m, a6+29050, 189, a6+2447)
	a = m.M
F:
	V = 0
	goto h
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	if j == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	x = n
	F = n << 2
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg <= x {
		goto O
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(bh+F)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
P:
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	if y == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		goto l
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	if ac != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ad + 1
Q:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	h = m.Env.PyObject_VectorcallMethod(m, bj, b+16, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	bk = m.G12
	if h == bk {
		goto u
	}
	bl = m.G11
	if h == bl {
		goto u
	}
	bm = m.G5
	if h != bm {
		goto R
	}
u:
	bn = m.G12
	an = base.B2i32(h == bn)
S:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
T:
	ar = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+16, int32(-2147483646), int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if i == 0 {
		goto t
	}
	bq = m.G12
	if i == bq {
		goto y
	}
	br = m.G11
	if i == br {
		goto y
	}
	bs = m.G5
	if i != bs {
		goto U
	}
y:
	bt = m.G12
	av = base.B2i32(i == bt)
V:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if av != 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		az = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	az = bu
W:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	W = az
	goto n
E:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	if l2 == E {
		goto X
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = bf
	c = D
	goto e
D:
	a9 = m.G5
	if l2 == a9 {
		goto Y
	}
	if l2 == 0 {
		goto a
	}
	ba = m.G1
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+29677)
	a = m.M
	goto a
Y:
	bd = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[40])))
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
Z:
	g = m.Env.PyDict_Keys(m, k)
	a = m.M
	if g == 0 {
		l = k
		j = 0
		goto c
	}
	be = m.Env.PyList_Sort(m, g)
	a = m.M
	if be < 0 {
		l = k
		j = g
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto A
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	w = 0
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		n = w
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		n = w
		c = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		n = w
		c = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = w
	c = g
	goto e
X:
	if D == 0 {
		goto a
	}
	l = D
	j = E
	goto c
t:
	l = c
	j = 0
	goto c
O:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto B
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		V = ak
		goto h
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	V = am
	goto h
R:
	ah = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ah {
		an = ah
		goto S
	}
	l = c
	j = h
	goto c
w:
	x = x + 1
	F = F + 4
	goto N
U:
	au = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= au {
		av = au
		goto V
	}
	l = c
	j = i
	goto c
G:
	bw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d = bw
	goto H
i:
	bK = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	U = bK
	goto p
o:
	if aI&67108864 == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= N {
		goto aa
	}
	T = 0
C:
	U = T
	goto p
d:
	aO = t
	goto L
J:
	L = d
ab:
	if L == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if aN != e {
		L = aN
		goto ab
	}
	t = aJ
	goto d
K:
	J = I + 16
	K = aK + -1
ad:
	aL = *(*int32)(unsafe.Add(a, uint32(J)))
	aM = base.B2i32(aL == e)
	if aL == e {
		t = aM
		goto d
	}
	if K != 0 {
		J = J + 4
		K = K + -1
		goto ad
	}
	t = aM
	goto d
ac:
	bD = m.G19
	t = base.B2i32(e == bD)
	goto d
aa:
	O = e + 16
	aP = N
ae:
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if d == bE {
		goto af
	}
	aQ = aP + -1
	if aQ != 0 {
		O = O + 4
		aP = aQ
		goto ae
	}
	P = 0
ag:
	q = *(*int32)(unsafe.Add(a, uint32(e+16+P<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+84))
	if -1 < bG {
		goto f
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if bH&64 == 0 {
		goto f
	}
	A = 1
	if d == q {
		u = A
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if Q == 0 {
		goto ah
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aR < 1 {
		goto f
	}
	R = Q + 16
	aS = aR
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(R)))
	if bI == q {
		u = A
		goto g
	}
	aT = aS + -1
	if aT == 0 {
		goto f
	}
	R = R + 4
	aS = aT
	goto ai
af:
	T = 1
	goto C
g:
	T = u
	goto C
aj:
	u = 0
	goto g
f:
	aV = P + 1
	if aV != N {
		P = aV
		goto ag
	}
	goto aj
ah:
	S = d
ak:
	if S == 0 {
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aU != q {
		S = aU
		goto ak
	}
	u = A
	goto g
al:
	bJ = m.G19
	if q == bJ {
		u = A
		goto g
	}
	goto f
q:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto b
M:
	m.Env.PyException_SetCause(m, r, v)
	a = m.M
	bN = m.G6
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	m.Env.PyErr_SetObject(m, bO, r)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto b
	}
	a5 = r
	goto q
}
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, V, aR, v, W, I, X, J, Y, aS, aT, K, Z, L, aa int32
	var w, aU, aV, aW, aX, aY, ab, N, O, ac, aZ, ad, ae, P, h, i int32
	var a0, a1, a2, a3, af, j, k, ag, ah, a4, a5, ai, aj, x, a6, ak int32
	var al, d, Q, e, f, c, a7, a8, am, a9, R, an, S, ao, T, ap int32
	var U, aq, ar, ba, bb, bc, as, at, au, g, y, av, aw, bd, be, bf int32
	var ax, bg, bh, l, ay, az, n, o, p, q, aA, aB, z, A, B, aC int32
	var r, s, C, aD, aE, aF, aG, D, aH, aI, E, aJ, aK, t, F, bi int32
	var bj, bk, G, aL, aM, H, aN, aO, aP, u int32
	var bl int64
	_, _ = aW, bk
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	bl = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bl
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto b
	}
	if v == 0 {
		goto m
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto n
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 47222
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21106
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, w+104387, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	aP = m.G1
	Fn886(m, aP+47215, 331, aP+2447)
	a = m.M
	u = 0
d:
	m.G0 = b + 80
	return u
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aM
	if aM != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 47222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21106
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, F+104387, b+32)
	a = m.M
	goto b
y:
	t = h + 2
	goto a
z:
	t = h + 3
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
A:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = m.G37
	if ah == a4 {
		goto B
	}
	a5 = m.G32
	if ah != a5 {
		goto C
	}
B:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		aj = 0
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ai + 1
	aj = 0
D:
	al = 0
	d = j
	Q = aj
E:
	e = 0
	f = al
	c = k
h:
	if Q != 0 {
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = m.G37
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a7 != a8 {
		goto G
	}
	if am <= f {
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(a9+f<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if an < 1073741824 {
		T = R
		ap = an
		goto o
	}
	U = R
p:
	g = U
	y = f + 1
H:
	if e == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+87)))
	if be&16 == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ax == 0 {
		goto q
	}
	bg = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	l = bg
I:
	if l != 0 {
		goto J
	}
	n = g
	o = 333
	p = d
	q = c
r:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		z = n
		A = o
		B = q
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		z = n
		A = o
		B = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = n
	A = o
	B = q
j:
	aC = m.G1
	Fn886(m, aC+47215, A, aC+2447)
	a = m.M
	r = 0
	s = z
	C = B
K:
	if s == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
s:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		u = r
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aJ {
		u = r
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aK
	if aK != 0 {
		u = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = r
	goto d
t:
	ab = (2 - l2) & 3
	if ab == 0 {
		P = l2
		goto L
	}
	N = l2
	O = b + 72 + l2<<2
	ac = ab
M:
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if aZ == 0 {
		t = N
		goto a
	}
	ad = N + 1
	ae = ac + -1
	if ae != 0 {
		N = ad
		O = O + 4
		ac = ae
		goto M
	}
	P = ad
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	h = P
	i = b + 72 + P<<2
N:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a0 == 0 {
		t = h
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a1 != 0 {
		goto O
	}
	t = h + 1
	goto a
v:
	aX = m.G1
	aY = Fn978(m, l3, W, b+56, b+72, l2, v, aX+47222)
	a = m.M
	if aY < 0 {
		goto b
	}
	goto t
m:
	if l2 != 2 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto e
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aS = m.G1
	aT = Fn978(m, l3, W, b+56, b+72, l2, v, aS+47222)
	a = m.M
	if aT < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
w:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto n
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a2 == 0 {
		goto y
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a3 == 0 {
		goto z
	}
	af = h + 4
	if af != 2 {
		h = af
		i = i + 16
		goto N
	}
	goto e
C:
	x = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if x == 0 {
		z = 0
		A = 332
		B = k
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	if ak != 0 {
		al = -1
		d = x
		Q = ak
		goto E
	}
	n = 0
	o = 332
	p = x
	q = k
	goto r
f:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
T:
	r = c
	s = e
	C = c
	goto K
F:
	aq = m.T0[Q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aq != 0 {
		g = aq
		y = f
		goto H
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto f
	}
	ba = m.G27
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = Fn924(m, ar, bb)
	a = m.M
	if bc != 0 {
		goto U
	}
	n = e
	o = 332
	p = d
	q = c
	goto r
o:
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
	U = T
	goto p
G:
	if am <= f {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		U = S
		goto p
	}
	T = S
	ap = ao
	goto o
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
q:
	bh = m.Env.PyObject_GetAttr(m, c, g)
	a = m.M
	l = bh
	goto I
J:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		e = g
		f = y
		c = l
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		e = g
		f = y
		c = l
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = g
	f = y
	c = l
	goto h
}
func Fn1899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aH, b, aI, A, B, L, aJ, aK, h, s, aL, aM, aN, t, N int32
	var e, O, aO, C, aP, p, P, u, aQ, aR, aS, Q, R, S, aT, aU int32
	var aV, T, U, f, aW, aX, D, E, V, W, X, Y, Z, q, n, aa int32
	var c, ab, ac, ad, ae, v, aY, aZ, a0, a1, af, ag, ah, ai, a2, aj int32
	var a3, ak, a4, a5, F, i, a6, G, j, a7, al, H, am, I, an, a8 int32
	var w, k, l, a9, ao, ba, ap, bb, bc, o, bd, be, bf, x, aq, ar int32
	var as, bg, J, at, bh, bi, au, av, y, aw, ax, ay, az, aA, aB, aC int32
	var aD, g, aE, d, z, aF, aG, r int32
	var bj int64
	_, _ = aN, aS
	K = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	aI = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	if l3 == K {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 18857
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104795
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, u+104387, b)
	a = m.M
c:
	U = m.G1
	Fn1782(m, U+18826, 291, U+798)
	a = m.M
	r = 0
d:
	m.G0 = b + 64
	return r
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		r = d
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		r = d
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		r = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = d
	goto d
a:
	aE = m.G1
	Fn1782(m, aE+18826, g, aE+798)
	a = m.M
	d = 0
	goto b
e:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aX = m.G22
	if aW == aX {
		goto t
	}
	Z = b + 60
	q = f
	n = 0
	aa = -2147483647
u:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	c = Fn1776(m, q, Z, aa)
	a = m.M
	if n == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	v = 300
	if c == 0 {
		g = v
		goto a
	}
	aY = m.G12
	if c == aY {
		goto n
	}
	aZ = m.G11
	if c == aZ {
		goto n
	}
	a0 = m.G5
	if c != a0 {
		goto v
	}
n:
	a1 = m.G12
	ag = base.B2i32(c == a1)
w:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if ag == 0 {
		goto x
	}
	a2 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[44])))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ak == 0 {
		goto y
	}
	a4 = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	F = a4
z:
	if F != 0 {
		d = F
		goto b
	}
	g = 301
	goto a
A:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto p
	}
	aT = m.G17
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, S, aU)
	a = m.M
	if aV != 0 {
		goto B
	}
	g = 300
	goto a
C:
	if h == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto c
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
g:
	O = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	C = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aO, C, aP)
	a = m.M
	if p == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = P + 1
	f = p
	goto e
k:
	if l2 != 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	e = t
	goto g
l:
	aJ = m.G1
	aK = Fn1884(m, l3, l1+l2<<2, b+56, b+52, l2, A, aJ+18857)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK < 0 {
		goto C
	}
	if l2 != 0 {
		e = h
		goto g
	}
	if h != 0 {
		e = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 18857
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 104795
	aL = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_Format(m, aM, s+104387, b+32)
	a = m.M
	goto c
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto l
p:
	T = Fn1785(m, C)
	a = m.M
	if T != 0 {
		f = T
		goto e
	}
	g = 300
	goto a
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
t:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
F:
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
G:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto q
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	Z = b + 56
	q = D
	n = E
	aa = 2
	goto u
H:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = v
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = v
	goto a
v:
	af = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if af < 0 {
		goto H
	}
	ag = af
	goto w
x:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	G = a6
I:
	j = *(*int32)(unsafe.Add(a, uint32(G)))
	if j == 0 {
		goto J
	}
	a7 = m.G5
	if j != a7 {
		goto K
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if al != 0 {
		G = al
		goto I
	}
	H = 0
	w = H
	k = H
	l = H
L:
	a9 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[47])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ap == 0 {
		goto M
	}
	bb = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	o = bb
N:
	if o != 0 {
		goto O
	}
	bd = m.G4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = Fn1893(m, i, be)
	a = m.M
	if bf == 0 {
		goto P
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aq
	if x == aq {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	bg = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[48])))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < at {
		au = J
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = at + 1
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[48])))
	au = bi
Q:
	Fn1894(m, i, k, w, l)
	a = m.M
	d = au
	goto b
y:
	a5 = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	F = a5
	goto z
K:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
R:
	I = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
S:
	a8 = m.Env.PyException_GetTraceback(m, j)
	a = m.M
	w = j
	k = I
	l = a8
	goto L
M:
	bc = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	o = bc
	goto N
P:
	Fn1894(m, i, k, w, l)
	a = m.M
	g = 303
	goto a
O:
	av = *(*int32)(unsafe.Add(a, uint32(i)+92))
	y = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = w
	if y == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	if k == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		d = o
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		d = o
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		d = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = o
	goto b
}
func Fn1939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, aJ, b, aK, D, E, K, aL, aM, i, u, aN, aO, aP, v, L int32
	var l, N, w, O, aQ, P, Q, n, aR, x, aS, aT, aU, R, S, aV int32
	var T, U, V, W, X, Y, c, aW, Z, aX, aa, aY, aZ, e, o, ab int32
	var ac, a0, a1, d, ad, F, ae, af, ag, a2, a3, a4, ah, ai, aj, G int32
	var H, y, ak, j, al, z, am, a5, an, ao, k, a6, a7, ap, aq, ar int32
	var as, at, h, au, av, a8, p, a9, ba, bb, bc, bd, q, aw, ax, be int32
	var bf, ay, az, aA, r, A, aB, aC, aD, f, g, aE, s, B, aF, aG int32
	var C, aH, aI, t int32
	var bg, I int64
	_, _, _, _ = aP, aR, aU, a6
	J = 0
	aJ = m.G0
	b = aJ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	aK = m.G1
	bg = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == J {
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
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 15146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 104795
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, x+104387, b)
	a = m.M
b:
	Y = m.G1
	Fn1782(m, Y+15115, 872, Y+798)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
j:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C == 0 {
		t = s
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aH {
		t = s
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aI
	if aI != 0 {
		t = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = s
	goto c
a:
	aE = m.G1
	Fn1782(m, aE+15115, g, aE+798)
	a = m.M
	s = 0
	B = f
	goto j
l:
	aW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[52])))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if aa == 0 {
		goto u
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	e = aY
v:
	o = 882
	if e == 0 {
		f = c
		g = o
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ab + 1
w:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, a1, b+56, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto d
	}
	F = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		af = F
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto d
	}
	af = ae
x:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	if d == 0 {
		f = c
		g = o
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G37
	if a2 != a3 {
		goto m
	}
	a4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if a4 == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah <= 1073741823 {
		goto y
	}
	j = d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	al = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[54])))
	am = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[55])))
	if am < 1 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if a5 != 28 {
		goto n
	}
	an = m.G1
	ao = am + -1
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[55]))) = ao
	k = *(*int32)(unsafe.Add(a, uint32(an+799444+ao<<2)+2000))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(k))) = I
	a6 = m.Env.PyObject_Init(m, k, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	h = k
z:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
A:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
B:
	a8 = m.G2
	p = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	q = Fn1904(m, a9, a8+863, ba, h, bb, bc, bd)
	a = m.M
	if q == 0 {
		r = h
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	ay = Fn1776(m, bf, b+60, -2147483647)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if ay != 0 {
		s = ay
		B = c
		goto j
	}
	f = c
	g = 883
	goto a
q:
	aV = *(*int32)(unsafe.Add(a, uint32(w)+152))
	T = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if T != 0 {
		c = T
		goto l
	}
	U = 872
	V = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		f = V
		g = U
		goto a
	}
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(X))) = W + 1
	f = X
	g = U
	goto a
C:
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
g:
	N = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[50])))
	O = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[51])))
	if O < 1 {
		goto q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if aQ != 12 {
		goto q
	}
	P = m.G1
	Q = O + -1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[51]))) = Q
	n = *(*int32)(unsafe.Add(a, uint32(P+799444+Q<<2)+1964))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	aR = m.Env.PyObject_Init(m, n, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
	goto l
h:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	l = v
	goto g
i:
	aL = m.G1
	aM = Fn1884(m, l3, l1+l2<<2, b+56, b+52, l2, D, aL+15146)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aM < 0 {
		goto C
	}
	if l2 != 0 {
		l = i
		goto g
	}
	if i != 0 {
		l = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 15146
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, u+104387, b+32)
	a = m.M
	goto b
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < K {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = K + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	goto i
u:
	aZ = m.Env.PyObject_GetAttr(m, l, Z)
	a = m.M
	e = aZ
	goto v
f:
	A = 884
	aB = m.G1
	Fn1782(m, aB+26368, A, aB+798)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		f = c
		g = A
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		f = c
		g = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = c
	g = A
	goto a
F:
	if 1073741823 < G {
		f = c
		g = o
		goto a
	}
	at = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		f = c
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = c
	g = o
	goto a
r:
	if 1073741823 < H {
		j = y
		goto e
	}
	ak = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		j = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = y
	goto e
m:
	aj = m.Env.PySequence_List(m, d)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj == 0 {
		goto F
	}
	H = G
	y = aj
	goto r
y:
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	H = ai
	y = d
	goto r
n:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+152))
	ap = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if ap != 0 {
		h = ap
		goto z
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		r = aq
		goto f
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	r = as
	goto f
}
func Fn1941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aE, b, aF, y, z, H, aG, aH, i, t, aI, aJ, aK, u, I int32
	var f, J, aL, A, aM, o, K, v, aN, aO, aP, L, N, O, aQ, aR int32
	var aS, P, Q, g, aT, aU, B, C, R, S, T, U, p, V, l, W int32
	var c, X, Y, Z, aa, j, aV, aW, aX, aY, ab, ac, ad, ae, af, aZ int32
	var D, a0, q, ag, ah, a1, a2, a3, ai, h, a4, a5, E, F, aj, ak int32
	var al, am, an, r, n, ao, d, ap, aq, ar, as, a6, a7, a8, a9, at int32
	var au, av, aw, ax, ba, bb, ay, w, az, aA, e, aB, k, x, aC, aD int32
	var s int32
	var bc int64
	_, _ = aK, aP
	G = 0
	aE = m.G0
	b = aE - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aF = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	if l3 == G {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 102
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104795
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, v+104387, b)
	a = m.M
b:
	Q = m.G1
	Fn1782(m, Q+71, 894, Q+798)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		s = k
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		s = k
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		s = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = k
	goto c
a:
	aB = m.G1
	Fn1782(m, aB+71, e, aB+798)
	a = m.M
	k = 0
	goto d
e:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = m.G22
	if aT == aU {
		goto x
	}
	p = g
	V = b + 60
	l = 0
	W = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	c = Fn1776(m, p, V, W)
	a = m.M
	if l == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	j = 903
	if c == 0 {
		e = j
		goto a
	}
	aV = m.G12
	if c == aV {
		goto l
	}
	aW = m.G11
	if c == aW {
		goto l
	}
	aX = m.G5
	if c != aX {
		goto z
	}
l:
	aY = m.G12
	ac = base.B2i32(c == aY)
A:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if ac != 0 {
		goto B
	}
	af = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[45])))
	D = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, aZ, D, a0)
	a = m.M
	if q == 0 {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		h = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
	h = q
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a5 = m.G22
	if a4 == a5 {
		goto D
	}
	an = b + 60
	r = h
	n = 0
	ao = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	d = Fn1776(m, r, an, ao)
	a = m.M
	if n == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if d == 0 {
		e = j
		goto a
	}
	a6 = m.G12
	if d == a6 {
		goto p
	}
	a7 = m.G11
	if d == a7 {
		goto p
	}
	a8 = m.G5
	if d != a8 {
		goto F
	}
p:
	a9 = m.G12
	au = base.B2i32(d == a9)
G:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if au == 0 {
		goto H
	}
B:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		k = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ax + 1
	k = f
	goto d
I:
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		goto r
	}
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, O, aR)
	a = m.M
	if aS != 0 {
		goto J
	}
	e = 903
	goto a
K:
	if i == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
h:
	J = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	A = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[63])))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, aL, A, aM)
	a = m.M
	if o == 0 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		g = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	g = o
	goto e
i:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	f = u
	goto h
j:
	aG = m.G1
	aH = Fn1884(m, l3, l1+l2<<2, b+56, b+52, l2, y, aG+102)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aH < 0 {
		goto K
	}
	if l2 != 0 {
		f = i
		goto h
	}
	if i != 0 {
		f = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 102
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104795
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+104387, b+32)
	a = m.M
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	goto j
r:
	P = Fn1785(m, A)
	a = m.M
	if P != 0 {
		g = P
		goto e
	}
	e = 903
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
x:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
N:
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
O:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto s
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	p = B
	V = b + 56
	l = C
	W = 2
	goto y
t:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		e = j
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = j
	goto a
z:
	ab = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ab < 0 {
		w = c
		goto t
	}
	ac = ab
	goto A
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[65])))
	ay = Fn1776(m, bb, b+60, -2147483647)
	a = m.M
	if ay != 0 {
		k = ay
		goto d
	}
	e = 906
	goto a
C:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto P
	}
	a1 = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, ah, a2)
	a = m.M
	if a3 == 0 {
		e = j
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ai = Fn1785(m, D)
	a = m.M
	if ai == 0 {
		e = j
		goto a
	}
	h = ai
	goto n
D:
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aj + 1
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ak + 1
R:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	an = b + 56
	r = E
	n = F
	ao = 2
	goto E
F:
	at = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if at < 0 {
		w = d
		goto t
	}
	au = at
	goto G
}
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, q, J, z, K, A, L, aI, aJ, B, N, C, O int32
	var r, aK, aL, aM, aN, aO, P, D, E, Q, aP, R, S, F, g, h int32
	var aQ, aR, aS, aT, T, c, U, aU, V, aV, G, aW, i, W, X, aX int32
	var aY, aZ, Y, d, a0, Z, a1, aa, a2, a3, e, ab, ac, ad, a4, a5 int32
	var ae, j, af, ag, a6, a7, ah, ai, aj, ak, al, am, an, ao, k, l int32
	var ap, aq, ar, as, s, at, au, n, av, H, aw, t, u, ax, ay, f int32
	var v, az, aA, o, w, a8, a9, ba, x, aB, aC, y, aD, aE, aF, p int32
	var bb int64
	_, _ = aM, ba
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 95769
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+104387, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aF = m.G1
	Fn2460(m, aF+95718, 509, aF+2690)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 95769
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+104387, b+32)
	a = m.M
	goto b
z:
	o = g + 2
	goto a
A:
	o = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[68])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[69])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto C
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
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[70])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto D
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	e = a2
E:
	if e == 0 {
		ao = d
		goto m
	}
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
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = 0
	j = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483646), ae)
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
	if j == 0 {
		k = ae
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ah != 0 {
		t = ah
		u = c
		goto G
	}
	n = 509
f:
	av = m.G1
	Fn2460(m, av+95718, n, av+2690)
	a = m.M
	H = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == H {
		f = H
		goto h
	}
	t = H
	u = aw
G:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		f = t
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		f = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = f
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		p = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
t:
	P = (2 - l2) & 3
	if P == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 56 + l2<<2
	Q = P
I:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP == 0 {
		o = D
		goto a
	}
	R = D + 1
	S = Q + -1
	if S != 0 {
		D = R
		E = E + 4
		Q = S
		goto I
	}
	F = R
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = F
	h = b + 56 + F<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		o = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aR != 0 {
		goto K
	}
	o = g + 1
	goto a
w:
	aN = m.G1
	aO = Fn2662(m, l3, J, b+64, b+56, l2, q, aN+95769)
	a = m.M
	if aO < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aI = m.G1
	aJ = Fn2662(m, l3, J, b+64, b+56, l2, q, aI+95769)
	a = m.M
	if aJ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aS == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT == 0 {
		goto A
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto J
	}
	goto e
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	s = 510
	if l == 0 {
		n = s
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		n = s
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		n = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = s
	goto f
m:
	k = ao
	l = 0
	goto p
v:
	ao = 0
	goto m
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn2463(m, G)
	a = m.M
	if Y == 0 {
		goto v
	}
	d = Y
	goto l
D:
	a3 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	e = a3
	goto E
}
func Fn2741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, I, aH, q, J, z, K, A, L, aI, aJ, B, N, C, O int32
	var r, aK, aL, aM, aN, aO, P, D, E, Q, aP, R, S, F, g, h int32
	var aQ, aR, aS, aT, T, c, U, aU, V, aV, G, aW, i, W, X, aX int32
	var aY, aZ, Y, d, a0, Z, a1, aa, a2, a3, e, ab, ac, ad, a4, a5 int32
	var ae, j, af, ag, a6, a7, ah, ai, aj, ak, al, am, an, ao, k, l int32
	var ap, aq, ar, as, s, at, au, n, av, H, aw, t, u, ax, ay, f int32
	var v, az, aA, o, w, a8, a9, ba, x, aB, aC, y, aD, aE, aF, p int32
	var bb int64
	_, _ = aM, ba
	aG = m.G0
	b = aG - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	I = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	bb = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto j
	}
	J = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto k
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 94881
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, r+104387, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto g
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aF = m.G1
	Fn2460(m, aF+94830, 512, aF+2690)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 94881
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+104387, b+32)
	a = m.M
	goto b
z:
	o = g + 2
	goto a
A:
	o = g + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	V = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[68])))
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[69])))
	aW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aV, G, aW)
	a = m.M
	if i == 0 {
		goto C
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
	Z = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[73])))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+72))
	if aa == 0 {
		goto D
	}
	a2 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	e = a2
E:
	if e == 0 {
		ao = d
		goto m
	}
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
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aU
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ae = 0
	j = m.Env.PyObject_VectorcallMethod(m, a5, b+64, int32(-2147483646), ae)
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
	if j == 0 {
		k = ae
		l = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ah != 0 {
		t = ah
		u = c
		goto G
	}
	n = 512
f:
	av = m.G1
	Fn2460(m, av+94830, n, av+2690)
	a = m.M
	H = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aw == H {
		f = H
		goto h
	}
	t = H
	u = aw
G:
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		f = t
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		f = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = f
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		p = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
t:
	P = (2 - l2) & 3
	if P == 0 {
		F = l2
		goto H
	}
	D = l2
	E = b + 56 + l2<<2
	Q = P
I:
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if aP == 0 {
		o = D
		goto a
	}
	R = D + 1
	S = Q + -1
	if S != 0 {
		D = R
		E = E + 4
		Q = S
		goto I
	}
	F = R
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	g = F
	h = b + 56 + F<<2
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aQ == 0 {
		o = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aR != 0 {
		goto K
	}
	o = g + 1
	goto a
w:
	aN = m.G1
	aO = Fn2662(m, l3, J, b+64, b+56, l2, q, aN+94881)
	a = m.M
	if aO < 0 {
		goto b
	}
	goto t
j:
	if l2 != 2 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto e
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aI = m.G1
	aJ = Fn2662(m, l3, J, b+64, b+56, l2, q, aI+94881)
	a = m.M
	if aJ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
K:
	aS = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aS == 0 {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aT == 0 {
		goto A
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto J
	}
	goto e
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if k == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	s = 513
	if l == 0 {
		n = s
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		n = s
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		n = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = s
	goto f
m:
	k = ao
	l = 0
	goto p
v:
	ao = 0
	goto m
C:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto P
	}
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, X, aY)
	a = m.M
	if aZ == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	Y = Fn2463(m, G)
	a = m.M
	if Y == 0 {
		goto v
	}
	d = Y
	goto l
D:
	a3 = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	e = a3
	goto E
}
func Fn2752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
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
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 60128
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104387, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aD = m.G1
	Fn2460(m, aD+60077, 548, aD+2690)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60128
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[68])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[76])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[77])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G22
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn2447(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn2662(m, l3, I, b+56, b+72, l2, p, aL+60128)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn2662(m, l3, I, b+56, b+72, l2, p, aG+60128)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn2460(m, au+60077, 549, au+2690)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn2463(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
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
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn2757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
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
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 60632
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104387, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aD = m.G1
	Fn2460(m, aD+60581, 563, aD+2690)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60632
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[68])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[76])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[79])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G22
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn2447(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn2662(m, l3, I, b+56, b+72, l2, p, aL+60632)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn2662(m, l3, I, b+56, b+72, l2, p, aG+60632)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn2460(m, au+60581, 564, au+2690)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn2463(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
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
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn2758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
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
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 60447
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104387, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aD = m.G1
	Fn2460(m, aD+60396, 566, aD+2690)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 60447
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[68])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[76])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[80])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G22
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn2447(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn2662(m, l3, I, b+56, b+72, l2, p, aL+60447)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn2662(m, l3, I, b+56, b+72, l2, p, aG+60447)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn2460(m, au+60396, 567, au+2690)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn2463(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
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
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, H, aF, p, I, x, J, y, K, aG, aH, z, L, A, N int32
	var q, aI, aJ, aK, aL, aM, O, B, C, P, aN, Q, R, D, e, f int32
	var aO, aP, aQ, aR, S, T, aS, g, aT, E, aU, i, U, V, aV, aW int32
	var aX, W, d, aY, X, aZ, Y, a0, a1, c, r, Z, aa, a2, a3, j int32
	var ab, ac, a4, a5, F, G, ad, ae, af, ag, ah, h, k, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, l, s, av, aw, t, ax int32
	var ay, n, u, a6, a7, a8, v, az, aA, w, aB, aC, aD, o int32
	var a9 int64
	_, _ = aK, a8
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	a9 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a9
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
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto k
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 67422
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, q+104387, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aD = m.G1
	Fn2460(m, aD+67371, 729, aD+2690)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 67422
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, u+104387, b+32)
	a = m.M
	goto c
w:
	n = e + 2
	goto b
x:
	n = e + 3
	goto b
f:
	T = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[68])))
	E = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[76])))
	aU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aT, E, aU)
	a = m.M
	if i == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	d = i
l:
	aY = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[81])))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Y == 0 {
		goto z
	}
	a0 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, d, X)
	a = m.M
	c = a0
A:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto B
	}
	if 1073741823 < r {
		goto m
	}
	Z = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	j = m.Env.PyObject_VectorcallMethod(m, a3, b+56, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto n
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if j == 0 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = m.G22
	if a4 == a5 {
		goto E
	}
	ah = b + 60
	h = 0
	k = c
	ai = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aj = Fn2447(m, k, ah, ai)
	a = m.M
	if h == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if aj == 0 {
		goto a
	}
	l = aj
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto i
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = l
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		o = l
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = l
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		D = l2
		goto H
	}
	B = l2
	C = b + 72 + l2<<2
	P = O
I:
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if aN == 0 {
		n = B
		goto b
	}
	Q = B + 1
	R = P + -1
	if R != 0 {
		B = Q
		C = C + 4
		P = R
		goto I
	}
	D = Q
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO == 0 {
		n = e
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aP != 0 {
		goto K
	}
	n = e + 1
	goto b
t:
	aL = m.G1
	aM = Fn2662(m, l3, I, b+56, b+72, l2, p, aL+67422)
	a = m.M
	if aM < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto v
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aG = m.G1
	aH = Fn2662(m, l3, I, b+56, b+72, l2, p, aG+67422)
	a = m.M
	if aH < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aQ == 0 {
		goto w
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aR == 0 {
		goto x
	}
	S = e + 4
	if S != 2 {
		e = S
		f = f + 16
		goto J
	}
	goto f
a:
	au = m.G1
	Fn2460(m, au+67371, 730, au+2690)
	a = m.M
	l = 0
	goto G
y:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto P
	}
	aV = m.G17
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, V, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	W = Fn2463(m, E)
	a = m.M
	if W == 0 {
		goto a
	}
	d = W
	goto l
z:
	a1 = m.Env.PyObject_GetAttr(m, d, X)
	a = m.M
	c = a1
	goto A
r:
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto a
D:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto a
	}
	at = c
	goto r
B:
	if 1073741823 < r {
		goto a
	}
	aq = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq == 0 {
		at = d
		goto r
	}
	goto a
E:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + 1
R:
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
	ah = b + 56
	h = G
	k = F
	ai = 2
	goto F
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, J, aN, p, K, x, L, y, N, aO, aP, z, O, A, P int32
	var q, aQ, aR, aS, aT, aU, Q, B, C, R, aV, S, T, D, f, g int32
	var aW, aX, aY, aZ, U, V, a0, a1, E, a2, j, W, X, a3, a4, a5 int32
	var Y, c, a6, F, r, a7, a8, a9, Z, e, aa, ba, bb, bc, ab, k int32
	var h, ac, ad, ae, af, ag, ah, ai, aj, bd, be, G, H, ak, al, am int32
	var an, l, i, ao, ap, n, aq, ar, as, at, au, av, aw, I, ax, ay int32
	var az, aA, aB, d, aC, s, aD, aE, t, aF, aG, o, u, bf, bg, bh int32
	var v, aH, aI, w, aJ, aK, aL int32
	var bi int64
	_, _ = aS, bh
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	J = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	bi = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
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
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 68169
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 21106
	aQ = m.G13
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, q+104387, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aL = m.G1
	Fn2460(m, aL+68118, 790, aL+2690)
	a = m.M
e:
	m.G0 = b + 96
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 68169
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, u+104387, b+32)
	a = m.M
	goto c
y:
	o = f + 2
	goto b
z:
	o = f + 3
	goto b
f:
	V = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[68])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[82])))
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a1, E, a2)
	a = m.M
	if j == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		c = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	c = j
l:
	a6 = m.G1
	F = 0
	r = m.Env.PyObject_Repr(m, a0)
	a = m.M
	if r == F {
		h = F
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[83])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a9 = m.G25
	if a8 == a9 {
		e = r
		goto B
	}
	Z = Fn2783(m, r, a7)
	a = m.M
	if Z == 0 {
		h = F
		goto m
	}
	e = Z
B:
	aa = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	k = Fn2671(m, b+80, 3, bc+468, ab<<25>>31+int32(uint32(ab)>>2)&7)
	a = m.M
	if k != 0 {
		goto C
	}
	h = e
m:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto n
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ae = 792
	if h == 0 {
		d = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		d = ae
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	ah = 792
	if ag == 0 {
		aA = ah
		aB = h
		goto o
	}
	d = ah
a:
	aC = m.G1
	Fn2460(m, aC+68118, d, aC+2690)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto h
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto e
p:
	Q = (2 - l2) & 3
	if Q == 0 {
		D = l2
		goto D
	}
	B = l2
	C = b + 64 + l2<<2
	R = Q
E:
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if aV == 0 {
		o = B
		goto b
	}
	S = B + 1
	T = R + -1
	if T != 0 {
		B = S
		C = C + 4
		R = T
		goto E
	}
	D = S
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = D
	g = b + 64 + D<<2
F:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if aW == 0 {
		o = f
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aX != 0 {
		goto G
	}
	o = f + 1
	goto b
v:
	aT = m.G1
	aU = Fn2662(m, l3, K, b+80, b+64, l2, p, aT+68169)
	a = m.M
	if aU < 0 {
		goto c
	}
	goto p
j:
	if l2 != 2 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	aO = m.G1
	aP = Fn2662(m, l3, K, b+80, b+64, l2, p, aO+68169)
	a = m.M
	if aP < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	goto k
G:
	aY = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aY == 0 {
		goto y
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aZ == 0 {
		goto z
	}
	U = f + 4
	if U != 2 {
		f = U
		g = g + 16
		goto F
	}
	goto f
A:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto q
	}
	a3 = m.G17
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_GivenExceptionMatches(m, X, a4)
	a = m.M
	if a5 != 0 {
		goto L
	}
	d = 791
	goto a
q:
	Y = Fn2463(m, E)
	a = m.M
	if Y != 0 {
		c = Y
		goto l
	}
	d = 791
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
o:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	d = aA
	goto a
C:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G22
	if bd == be {
		goto M
	}
	l = c
	i = 0
	ao = b + 76
	ap = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	n = Fn2447(m, l, ao, ap)
	a = m.M
	if i == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto t
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	aw = 791
	if n == 0 {
		d = aw
		goto a
	}
	I = 0
	Fn2495(m, n, I, I, I)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		d = aw
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	az = 791
	if ay != 0 {
		d = az
		goto a
	}
	aA = az
	aB = n
	goto o
M:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
O:
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
P:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	l = G
	i = H
	ao = b + 72
	ap = 2
	goto N
}
func Fn3275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, aL, b, aM, x, H, aN, aO, l, aP, y, I, aQ, z, J, r int32
	var aR, aS, aT, K, L, N, A, O, s, P, h, Q, t, R, aU, aV int32
	var aW, S, T, aX, e, U, aY, aZ, a0, B, C, V, W, X, Y, f int32
	var g, Z, aa, a1, a2, a3, a4, i, ab, o, ac, ad, ae, af, ag, ah int32
	var ai, aj, a5, u, ak, a6, a7, a8, al, a9, c, ba, bb, bc, bd, D int32
	var E, am, an, ao, ap, aq, ar, p, n, be, bf, as, at, au, av, aw int32
	var ax, ay, az, aA, aB, aC, bg, bh, bi, aD, bj, bk, bl, v, aE, aF int32
	var j, F, aG, aH, d, aI, k, w, aJ, aK, q int32
	var bm int64
	_, _, _, _, _ = aT, aW, a8, bi, bl
	G = 0
	aL = m.G0
	b = aL - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	aM = m.G1
	bm = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	if l3 == G {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x <= -1 {
		goto b
	}
	if x == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
	H = 0
	aN = m.G1
	aO = Fn3241(m, l3, l1+l2<<2, b+96, b+92, H, x, aN+34474)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aO < H {
		goto q
	}
	if l != 0 {
		P = l
		goto r
	}
	aP = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[87])))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741824 <= I {
		s = y
		goto j
	}
	A = y
	O = I
s:
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
	s = A
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	P = s
r:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if t != 0 {
		goto t
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 11654
	aU = m.G14
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, R+50000, b)
	a = m.M
	d = 219
a:
	aI = m.G1
	Fn3157(m, aI+34243, d, aI+1858)
	a = m.M
	k = 0
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		q = k
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aJ {
		q = k
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aK
	if aK != 0 {
		q = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = k
d:
	m.G0 = b + 112
	return q
b:
	N = m.G1
	Fn3157(m, N+34243, 218, N+1858)
	a = m.M
	q = 0
	goto d
q:
	if l == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r + 34474
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r + 21106
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, r+104387, b+64)
	a = m.M
	goto b
h:
	if l2 != 0 {
		goto i
	}
	aQ = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[87])))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if J < 1073741824 {
		A = z
		O = J
		goto s
	}
	s = z
	goto j
t:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		e = t
		U = Q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e = aX
	U = T
u:
	aY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aY == 0 {
		goto v
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = m.G22
	if aZ == a0 {
		goto w
	}
	f = 0
	g = e
	Z = b + 96 | 4
	aa = -2147483647
x:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	a3 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a2
	a4 = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[88])))
	if i == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
z:
	o = m.Env.PyObject_Vectorcall(m, g, Z, aa, i)
	a = m.M
	if f == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if o != 0 {
		goto A
	}
	d = 219
	goto a
c:
	F = 219
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		d = F
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		d = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = F
	goto a
B:
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 15851
	bj = m.G14
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, aD+50000, b+48)
	a = m.M
	v = 220
	if c == 0 {
		d = v
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		d = v
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		d = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = v
	goto a
v:
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC + 15851
	bg = m.G14
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, aC+50000, b+16)
	a = m.M
	if e != 0 {
		j = e
		goto c
	}
	d = 219
	goto a
w:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
C:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = W + 1
D:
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
	f = C
	g = B
	Z = b + 96
	aa = 2
	goto x
y:
	if f == 0 {
		j = g
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		j = g
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		j = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = g
	goto c
A:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	a5 = m.G11
	if o == a5 {
		goto E
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if u != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak + 38987
	a6 = m.G14
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, ak+50000, b+32)
	a = m.M
	d = 220
	goto a
E:
	ax = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ay {
		k = ax
		goto e
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = ay + 1
	k = az
	goto e
F:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		c = u
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = a9
G:
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if bb == 0 {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = m.G22
	if bc == bd {
		goto H
	}
	aq = -2147483647
	ar = b + 100
	p = c
	n = 0
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	be = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	as = Fn3150(m, p, ar, aq)
	a = m.M
	if n == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if as != 0 {
		k = as
		goto e
	}
	d = 220
	goto a
H:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = am + 1
J:
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = an + 1
K:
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
	aq = 2
	ar = b + 96
	p = D
	n = E
	goto I
}
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, aQ, A, B, O, C, aR, aS, j, u, aT, aU, aV, v int32
	var P, D, Q, aW, E, aX, p, R, w, aY, aZ, a0, S, T, U, a1 int32
	var a2, a3, V, W, g, a4, X, a5, Y, a6, a7, c, Z, aa, ab, a8 int32
	var F, a9, q, ac, ad, ba, bb, bc, ae, d, bd, be, G, H, af, ag int32
	var ah, ai, h, e, aj, ak, I, bf, bg, k, al, x, am, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, i, bh, bi, bj, J, ax, ay, K, az int32
	var y, L, aA, aB, aC, aD, aE, o, l, aF, aG, aH, r, s, aI, aJ int32
	var aK, aL, f, aM, n, z, aN, aO, t int32
	var bk int64
	_, _ = aV, a0
	N = 0
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aQ = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == N {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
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
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 80025
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104795
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, w+104387, b)
	a = m.M
b:
	W = m.G1
	Fn3304(m, W+79971, 323, W+2006)
	a = m.M
	t = 0
c:
	m.G0 = b + 80
	return t
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		t = n
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		t = n
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		t = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = n
	goto c
a:
	aM = m.G1
	Fn3304(m, aM+79971, f, aM+2006)
	a = m.M
	n = 0
	goto d
f:
	a4 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[92])))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if Y == 0 {
		goto x
	}
	a6 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, g, X)
	a = m.M
	c = a6
y:
	if c != 0 {
		goto z
	}
	o = 0
	l = g
e:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aH = 328
	if o == 0 {
		f = aH
		goto a
	}
	r = o
	s = aH
l:
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		f = s
		goto a
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		f = s
		goto a
	}
	aK = r
	aL = s
A:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	f = aL
	goto a
B:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto m
	}
	a1 = m.G17
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_GivenExceptionMatches(m, U, a2)
	a = m.M
	if a3 != 0 {
		goto C
	}
	f = 328
	goto a
D:
	if j == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	Q = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	aX = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aW, E, aX)
	a = m.M
	if p == 0 {
		goto B
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		g = p
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
	g = p
	goto f
i:
	if l2 != 1 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	D = v
	goto g
j:
	C = 0
	aR = m.G1
	aS = Fn3405(m, l3, l1+l2<<2, b+64, C, b+60, l2, A, aR+80025, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aS < C {
		goto D
	}
	if l2 != 0 {
		D = j
		goto g
	}
	if j != 0 {
		D = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 80025
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, u+104387, b+32)
	a = m.M
	goto b
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto j
m:
	V = Fn3307(m, E)
	a = m.M
	if V != 0 {
		g = V
		goto f
	}
	f = 328
	goto a
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
x:
	a7 = m.Env.PyObject_GetAttr(m, g, X)
	a = m.M
	c = a7
	goto y
z:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto n
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ab = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[90])))
	F = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[93])))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a8, F, a9)
	a = m.M
	if q == 0 {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		d = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
	d = q
o:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = m.G22
	if bd == be {
		goto H
	}
	h = c
	e = 0
	aj = b + 64 | 4
	ak = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	I = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	k = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	if k == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
K:
	x = m.Env.PyObject_Vectorcall(m, h, aj, ak, k)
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
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if x != 0 {
		goto L
	}
	f = 328
	goto a
G:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto s
	}
	ba = m.G17
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, ad, bb)
	a = m.M
	if bc != 0 {
		goto M
	}
	r = c
	s = 330
	goto l
s:
	ae = Fn3307(m, F)
	a = m.M
	if ae != 0 {
		d = ae
		goto o
	}
	r = c
	s = 330
	goto l
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
H:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
N:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
O:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	h = G
	e = H
	aj = b + 64
	ak = 3
	goto I
J:
	if e == 0 {
		o = h
		l = d
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		o = h
		l = d
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		o = h
		l = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = h
	l = d
	goto e
L:
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aw = 333
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		f = aw
		goto a
	}
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[97])))
	bj = m.Env.PyObject_GetOptionalAttr(m, D, bi, b+64)
	a = m.M
	if bj != 0 {
		goto P
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		ay = J
		goto Q
	}
	ax = J + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	ay = ax
Q:
	y = i
	L = ay
R:
	if 1073741823 < L {
		n = y
		goto d
	}
	aA = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		n = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = y
	goto d
S:
	if 1073741823 < K {
		f = aw
		goto a
	}
	aB = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aB
	aC = 333
	if aB == 0 {
		aK = i
		aL = aC
		goto A
	}
	f = aC
	goto a
P:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az == 0 {
		goto S
	}
	y = az
	L = K
	goto R
}
func Fn4182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, aE, b, aF, y, z, I, A, aG, aH, g, t, aI, aJ, aK, u int32
	var J, v, K, aL, B, aM, n, L, w, aN, aO, aP, N, O, P, aQ int32
	var aR, aS, Q, d, aT, aU, C, D, R, S, T, U, V, j, o, W int32
	var X, k, Y, Z, aa, ab, ac, aV, E, aW, p, ad, ae, aX, aY, aZ int32
	var af, e, a0, a1, F, G, ag, ah, ai, aj, q, ak, l, al, c, am int32
	var an, ao, ap, a2, a3, a4, a5, aq, ar, h, as, a6, a7, r, at, au int32
	var av, aw, ax, ay, f, az, aA, i, x, aB, aC, aD, s int32
	var a8 int64
	_, _ = aK, aP
	H = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	aF = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a8
	if l3 == H {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 11896
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104795
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, w+104387, b)
	a = m.M
b:
	aD = m.G1
	Fn4108(m, aD+11870, 111, aD+1242)
	a = m.M
	s = 0
c:
	m.G0 = b + 80
	return s
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = i
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		s = i
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		s = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = i
	goto c
a:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		i = f
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		i = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = f
	goto d
m:
	f = 0
	goto a
e:
	ay = m.G1
	Fn4108(m, ay+11870, 117, ay+1242)
	a = m.M
	goto m
f:
	ax = m.G1
	Fn4108(m, ax+11870, 115, ax+1242)
	a = m.M
	i = 0
	goto d
g:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G22
	if aT == aU {
		goto x
	}
	V = b + 68
	j = 0
	o = d
	W = -2147483648
y:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	k = Fn4101(m, o, V, W)
	a = m.M
	if j == X {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto h
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if k == 0 {
		goto f
	}
	ac = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[99])))
	E = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[101])))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, aV, E, aW)
	a = m.M
	if p == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ad {
		e = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ad + 1
	e = p
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = m.G22
	if a0 == a1 {
		goto A
	}
	q = e
	ak = b + 68
	l = 0
	al = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	c = Fn4101(m, q, ak, al)
	a = m.M
	if l == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if c == 0 {
		goto e
	}
	a2 = m.G12
	if c == a2 {
		goto q
	}
	a3 = m.G11
	if c == a3 {
		goto q
	}
	a4 = m.G5
	if c != a4 {
		goto C
	}
q:
	a5 = m.G12
	ar = base.B2i32(c == a5)
D:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar == 0 {
		goto E
	}
	if 1073741823 < h {
		goto r
	}
	as = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	a6 = m.G12
	a7 = m.G11
	if v == k {
		goto F
	}
	r = a6
G:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		f = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = at + 1
	f = r
	goto a
H:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto I
	}
	aQ = m.G17
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_GivenExceptionMatches(m, P, aR)
	a = m.M
	if aS == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	Q = Fn4110(m, B)
	a = m.M
	if Q == 0 {
		goto f
	}
	d = Q
	goto g
J:
	if g == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	K = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[99])))
	B = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[100])))
	aM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, aL, B, aM)
	a = m.M
	if n == 0 {
		goto H
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		d = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = L + 1
	d = n
	goto g
k:
	if l2 != 1 {
		goto w
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto j
l:
	A = 0
	aG = m.G1
	aH = Fn4159(m, l3, l1+l2<<2, b+64, A, b+60, l2, y, aG+11896, A)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH < A {
		goto J
	}
	if l2 != 0 {
		v = g
		goto j
	}
	if g != 0 {
		v = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11896
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104795
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, t+104387, b+32)
	a = m.M
	goto b
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
x:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
M:
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
N:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto s
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	V = b + 64
	j = D
	o = C
	W = 1
	goto y
z:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto O
	}
	aX = m.G17
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_GivenExceptionMatches(m, ae, aY)
	a = m.M
	if aZ == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	af = Fn4110(m, E)
	a = m.M
	if af == 0 {
		goto e
	}
	e = af
	goto o
A:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
P:
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto t
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	q = F
	ak = b + 64
	l = G
	al = 3
	goto B
R:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aw = m.G1
	Fn4108(m, aw+11870, 117, aw+1242)
	a = m.M
	goto m
C:
	aq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aq < 0 {
		goto R
	}
	ar = aq
	goto D
E:
	if 1073741823 < h {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
F:
	r = a7
	goto G
}
func Fn5278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, X, aU, t, Y, G, Z, H, aa, I, aV, aW, J, ab, K int32
	var ac, u, aX, aY, aZ, L, a0, a1, ad, N, O, ae, a2, af, ag, P int32
	var i, j, a3, a4, a5, a6, ah, a7, ai, f, c, a8, aj, a9, ba, g int32
	var v, Q, ak, al, am, an, ao, ap, bb, aq, bc, ar, bd, be, o, bf int32
	var as, bg, at, bh, bi, w, d, bj, au, bk, av, bl, bm, p, aw, bn int32
	var ax, bo, ay, bp, bq, x, e, az, aA, k, aB, aC, aD, aE, aF, q int32
	var aG, aH, R, y, z, A, B, S, T, U, V, W, aI, aJ, l, n int32
	var aK, aL, h, C, aM, aN, r, D, br, bs, bt, E, aO, aP, F, aQ int32
	var aR, aS, s int32
	var bu int64
	_, _ = aZ, bt
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto l
	}
	Y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+104387, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aS = m.G1
	Fn5078(m, aS+83120, 1655, aS+1639)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+104387, b+32)
	a = m.M
	goto b
w:
	r = i + 2
	goto a
x:
	r = i + 3
	goto a
e:
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[104])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto y
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	g = a9
z:
	v = 1656
	Q = 0
	if g == Q {
		goto n
	}
	ak = m.Env.PyObject_IsInstance(m, f, g)
	a = m.M
	if ak == -1 {
		aG = g
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ak != 0 {
		goto A
	}
	an = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		l = c
		n = an
		goto h
	}
	ap = m.G11
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	l = c
	n = ap
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		h = n
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		h = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = h
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		s = h
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = h
	goto d
q:
	ad = (2 - l2) & 3
	if ad == 0 {
		P = l2
		goto B
	}
	N = l2
	O = b + 72 + l2<<2
	ae = ad
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a2 == 0 {
		r = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		N = af
		O = O + 4
		ae = ag
		goto C
	}
	P = af
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = P
	j = b + 72 + P<<2
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		r = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto E
	}
	r = i + 1
	goto a
t:
	L = 0
	a0 = m.G1
	a1 = Fn5203(m, l3, Y, b+56, L, b+72, l2, t, a0+83556, L)
	a = m.M
	if a1 < L {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	aV = m.G1
	aW = Fn5203(m, l3, Y, b+56, I, b+72, l2, t, aV+83556, I)
	a = m.M
	if aW < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto x
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto D
	}
	goto e
y:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	g = ba
	goto z
j:
	Fn5034(m, T)
	a = m.M
	Fn5034(m, S)
	a = m.M
	Fn5034(m, V)
	a = m.M
	Fn5034(m, U)
	a = m.M
	aI = m.G1
	Fn5078(m, aI+83120, W, aI+1639)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		h = Q
		goto i
	}
	l = aJ
	n = Q
	goto h
f:
	S = y
	T = z
	U = 0
	V = A
	W = B
	goto j
n:
	R = 0
	y = R
	z = R
	A = R
	B = v
	goto f
o:
	aH = 0
	y = aH
	z = aG
	A = aH
	B = v
	goto f
A:
	bb = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[105])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ar == 0 {
		goto J
	}
	bd = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bd
K:
	if o == 0 {
		goto n
	}
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[106])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto L
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	w = bh
M:
	if w == 0 {
		aG = o
		goto o
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto N
	}
	y = w
	z = o
	A = 0
	B = v
	goto f
J:
	be = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = be
	goto K
L:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	w = bi
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	bj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[105])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if av == 0 {
		goto O
	}
	bl = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	p = bl
P:
	if p != 0 {
		goto Q
	}
	aw = 0
	az = aw
	aA = aw
R:
	S = az
	T = aA
	U = 0
	V = d
	W = 1657
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	p = bm
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	k = m.Env.PyObject_RichCompare(m, d, e, int32(2))
	a = m.M
	if k != 0 {
		goto T
	}
	aB = 0
	S = aB
	T = aB
	U = e
	V = d
	W = v
	goto j
Q:
	bn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[106])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ay == 0 {
		goto U
	}
	bp = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	x = bp
V:
	if x != 0 {
		goto W
	}
	y = p
	z = 0
	A = d
	B = 1658
	goto f
U:
	bq = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	x = bq
	goto V
W:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto S
	}
	az = p
	aA = x
	goto R
T:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	if q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	if q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = c
	n = k
	goto h
}
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, F, aB, G, w, x, H, y, I, aC, aD, J, l, K, z int32
	var aE, n, aF, aG, aH, o, L, N, p, O, A, B, P, q, Q, e int32
	var aI, R, S, aJ, aK, g, aL, T, U, V, aM, aN, aO, r, W, X int32
	var Y, C, D, Z, aa, ab, ac, h, ad, i, ae, d, af, ag, ah, ai int32
	var aP, aQ, aR, aS, aT, aU, aV, s, aj, ak, al, aW, t, am, an, ao int32
	var c, E, ap, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, aq, ar, j, as, at, au, av, f, u, aw, ax int32
	var v, ay, az, k int32
	var bf int64
	_, _, _, _, _ = aH, aL, aO, aZ, be
	aA = m.G0
	b = aA - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	F = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	bf = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bf
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 57683
	aL = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto w
	}
	T = g + 4536
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 1 {
		goto y
	}
	U = 2
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	if l2 < 1 {
		goto A
	}
	V = g + 21106
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, g+104387, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if r == 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	Y = m.G1
	Fn5516(m, Y+57628, 534, Y+2659)
	a = m.M
	k = 0
d:
	m.G0 = b + 112
	return k
o:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	d = Fn5509(m, i, ad, ae)
	a = m.M
	if h == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	if ag != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	aP = m.G5
	if d != aP {
		goto C
	}
	aQ = m.G1
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.Env.PyErr_SetString(m, aS, aQ+49899)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto a
	}
	au = d
D:
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a:
	av = m.G1
	Fn5516(m, av+57628, 538, av+2659)
	a = m.M
	f = 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		k = f
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		k = f
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = f
	goto d
E:
	C = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
F:
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
G:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		goto r
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	h = D
	ad = b + 88
	i = C
	ae = 2
	goto o
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S + 1
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aK = m.G22
	if aJ == aK {
		goto E
	}
	h = 0
	ad = b + 92
	i = e
	ae = -2147483647
	goto o
l:
	switch l2 + -1 {
	case 0:
		A = 0
		goto s
	case 1:
		goto I
	default:
		goto v
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
m:
	aC = m.G1
	aD = Fn5653(m, l3, l1+l2<<2, b+88, b+104, l2, w, aC+57683)
	a = m.M
	if aD < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		z = J
		goto J
	}
	l = *(*int32)(unsafe.Add(a, uint32(G)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	z = l
J:
	if l2 != 0 {
		e = z
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		e = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n + 57683
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n + 104795
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, n+104387, b+64)
	a = m.M
	goto g
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	goto m
u:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	goto n
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	if A != 0 {
		e = A
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	e = q
	goto f
I:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < O {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = O + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	A = p
	goto s
w:
	T = g + 5039
	goto x
y:
	U = 1
	goto z
A:
	V = g + 104795
	goto B
C:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = m.G10
	if aT != aU {
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV != 1 {
		goto R
	}
	c = d
b:
	E = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if E != 0 {
		goto S
	}
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 18425
	aX = m.G14
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, ap+50000, b+32)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto a
	}
	au = c
	goto D
t:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = ao
	goto b
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	aW = m.G10
	t = Fn5509(m, aW, b+92, -2147483647)
	a = m.M
	if t == al {
		goto q
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		c = t
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		c = t
		goto b
	}
	ao = t
	goto t
R:
	s = m.Env.PyDict_Copy(m, d)
	a = m.M
	if s == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		c = s
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak == 0 {
		ao = s
		goto t
	}
	c = s
	goto b
T:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= j {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		f = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		f = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto e
S:
	a0 = m.G5
	if E == a0 {
		a1 = m.G1
		a2 = m.G13
		a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
		m.Env.PyErr_SetString(m, a3, a1+49899)
		a = m.M
		goto k
	}
	a4 = m.Env.PyDict_Update(m, c, E)
	a = m.M
	if -1 < a4 {
		goto T
	}
	a5 = m.G4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_ExceptionMatches(m, a6)
	a = m.M
	if a7 == 0 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = m.G1
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, bb+43708, b+48)
	a = m.M
	goto k
}
func Fn5743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, H, aB, o, I, y, J, z, K, aC, aD, A, L, B, N int32
	var p, aE, aF, aG, aH, aI, O, C, D, P, aJ, Q, R, E, f, g int32
	var aK, aL, aM, aN, S, q, e, T, U, aO, aP, V, aQ, aR, aS, c int32
	var W, F, aT, X, Y, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var r, a5, s, G, Z, d, aa, a6, a7, a8, ab, ac, j, ad, ae, a9 int32
	var ba, af, ag, ah, ai, aj, h, i, ak, al, am, an, ao, ap, aq, k int32
	var t, ar, as, u, at, au, l, v, bb, bc, bd, w, av, aw, x, ax int32
	var ay, az, n int32
	var be int64
	_, _ = aG, bd
	aA = m.G0
	b = aA - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	H = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	be = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = be
	if l3 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto b
	}
	if o == 0 {
		goto k
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 69350
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+104387, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto g
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	az = m.G1
	Fn5516(m, az+69310, 1002, az+2659)
	a = m.M
	n = 0
d:
	m.G0 = b + 96
	return n
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 69350
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21106
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+104387, b+32)
	a = m.M
	goto b
x:
	l = f + 2
	goto a
y:
	l = f + 3
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
z:
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = m.G10
	aP = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111])))
	if U == aO {
		goto A
	}
	aQ = m.G38
	if U != aQ {
		goto B
	}
A:
	aR = Fn5674(m, q, V)
	a = m.M
	c = aR
C:
	W = 0
	if c != 0 {
		goto D
	}
	h = 0
	i = W
m:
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
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if h == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	aq = m.G1
	Fn5516(m, aq+69310, 1013, aq+2659)
	a = m.M
	k = 0
E:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto i
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		n = k
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		n = k
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = au
	if au != 0 {
		n = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	n = k
	goto d
o:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto F
	}
	C = l2
	D = b + 56 + l2<<2
	P = O
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ == 0 {
		l = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto G
	}
	E = Q
F:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 56 + E<<2
H:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if aK == 0 {
		l = f
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aL != 0 {
		goto I
	}
	l = f + 1
	goto a
u:
	aH = m.G1
	aI = Fn5653(m, l3, I, b+80, b+56, l2, o, aH+69350)
	a = m.M
	if aI < 0 {
		goto b
	}
	goto o
k:
	if l2 != 2 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aC = m.G1
	aD = Fn5653(m, l3, I, b+80, b+56, l2, o, aC+69350)
	a = m.M
	if aD < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto o
v:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto l
I:
	aM = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aM == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aN == 0 {
		goto y
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto H
	}
	goto e
B:
	aS = m.Env.PyObject_GetItem(m, q, V)
	a = m.M
	c = aS
	goto C
D:
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = m.G25
	if F != aT {
		goto N
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X <= 1073741823 {
		goto O
	}
	d = c
j:
	aa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = 31
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = Fn5688(m, b+80, 3, a8+ab, ac<<25>>(uint(ab)%32)+int32(uint32(ac)>>2)&7)
	a = m.M
	if j == 0 {
		h = d
		i = W
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	af = m.Env.PyObject_VectorcallMethod(m, ba, b+68, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto r
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if af != 0 {
		k = af
		goto E
	}
	goto f
s:
	if 1073741823 < G {
		d = s
		goto j
	}
	Z = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		d = s
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = s
	goto j
N:
	aU = m.G24
	if F != aU {
		goto P
	}
	aV = m.G24
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	aX = m.T0[aW].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = aX
t:
	if r != 0 {
		goto Q
	}
	h = 0
	i = c
	goto m
O:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	s = c
	G = Y
	goto s
P:
	aY = m.G23
	if F == aY {
		aZ = m.G23
		a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
		a1 = m.T0[a0].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		r = a1
		goto t
	}
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[115])))
	a4 = m.Env.PyObject_Format(m, c, a3)
	a = m.M
	r = a4
	goto t
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	s = r
	G = a5
	goto s
}
func Fn5810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, D, aB, o, E, v, F, w, G, aC, aD, x, H, y, I int32
	var p, aE, aF, aG, aH, aI, J, z, A, K, aJ, L, N, B, h, i int32
	var aK, aL, aM, aN, O, k, c, d, P, aO, aP, aQ, Q, aR, aS, aT int32
	var R, aU, aV, aW, S, aX, T, aY, U, aZ, a0, e, a1, V, a2, W int32
	var a3, a4, j, X, Y, a5, a6, q, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, a7, r, C, aq, f, ar, as int32
	var g, at, au, l, s, a8, a9, ba, t, av, aw, u, ax, ay, az, n int32
	var bb int64
	_, _ = aG, ba
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bb = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 65682
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+104387, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	az = m.G1
	Fn5516(m, az+65642, 2255, az+2659)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 65682
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+104387, b+32)
	a = m.M
	goto c
y:
	l = h + 2
	goto a
z:
	l = h + 3
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto g
	}
	P = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116])))
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	aQ = m.Env.PyDict_SetItem(m, d, aO, aP)
	a = m.M
	if aQ < 0 {
		goto j
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118])))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[119])))
	aT = m.Env.PyDict_SetItem(m, d, aR, aS)
	a = m.M
	if aT < 0 {
		goto j
	}
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[120])))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
	aW = m.Env.PyDict_SetItem(m, d, aU, aV)
	a = m.M
	if aW < 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
A:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[122])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if U == 0 {
		goto B
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aZ
C:
	if e == 0 {
		goto n
	}
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[117])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto D
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	j = a3
E:
	if j == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483644), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if q == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto F
	}
	f = d
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		g = f
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		g = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
k:
	if k == 0 {
		n = g
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		n = g
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto e
s:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto G
	}
	z = l2
	A = b + 56 + l2<<2
	K = J
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ == 0 {
		l = z
		goto a
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto H
	}
	B = L
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 56 + B<<2
I:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		l = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto J
	}
	l = h + 1
	goto a
v:
	aH = m.G1
	aI = Fn5653(m, l3, E, b+64, b+56, l2, o, aH+65682)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aC = m.G1
	aD = Fn5653(m, l3, E, b+64, b+56, l2, o, aC+65682)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto m
J:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto z
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto I
	}
	goto f
t:
	if 1073741823 < C {
		f = r
		goto h
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
	goto h
b:
	ap = m.G1
	Fn5516(m, ap+65642, 2265, ap+2659)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 0
	C = a7
	goto t
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if e == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	aj = m.G1
	Fn5516(m, aj+65642, 2264, aj+2659)
	a = m.M
	ak = 0
	if c != 0 {
		f = ak
		goto h
	}
	g = ak
	goto k
j:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
B:
	a0 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = a0
	goto C
D:
	a4 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	j = a4
	goto E
F:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	r = d
	C = ag
	goto t
}
func Fn5811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, b, D, aB, o, E, v, F, w, G, aC, aD, x, H, y, I int32
	var p, aE, aF, aG, aH, aI, J, z, A, K, aJ, L, N, B, h, i int32
	var aK, aL, aM, aN, O, k, c, d, P, aO, aP, aQ, Q, aR, aS, aT int32
	var R, aU, aV, aW, S, aX, T, aY, U, aZ, a0, e, a1, V, a2, W int32
	var a3, a4, j, X, Y, a5, a6, q, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, a7, r, C, aq, f, ar, as int32
	var g, at, au, l, s, a8, a9, ba, t, av, aw, u, ax, ay, az, n int32
	var bb int64
	_, _ = aG, ba
	aA = m.G0
	b = aA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	bb = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto l
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 65620
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	aE = m.G13
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = m.Env.PyErr_Format(m, aF, p+104387, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	az = m.G1
	Fn5516(m, az+65580, 2268, az+2659)
	a = m.M
	n = 0
e:
	m.G0 = b + 80
	return n
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 65620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, s+104387, b+32)
	a = m.M
	goto c
y:
	l = h + 2
	goto a
z:
	l = h + 3
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto g
	}
	P = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[116])))
	aP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	aQ = m.Env.PyDict_SetItem(m, d, aO, aP)
	a = m.M
	if aQ < 0 {
		goto j
	}
	Q = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[118])))
	aS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[124])))
	aT = m.Env.PyDict_SetItem(m, d, aR, aS)
	a = m.M
	if aT < 0 {
		goto j
	}
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[120])))
	aV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[121])))
	aW = m.Env.PyDict_SetItem(m, d, aU, aV)
	a = m.M
	if aW < 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
A:
	aX = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[122])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if U == 0 {
		goto B
	}
	aZ = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	e = aZ
C:
	if e == 0 {
		goto n
	}
	a1 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[117])))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if W == 0 {
		goto D
	}
	a3 = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	j = a3
E:
	if j == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto o
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a6, b+64, int32(-2147483644), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if q == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto r
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af <= 1073741823 {
		goto F
	}
	f = d
h:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		g = f
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		g = f
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
k:
	if k == 0 {
		n = g
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		n = g
		goto e
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		n = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = g
	goto e
s:
	J = (2 - l2) & 3
	if J == 0 {
		B = l2
		goto G
	}
	z = l2
	A = b + 56 + l2<<2
	K = J
H:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if aJ == 0 {
		l = z
		goto a
	}
	L = z + 1
	N = K + -1
	if N != 0 {
		z = L
		A = A + 4
		K = N
		goto H
	}
	B = L
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = B
	i = b + 56 + B<<2
I:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if aK == 0 {
		l = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aL != 0 {
		goto J
	}
	l = h + 1
	goto a
v:
	aH = m.G1
	aI = Fn5653(m, l3, E, b+64, b+56, l2, o, aH+65620)
	a = m.M
	if aI < 0 {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < H {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = H + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aC = m.G1
	aD = Fn5653(m, l3, E, b+64, b+56, l2, o, aC+65620)
	a = m.M
	if aD < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
w:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto m
J:
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aN == 0 {
		goto z
	}
	O = h + 4
	if O != 2 {
		h = O
		i = i + 16
		goto I
	}
	goto f
t:
	if 1073741823 < C {
		f = r
		goto h
	}
	aq = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		f = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = r
	goto h
b:
	ap = m.G1
	Fn5516(m, ap+65580, 2279, ap+2659)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = 0
	C = a7
	goto t
n:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if e == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	aj = m.G1
	Fn5516(m, aj+65580, 2278, aj+2659)
	a = m.M
	ak = 0
	if c != 0 {
		f = ak
		goto h
	}
	g = ak
	goto k
j:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
B:
	a0 = m.Env.PyObject_GetAttr(m, c, T)
	a = m.M
	e = a0
	goto C
D:
	a4 = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	j = a4
	goto E
F:
	ag = af + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	r = d
	C = ag
	goto t
}
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aZ, c, a0, H, I, Q, a1, a2, i, B, a3, a4, a5, C, R int32
	var b, a6, S, a7, T, a8, D, a9, ba, bb, U, V, bc, k, l, bd int32
	var W, be, X, bf, bg, n, Y, Z, bh, bi, aa, bj, ab, bk, bl, e int32
	var bm, bn, ac, ad, ae, bo, J, E, af, ag, ah, ai, f, bp, aj, bq int32
	var ak, br, bs, g, al, bt, am, bu, an, bv, bw, j, bx, ao, by, ap int32
	var bz, bA, o, K, L, N, bB, aq, bC, ar, bD, bE, q, bF, as, bG int32
	var at, bH, bI, F, d, au, av, r, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, p int32
	var s, t, u, v, w, x, y, z, A, aS, aT, aU, G, aV, aW, aX int32
	var aY, O int32
	var bJ int64
	_, _ = a5, bb
	P = 0
	aZ = m.G0
	c = aZ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = P
	a0 = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bJ
	if l3 == P {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 86934
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D + 104795
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, D+104387, c)
	a = m.M
a:
	aY = m.G1
	Fn5905(m, aY+86290, 124, aY+1278)
	a = m.M
	O = 0
g:
	m.G0 = c + 80
	return O
h:
	if k != 0 {
		goto t
	}
	l = 0
	aw = l
	ax = l
	ay = l
	az = l
	aA = 127
	aB = l
	aC = l
u:
	aD = 0
	s = aw
	t = ax
	u = aD
	v = ay
	w = az
	x = aA
	y = aB
	z = aC
	A = aD
c:
	Fn5883(m, u)
	a = m.M
	Fn5883(m, A)
	a = m.M
	Fn5883(m, s)
	a = m.M
	Fn5883(m, v)
	a = m.M
	Fn5883(m, w)
	a = m.M
	Fn5883(m, y)
	a = m.M
	Fn5883(m, z)
	a = m.M
	Fn5883(m, t)
	a = m.M
	aS = m.G1
	Fn5905(m, aS+86290, x, aS+1278)
	a = m.M
	aT = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aU == aT {
		O = 0
		goto g
	}
	G = aU
	aV = aT
v:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	O = aV
	goto g
w:
	bc = m.Env.PyObject_GetAttr(m, b, S)
	a = m.M
	k = bc
	goto h
x:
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
	goto a
d:
	a6 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[126])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = *(*int32)(unsafe.Add(a, uint32(a7)+72))
	if T == 0 {
		goto w
	}
	a8 = m.T0[T].(func(*base.Module, int32, int32) int32)(m, b, S)
	a = m.M
	k = a8
	goto h
e:
	if l2 != 1 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = C
	b = C
	goto d
f:
	a1 = m.G1
	a2 = Fn5962(m, l3, l1+l2<<2, c+64, c+76, l2, H, a1+86934)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if a2 < 0 {
		goto x
	}
	if l2 != 0 {
		b = i
		goto d
	}
	if i != 0 {
		b = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = B + 86934
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B + 104795
	a3 = m.G13
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, B+104387, c+32)
	a = m.M
	goto a
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Q {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Q + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = I
	goto f
j:
	p = 0
	s = aR
	t = p
	u = k
	v = p
	w = p
	x = 128
	y = p
	z = p
	A = p
	goto c
k:
	aR = 0
	goto j
l:
	aQ = 0
	s = aL
	t = aQ
	u = k
	v = aM
	w = aN
	x = aO
	y = aP
	z = aQ
	A = f
	goto c
m:
	aL = aH
	aM = aI
	aN = aJ
	aO = aK
	aP = 0
	goto l
A:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	h = 0
	aG = m.Env.PyLong_FromSsize_t(m, av)
	a = m.M
	if aG != 0 {
		G = b
		aV = aG
		goto v
	}
	s = h
	t = h
	u = h
	v = h
	w = h
	x = au
	y = h
	z = h
	A = h
	goto c
t:
	bd = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[127])))
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if X == 0 {
		goto B
	}
	bf = m.T0[X].(func(*base.Module, int32, int32) int32)(m, b, W)
	a = m.M
	n = bf
C:
	if n == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	bh = m.G5
	if n == bh {
		goto D
	}
	bi = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[127])))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ab == 0 {
		goto E
	}
	bk = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, b, aa)
	a = m.M
	e = bk
F:
	if e == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bn = m.G32
	if bm != bn {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if ac <= 1073741823 {
		goto H
	}
	f = e
b:
	bp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[128])))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ak == 0 {
		goto I
	}
	br = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, b, aj)
	a = m.M
	g = br
J:
	if g != 0 {
		goto K
	}
	al = 0
	K = al
	L = al
	N = 129
p:
	aH = K
	aI = L
	aJ = 0
	aK = N
	goto m
B:
	bg = m.Env.PyObject_GetAttr(m, b, W)
	a = m.M
	n = bg
	goto C
D:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		f = ag
		goto b
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	f = ai
	goto b
E:
	bl = m.Env.PyObject_GetAttr(m, b, aa)
	a = m.M
	e = bl
	goto F
q:
	if 1073741823 < J {
		f = E
		goto b
	}
	af = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		f = E
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = E
	goto b
G:
	ae = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if ae == 0 {
		aR = e
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	J = bo
	E = ae
	goto q
H:
	ad = ac + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	J = ad
	E = e
	goto q
I:
	bs = m.Env.PyObject_GetAttr(m, b, aj)
	a = m.M
	g = bs
	goto J
L:
	bB = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[131])))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ar == 0 {
		goto M
	}
	bD = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, aq)
	a = m.M
	q = bD
N:
	if q != 0 {
		goto O
	}
	aH = j
	aI = g
	aJ = o
	aK = 132
	goto m
K:
	bt = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[129])))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if an == 0 {
		goto P
	}
	bv = m.T0[an].(func(*base.Module, int32, int32) int32)(m, b, am)
	a = m.M
	j = bv
Q:
	if j != 0 {
		goto R
	}
	K = 0
	L = g
	N = 130
	goto p
P:
	bw = m.Env.PyObject_GetAttr(m, b, am)
	a = m.M
	j = bw
	goto Q
R:
	bx = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[130])))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ap == 0 {
		goto S
	}
	bz = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, b, ao)
	a = m.M
	o = bz
T:
	if o != 0 {
		goto L
	}
	K = j
	L = g
	N = 131
	goto p
S:
	bA = m.Env.PyObject_GetAttr(m, b, ao)
	a = m.M
	o = bA
	goto T
M:
	bE = m.Env.PyObject_GetAttr(m, b, aq)
	a = m.M
	q = bE
	goto N
O:
	bF = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[132])))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if at == 0 {
		goto U
	}
	bH = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	F = bH
V:
	if F != 0 {
		goto W
	}
	aL = j
	aM = g
	aN = o
	aO = 133
	aP = q
	goto l
U:
	bI = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	F = bI
	goto V
W:
	d = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if d == 0 {
		s = j
		t = 0
		u = k
		v = g
		w = o
		x = 127
		y = q
		z = F
		A = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	au = 125
	av = m.Env.PyObject_Hash(m, d)
	a = m.M
	if av != -1 {
		goto A
	}
	r = 0
	aw = r
	ax = d
	ay = r
	az = r
	aA = au
	aB = r
	aC = r
	goto u
}
func Fn7471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, W, b, c, l, n, t, o, X, Y, Z, aa, u, ab, ac, ad int32
	var ae, v, af, ag, ah, ai, w, aj, ak, al, am, x, an, ao, ap, aq int32
	var y, ar, as, at, au, z, av, aw, ax, ay, A, az, aA, aB, aC, B int32
	var aD, aE, aF, aG, C, aH, aI, aJ, aK, D, aL, aM, aN, h, aO, aP int32
	var aQ, p, E, aR, d, aS, F, aT, G, aU, aV, aW, e, aX, H, aY int32
	var I, aZ, a0, a1, f, a2, J, a3, K, a4, a5, a6, L, a7, a8, a9 int32
	var N, ba, q, i, O, P, bb, Q, j, bc, bd, be, r, k, R, S int32
	var T, U, V int32
	var g, bf, bg, bh, bi, bj, bk int64
	_, _ = aQ, be
	s = 0
	W = m.G0
	b = W - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	c = m.G1
	bf = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == s {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 11802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104795
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, j+104387, b)
	a = m.M
a:
	r = 0
m:
	k = *(*int32)(unsafe.Add(a, uint32(b+112+r)))
	if k == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b:
	T = r + 4
	if T != 44 {
		r = T
		goto m
	}
	U = m.G1
	Fn7346(m, U+11778, 121, U+1454)
	a = m.M
	V = 0
n:
	m.G0 = b + 160
	return V
c:
	a9 = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < N {
		goto o
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = N + 1
o:
	q = 0
p:
	i = *(*int32)(unsafe.Add(a, uint32(b+112+q)))
	if i == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
d:
	bb = m.G5
	Q = q + 4
	if Q != 44 {
		q = Q
		goto p
	}
	V = bb
	goto n
e:
	if l2 != 1 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	aR = m.G12
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	if d < 1073741824 {
		goto r
	}
	aS = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
s:
	aT = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aT
g:
	aV = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	aW = m.G11
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	if e < 1073741824 {
		goto t
	}
	aX = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
u:
	aY = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
h:
	a0 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a0
	a1 = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	if f < 1073741824 {
		goto v
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a2
i:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
j:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	a6 = m.G49
	L = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < L {
		goto w
	}
	a7 = m.G49
	*(*int32)(unsafe.Add(a, uint32(a7))) = L + 1
w:
	a8 = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	goto c
f:
	o = 0
	X = m.G1
	Y = Fn7464(m, l3, l1+l2<<2, b+64, o, b+112, l2, l, X+11802, o)
	a = m.M
	if Y < o {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Z != 0 {
		goto x
	}
	aa = m.G12
	u = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < u {
		goto y
	}
	ab = m.G12
	*(*int32)(unsafe.Add(a, uint32(ab))) = u + 1
y:
	ac = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad != 0 {
		goto z
	}
	ae = m.G12
	v = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < v {
		goto A
	}
	af = m.G12
	*(*int32)(unsafe.Add(a, uint32(af))) = v + 1
A:
	ag = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		goto B
	}
	ai = m.G12
	w = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < w {
		goto C
	}
	aj = m.G12
	*(*int32)(unsafe.Add(a, uint32(aj))) = w + 1
C:
	ak = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
B:
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if al != 0 {
		goto D
	}
	am = m.G11
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < x {
		goto E
	}
	an = m.G11
	*(*int32)(unsafe.Add(a, uint32(an))) = x + 1
E:
	ao = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ao
D:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ap != 0 {
		goto F
	}
	aq = m.G11
	y = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < y {
		goto G
	}
	ar = m.G11
	*(*int32)(unsafe.Add(a, uint32(ar))) = y + 1
G:
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
F:
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if at != 0 {
		goto H
	}
	au = m.G11
	z = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < z {
		goto I
	}
	av = m.G11
	*(*int32)(unsafe.Add(a, uint32(av))) = z + 1
I:
	aw = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
H:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax != 0 {
		goto J
	}
	ay = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < A {
		goto K
	}
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(az))) = A + 1
K:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
J:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aB != 0 {
		goto L
	}
	aC = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < B {
		goto M
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = B + 1
M:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
L:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aF != 0 {
		goto N
	}
	aG = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < C {
		goto O
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = C + 1
O:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aJ != 0 {
		goto P
	}
	aK = m.G49
	D = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < D {
		goto Q
	}
	aL = m.G49
	*(*int32)(unsafe.Add(a, uint32(aL))) = D + 1
Q:
	aM = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aM
P:
	if l2 != 0 {
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aN != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 11802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104795
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, h+104387, b+32)
	a = m.M
	goto a
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	goto f
S:
	G = m.G12
	*(*int32)(unsafe.Add(a, uint32(G))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	if 1073741821 < d {
		goto g
	}
	aU = m.G12
	*(*int32)(unsafe.Add(a, uint32(aU))) = d + 3
	goto g
r:
	F = m.G12
	*(*int32)(unsafe.Add(a, uint32(F))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	if d != 1073741823 {
		goto S
	}
	goto s
T:
	I = m.G11
	*(*int32)(unsafe.Add(a, uint32(I))) = e + 2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	if 1073741821 < e {
		goto h
	}
	aZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e + 3
	goto h
t:
	H = m.G11
	*(*int32)(unsafe.Add(a, uint32(H))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	if e != 1073741823 {
		goto T
	}
	goto u
U:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	if 1073741821 < f {
		goto j
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = f + 3
	goto j
v:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	if f != 1073741823 {
		goto U
	}
	goto i
	goto i
}
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, X, aU, t, Y, G, Z, H, aa, I, aV, aW, J, ab, K int32
	var ac, u, aX, aY, aZ, L, a0, a1, ad, N, O, ae, a2, af, ag, P int32
	var i, j, a3, a4, a5, a6, ah, a7, ai, f, c, a8, aj, a9, ba, g int32
	var v, Q, ak, al, am, an, ao, ap, bb, aq, bc, ar, bd, be, o, bf int32
	var as, bg, at, bh, bi, w, d, bj, au, bk, av, bl, bm, p, aw, bn int32
	var ax, bo, ay, bp, bq, x, e, az, aA, k, aB, aC, aD, aE, aF, q int32
	var aG, aH, R, y, z, A, B, S, T, U, V, W, aI, aJ, l, n int32
	var aK, aL, h, C, aM, aN, r, D, br, bs, bt, E, aO, aP, F, aQ int32
	var aR, aS, s int32
	var bu int64
	_, _ = aZ, bt
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bu = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bu
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto b
	}
	if t == 0 {
		goto l
	}
	Y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+104387, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	aS = m.G1
	Fn8287(m, aS+83160, 1214, aS+1665)
	a = m.M
	s = 0
d:
	m.G0 = b + 80
	return s
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+104387, b+32)
	a = m.M
	goto b
w:
	r = i + 2
	goto a
x:
	r = i + 3
	goto a
e:
	a7 = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[141])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if aj == 0 {
		goto y
	}
	a9 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	g = a9
z:
	v = 1215
	Q = 0
	if g == Q {
		goto n
	}
	ak = m.Env.PyObject_IsInstance(m, f, g)
	a = m.M
	if ak == -1 {
		aG = g
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if ak != 0 {
		goto A
	}
	an = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ao {
		l = c
		n = an
		goto h
	}
	ap = m.G11
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao + 1
	l = c
	n = ap
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		h = n
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		h = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = n
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		s = h
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		s = h
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	if aN != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = h
	goto d
q:
	ad = (2 - l2) & 3
	if ad == 0 {
		P = l2
		goto B
	}
	N = l2
	O = b + 72 + l2<<2
	ae = ad
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if a2 == 0 {
		r = N
		goto a
	}
	af = N + 1
	ag = ae + -1
	if ag != 0 {
		N = af
		O = O + 4
		ae = ag
		goto C
	}
	P = af
B:
	if uint32(l2+1) < 3 {
		goto e
	}
	i = P
	j = b + 72 + P<<2
D:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a3 == 0 {
		r = i
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a4 != 0 {
		goto E
	}
	r = i + 1
	goto a
t:
	L = 0
	a0 = m.G1
	a1 = Fn8405(m, l3, Y, b+56, L, b+72, l2, t, a0+83556, L)
	a = m.M
	if a1 < L {
		goto b
	}
	goto q
l:
	if l2 != 2 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto e
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = 0
	aV = m.G1
	aW = Fn8405(m, l3, Y, b+56, I, b+72, l2, t, aV+83556, I)
	a = m.M
	if aW < I {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto q
u:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto m
E:
	a5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a6 == 0 {
		goto x
	}
	ah = i + 4
	if ah != 2 {
		i = ah
		j = j + 16
		goto D
	}
	goto e
y:
	ba = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	g = ba
	goto z
j:
	Fn8256(m, T)
	a = m.M
	Fn8256(m, S)
	a = m.M
	Fn8256(m, V)
	a = m.M
	Fn8256(m, U)
	a = m.M
	aI = m.G1
	Fn8287(m, aI+83160, W, aI+1665)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ == 0 {
		h = Q
		goto i
	}
	l = aJ
	n = Q
	goto h
f:
	S = y
	T = z
	U = 0
	V = A
	W = B
	goto j
n:
	R = 0
	y = R
	z = R
	A = R
	B = v
	goto f
o:
	aH = 0
	y = aH
	z = aG
	A = aH
	B = v
	goto f
A:
	bb = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[142])))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bc)+72))
	if ar == 0 {
		goto J
	}
	bd = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bd
K:
	if o == 0 {
		goto n
	}
	bf = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[143])))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if at == 0 {
		goto L
	}
	bh = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	w = bh
M:
	if w == 0 {
		aG = o
		goto o
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		goto N
	}
	y = w
	z = o
	A = 0
	B = v
	goto f
J:
	be = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = be
	goto K
L:
	bi = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	w = bi
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	bj = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[142])))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if av == 0 {
		goto O
	}
	bl = m.T0[av].(func(*base.Module, int32, int32) int32)(m, f, au)
	a = m.M
	p = bl
P:
	if p != 0 {
		goto Q
	}
	aw = 0
	az = aw
	aA = aw
R:
	S = az
	T = aA
	U = 0
	V = d
	W = 1216
	goto j
O:
	bm = m.Env.PyObject_GetAttr(m, f, au)
	a = m.M
	p = bm
	goto P
S:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	k = m.Env.PyObject_RichCompare(m, d, e, int32(2))
	a = m.M
	if k != 0 {
		goto T
	}
	aB = 0
	S = aB
	T = aB
	U = e
	V = d
	W = v
	goto j
Q:
	bn = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[143])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ay == 0 {
		goto U
	}
	bp = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	x = bp
V:
	if x != 0 {
		goto W
	}
	y = p
	z = 0
	A = d
	B = 1217
	goto f
U:
	bq = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	x = bq
	goto V
W:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e != 0 {
		goto S
	}
	az = p
	aA = x
	goto R
T:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	if q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	if q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = c
	n = k
	goto h
}
func Fn8510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, R, aZ, S, D, E, T, F, a0, a1, g, s, U, t, V int32
	var a2, W, a3, G, X, H, Y, I, Z, j, a4, aa, a5, h, a6, ab int32
	var ac, a7, a8, a9, ad, ae, u, af, ag, ah, v, ai, w, x, aj, ba int32
	var J, bb, k, ak, al, am, bc, bd, be, K, bf, L, i, an, y, bg int32
	var N, bh, bi, ao, bj, bk, l, O, ap, aq, ar, as, bl, P, bm, n int32
	var at, au, bn, bo, bp, av, d, bq, br, z, e, aw, ax, ay, az, bs int32
	var aA, Q, bt, aB, o, p, f, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, A, aO, aP, aQ, aR, aS, c, aT, q, B, aU, aV, C int32
	var aW, aX, r int32
	var bu int64
	_ = a9
	aY = m.G0
	b = aY - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	R = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bu
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D <= -1 {
		goto b
	}
	if D == 0 {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 21309
	a6 = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	if -1 < l2 {
		goto z
	}
	ab = h + 5039
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	if -1 < l2 {
		goto B
	}
	ac = h + 21106
C:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, h+104387, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < af {
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ag
	if ag != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	ah = m.G1
	Fn8287(m, ah+21290, 1221, ah+1665)
	a = m.M
	r = 0
c:
	m.G0 = b + 48
	return r
l:
	aj = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[146])))
	J = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if k == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		y = k
		goto f
	}
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	L = al
	i = k
E:
	if 1073741823 < L {
		y = i
		goto f
	}
	an = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		y = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = i
f:
	bg = m.G5
	if x == bg {
		goto m
	}
	if w == y {
		goto m
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	ao = 1238
	bj = m.G26
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	l = Fn8274(m, bk, b+36, -2147483647, N)
	a = m.M
	if l == N {
		c = ao
		goto a
	}
	O = 0
	Fn8322(m, l, O, O, O)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		c = ao
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	ar = 1238
	if aq == 0 {
		aR = ar
		aS = l
		goto n
	}
	c = ar
a:
	aT = m.G1
	Fn8287(m, aT+21290, c, aT+1665)
	a = m.M
	q = 0
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C == 0 {
		r = q
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		r = q
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		r = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = q
	goto c
d:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	w = v
	x = ai
	goto l
G:
	if g == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
		goto y
	}
k:
	F = 0
	a0 = m.G1
	a1 = Fn8405(m, l3, l1+l2<<2, b+32, F, b+24, l2, D, a0+21309, F)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if a1 < F {
		goto G
	}
	if g != 0 {
		t = g
		goto J
	}
	s = *(*int32)(unsafe.Add(a, uint32(S)+8))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	t = s
J:
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if V != 0 {
		w = t
		x = V
		goto l
	}
	a2 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < W {
		v = t
		goto d
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = W + 1
	v = t
	goto d
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = E
	goto k
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	a4 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < aa {
		v = j
		goto d
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = aa + 1
	v = j
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
	j = I
	goto h
H:
	H = *(*int32)(unsafe.Add(a, uint32(S)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		j = H
		goto h
	}
	I = H
	Z = Y
	goto o
I:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if X < 1073741824 {
		I = G
		Z = X
		goto o
	}
	j = G
	goto h
z:
	ab = h + 4536
	goto A
B:
	ac = h + 104795
	goto C
D:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto p
	}
	bc = m.G17
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, am, bd)
	a = m.M
	if be != 0 {
		goto M
	}
	c = 1237
	goto a
p:
	K = Fn8290(m, J)
	a = m.M
	if K != 0 {
		goto N
	}
	c = 1237
	goto a
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
N:
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	L = bf
	i = K
	goto E
n:
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = aR
	goto a
m:
	as = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[146])))
	P = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[148])))
	bm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bl, P, bm)
	a = m.M
	if n == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		d = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	d = n
q:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G22
	if bq != br {
		goto P
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ax + 1
R:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	bs = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[149])))
	if aA == 0 {
		goto S
	}
	o = z
	p = e
	f = aA
	aC = b + 32
	aD = 2
T:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
U:
	aF = m.Env.PyObject_Vectorcall(m, o, aC, aD, f)
	a = m.M
	if p == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if aF != 0 {
		q = aF
		goto F
	}
	c = 1240
	goto a
O:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, au, bo)
	a = m.M
	if bp != 0 {
		goto V
	}
	c = 1240
	goto a
u:
	av = Fn8290(m, P)
	a = m.M
	if av != 0 {
		d = av
		goto q
	}
	c = 1240
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
v:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if aO <= 1073741823 {
		goto W
	}
	c = 1240
	goto a
S:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	A = z
	goto v
P:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	bt = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[149])))
	if aB == Q {
		A = d
		goto v
	}
	o = d
	p = Q
	f = aB
	aC = b + 36
	aD = -2147483647
	goto T
W:
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	aQ = 1240
	if aP != 0 {
		c = aQ
		goto a
	}
	aR = aQ
	aS = A
	goto n
}
func Fn9037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, aE, b, d, G, aF, n, H, y, I, z, J, aG, aH, A, K int32
	var B, L, o, aI, aJ, aK, aL, aM, N, C, D, O, aN, P, Q, E int32
	var g, h, aO, aP, aQ, aR, R, aS, j, p, S, aT, aU, aV, T, aW int32
	var U, aX, aY, c, F, f, aZ, V, a0, W, a1, a2, X, a3, a4, a5 int32
	var a6, Y, q, Z, aa, ab, ac, ad, e, a7, a8, ae, af, ag, a9, ah int32
	var ba, ai, aj, i, bb, ak, bc, al, bd, am, an, ao, ap, aq, r, s int32
	var ar, as, t, at, au, av, aw, k, u, be, bf, bg, v, ax, ay, w int32
	var az, aA, aB, aC, aD, l int32
	var bh int64
	_, _ = aK, bg
	x = 0
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == x {
		l = x
		goto c
	}
	G = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	bh = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bh
	if l3 == 0 {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto m
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 21106
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, o+104387, b)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if w == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aD = m.G1
	Fn8910(m, aD+71910, 183, aD+1306)
	a = m.M
	l = x
c:
	m.G0 = b + 80
	return l
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if v == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 21106
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+104387, b+32)
	a = m.M
	goto d
z:
	k = g + 2
	goto a
A:
	k = g + 3
	goto a
f:
	aS = m.G25
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < S {
		goto B
	}
	aT = m.G25
	*(*int32)(unsafe.Add(a, uint32(aT))) = S + 1
B:
	aU = m.G5
	if j != aU {
		goto C
	}
	aV = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[153])))
	aW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	U = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if U == 0 {
		goto D
	}
	aX = m.T0[U].(func(*base.Module, int32, int32) int32)(m, p, T)
	a = m.M
	c = aX
E:
	F = 0
	if c == F {
		i = F
		goto p
	}
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		i = F
		goto p
	}
	aZ = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[154])))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(a0)+64))
	if W == 0 {
		goto F
	}
	a1 = m.G1
	a2 = m.Env.Py_EnterRecursiveCall(m, a1+8445)
	a = m.M
	if a2 != 0 {
		goto i
	}
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if X != 0 {
		q = X
		goto q
	}
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 != 0 {
		goto i
	}
	a4 = m.G1
	a5 = m.G18
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.Env.PyErr_SetString(m, a6, a4+40250)
	a = m.M
i:
	i = f
p:
	bb = m.G25
	ak = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ak {
		goto r
	}
	bc = m.G25
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = al
	if al != 0 {
		goto r
	}
	bd = m.G25
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
r:
	if c == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	if i == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	aq = m.G1
	Fn8910(m, aq+71910, 185, aq+1306)
	a = m.M
	r = 0
G:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= av {
		l = r
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		l = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = r
	goto c
s:
	N = (2 - l2) & 3
	if N == 0 {
		E = l2
		goto H
	}
	C = l2
	D = b + 56 + l2<<2
	O = N
I:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN == 0 {
		k = C
		goto a
	}
	P = C + 1
	Q = O + -1
	if Q != 0 {
		C = P
		D = D + 4
		O = Q
		goto I
	}
	E = P
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = E
	h = b + 56 + E<<2
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if aO == 0 {
		k = g
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aP != 0 {
		goto K
	}
	k = g + 1
	goto a
w:
	aL = m.G1
	aM = Fn9038(m, l3, H, b+64, d, b+56, l2, n, aL+72120, 1)
	a = m.M
	if aM < 0 {
		goto d
	}
	goto s
m:
	if l2 != 2 {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto f
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	aG = m.G1
	aH = Fn9038(m, l3, H, b+64, d, b+56, l2, n, aG+72120, 1)
	a = m.M
	if aH < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
x:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto n
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aQ == 0 {
		goto z
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aR == 0 {
		goto A
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto J
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	a7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[155])))
	ae = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	af = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ag {
		goto t
	}
	a9 = m.G25
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ah
	if ah != 0 {
		goto t
	}
	ba = m.G25
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
t:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if af != 0 {
		r = af
		goto G
	}
	goto g
C:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		e = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad + 1
	e = j
	goto b
D:
	aY = m.Env.PyObject_GetAttr(m, p, T)
	a = m.M
	c = aY
	goto E
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto v
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		e = q
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		e = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = q
	goto b
F:
	Y = m.Env.PyObject_Call(m, c, V, f)
	a = m.M
	if Y == 0 {
		goto i
	}
	q = Y
	goto q
}
func Fn9089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aF, b, I, w, x, J, y, K, z, L, A, aG, aH, N, aI int32
	var O, aJ, P, i, aK, B, aL, j, Q, C, D, R, k, S, aM, T int32
	var aN, U, g, aO, V, W, aP, aQ, aR, l, aS, f, n, h, d, aT int32
	var aU, aV, X, Y, Z, o, E, aW, aX, aY, aa, ab, aZ, a0, c, ac int32
	var ad, F, ae, G, a1, a2, e, af, a3, a4, ag, ah, ai, aj, ak, al int32
	var am, H, an, ao, ap, aq, p, ar, as, at, au, av, aw, ax, q, a5 int32
	var a6, a7, r, ay, az, s, aA, aB, t, aC, aD, aE, u int32
	var a8, a9 int64
	_, _, _ = aO, aR, a7
	v = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	I = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == v {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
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
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 9772
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 21106
	aO = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto x
	}
	V = g + 4536
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	if l2 < 2 {
		goto z
	}
	W = 3
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, g+104387, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	aE = m.G1
	Fn8910(m, aE+9695, 434, aE+1306)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 9772
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 21106
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, q+104387, b+32)
	a = m.M
	goto d
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto B
	}
	aT = m.G1
	aU = m.G6
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	m.Env.PyErr_SetString(m, aV, aT+40175)
	a = m.M
a:
	aq = m.G1
	Fn8910(m, aq+9695, 436, aq+1306)
	a = m.M
	p = 0
C:
	if f == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if h == 0 {
		goto i
	}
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
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		u = p
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		u = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = p
	goto g
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = aS
	n = l
	goto o
j:
	switch l2 + -2 {
	case 0:
		C = v
		goto p
	case 1:
		goto D
	default:
		goto w
	}
k:
	A = 0
	aG = m.G1
	aH = Fn9038(m, l3, l1+l2<<2, b+64, A, b+80, l2, w, aG+9772, A)
	a = m.M
	if aH < A {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N != 0 {
		i = N
		goto E
	}
	aI = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < O {
		goto F
	}
	aJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O + 1
F:
	P = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	i = P
E:
	if 1 < uint32(l2) {
		l = i
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if aK == 0 {
		ax = l2
		goto n
	}
	B = l2 + 1
	if B == 2 {
		l = i
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b+80+B<<2)))
	if aL == 0 {
		ax = B
		goto n
	}
	l = i
	goto c
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	goto k
m:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto l
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto m
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	if C != 0 {
		f = k
		n = C
		goto o
	}
	aM = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < T {
		goto L
	}
	aN = m.G12
	*(*int32)(unsafe.Add(a, uint32(aN))) = T + 1
L:
	U = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	l = U
	goto c
D:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Q + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	C = j
	goto p
x:
	V = g + 5039
	goto y
z:
	W = 2
	goto A
B:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Y = b + 68
	Z = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[158])))
	E = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[159])))
	if E != aW {
		goto O
	}
	aa = 24
P:
	ab = *(*int32)(unsafe.Add(a, uint32(o+aa)))
	if ab == 0 {
		goto q
	}
	aZ = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, Y, -2147483646, 0)
	a = m.M
	c = aZ
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto r
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if c == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		G = F
		goto R
	}
	ae = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	G = ae
R:
	a1 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a2 = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[160])))
	if e == 0 {
		goto S
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = af + 1
T:
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[161])))
	ag = m.Env.PyObject_VectorcallMethod(m, a4, b+64, int32(-2147483646), e)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if ag == 0 {
		goto a
	}
	p = ag
	goto C
q:
	a0 = m.Env.PyObject_VectorcallDict(m, o, Y, int32(-2147483646), int32(0))
	a = m.M
	c = a0
	goto Q
O:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+85)))
	if aX&8 == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)+28))
	aa = aY
	goto P
S:
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		ao = H
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto a
	}
	ao = an
U:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
