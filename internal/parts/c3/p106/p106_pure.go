//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p105"
	"unsafe"
)

func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, I, aC, p, J, x, K, y, L, aD, aE, z, N, A, O int32
	var q, aF, aG, aH, aI, aJ, P, B, C, Q, aK, R, S, D, e, f int32
	var aL, aM, aN, aO, T, i, aP, aQ, U, V, aR, E, aS, j, W, X int32
	var aT, aU, aV, Y, c, aW, Z, aX, aa, aY, aZ, d, r, ab, a0, a1 int32
	var F, G, ac, ad, ae, af, k, ag, ah, g, H, l, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, h, s, as, at, t, au, av, n, u, a2 int32
	var a3, a4, v, aw, ax, w, ay, az, aA, o int32
	var a5 int64
	_, _ = aH, a4
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	I = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	a5 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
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
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+88888, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	aA = m.G1
	Fn363(m, aA+44338, 188, aA+1587)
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
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 44600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+88888, b+32)
	a = m.M
	goto c
v:
	n = e + 2
	goto b
w:
	n = e + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = m.G33
	if aP != aQ {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		h = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = U + 1
	h = i
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		o = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		o = h
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = av
	if av != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	o = h
	goto e
m:
	P = (2 - l2) & 3
	if P == 0 {
		D = l2
		goto y
	}
	B = l2
	C = b + 72 + l2<<2
	Q = P
z:
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if aK == 0 {
		n = B
		goto b
	}
	R = B + 1
	S = Q + -1
	if S != 0 {
		B = R
		C = C + 4
		Q = S
		goto z
	}
	D = R
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = D
	f = b + 72 + D<<2
A:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL == 0 {
		n = e
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aM != 0 {
		goto B
	}
	n = e + 1
	goto b
s:
	aI = m.G1
	aJ = Fn574(m, l3, J, b+56, b+72, l2, p, aI+44600)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto m
j:
	if l2 != 2 {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	aD = m.G1
	aE = Fn574(m, l3, J, b+56, b+72, l2, p, aD+44600)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	goto k
B:
	aN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aO == 0 {
		goto w
	}
	T = e + 4
	if T != 2 {
		e = T
		f = f + 16
		goto A
	}
	goto f
x:
	V = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[2])))
	E = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[3])))
	aS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aR, E, aS)
	a = m.M
	if j == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		c = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = W + 1
	c = j
n:
	aW = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[4])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if aa == 0 {
		goto H
	}
	aY = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	d = aY
I:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto J
	}
	if 1073741823 < r {
		goto o
	}
	ab = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = m.G28
	if a0 == a1 {
		goto K
	}
	k = d
	ag = -2147483648
	ah = b + 60
	g = 0
L:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	l = Fn352(m, k, ah, ag, H)
	a = m.M
	if g == H {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if l == 0 {
		goto a
	}
	am = 0
	Fn404(m, l, am, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao == 0 {
		aq = l
		goto q
	}
a:
	ar = m.G1
	Fn363(m, ar+44338, 196, ar+1587)
	a = m.M
	h = 0
	goto l
G:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto M
	}
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_GivenExceptionMatches(m, X, aU)
	a = m.M
	if aV == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Y = Fn366(m, E)
	a = m.M
	if Y == 0 {
		goto a
	}
	c = Y
	goto n
H:
	aZ = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	d = aZ
	goto I
q:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto a
J:
	if 1073741823 < r {
		goto a
	}
	ap = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto a
	}
	aq = c
	goto q
K:
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
N:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	k = F
	ag = 1
	ah = b + 56
	g = G
	goto L
}
func Fn752(m *base.Module) int32 {
	a := m.M
	var ae, b, q, af, r, g, ag, ah, s, d, ai, aj, ak, al, t, u int32
	var am, v, w, an, x, y, h, ao, ap, z, A, aq, B, C, ar, D int32
	var E, as, at, F, i, au, av, G, j, aw, H, e, ax, ay, az, I int32
	var k, aA, aB, J, K, aC, L, l, aD, aE, N, O, aF, P, n, aG int32
	var aH, Q, o, aI, aJ, R, f, aK, aL, aM, S, p, aN, aO, T, U int32
	var V, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, W, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, X, Y, bk, Z, aa, ab, bl, ac, ad int32
	var bm, bn, bo, bp, bq int64
	ae = m.G0
	b = ae - 160
	m.G0 = b
	q = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	r = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6]))) = r
	if r == 0 {
		goto a
	}
	g = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	t = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	x = m.G5
	y = m.Env.PySlice_New(m, x, an, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[16]))) = y
	if y == 0 {
		goto a
	}
	h = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq
	B = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	D = m.G5
	E = m.Env.PySlice_New(m, ar, D, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[23]))) = E
	if E == 0 {
		goto a
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	at = m.G1
	F = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[24]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26]))) = G
	if G == 0 {
		goto a
	}
	j = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	bm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = base.I64_rotl(bm, int64(32))
	H = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = H
	if H == 0 {
		goto a
	}
	e = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	I = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = I
	if I == 0 {
		goto a
	}
	k = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	J = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32]))) = J
	if J == 0 {
		goto a
	}
	K = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	L = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	P = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[36]))) = P
	if P == 0 {
		goto a
	}
	n = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	Q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37]))) = Q
	if Q == 0 {
		goto a
	}
	o = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40]))) = R
	if R == 0 {
		goto a
	}
	f = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = S
	if S == 0 {
		goto a
	}
	p = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	T = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45]))) = T
	if T == 0 {
		goto a
	}
	U = m.G1
	bn = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bn
	V = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[47]))) = V
	if V == 0 {
		goto a
	}
	c = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aY
	bo = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	bp = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	ba = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	X = m.Env.PyTuple_FromArray(m, b, int32(39))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[84])))
	Z = m.G5
	aa = m.Env.PySlice_New(m, Z, bk, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[85]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[86]))) = ac
	if ac != 0 {
		ad = 0
		goto b
	}
a:
	ad = -1
b:
	m.G0 = b + 160
	return ad
}
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, al, b, am, x, y, C, an, ao, j, s, ap, aq, ar, t, D int32
	var e, E, as, at, g, au, av, d, n, F, G, H, aw, ax, u, ay int32
	var az, aA, I, J, o, p, K, L, z, A, N, O, v, h, k, w int32
	var aB, c, P, Q, R, S, aC, aD, aE, aF, T, U, l, V, aG, aH int32
	var W, aI, aJ, q, X, Y, Z, aa, ab, ac, ad, ae, af, f, ag, ah int32
	var i, ai, aj, ak, r int32
	var aK int64
	_, _ = ar, aA
	B = 0
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	am = m.G1
	aK = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aK
	if l3 == B {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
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
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 50499
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 89434
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, u+88888, b)
	a = m.M
b:
	ak = m.G1
	Fn762(m, ak+50480, 457, ak+2085)
	a = m.M
	r = 0
d:
	m.G0 = b + 80
	return r
c:
	if e == 0 {
		r = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		r = i
		goto d
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = i
	goto d
a:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		i = f
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		i = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = f
	goto c
k:
	f = 0
	goto a
l:
	af = m.G1
	Fn762(m, af+50480, 464, af+2085)
	a = m.M
	goto k
u:
	ae = m.G1
	Fn762(m, ae+50480, 462, ae+2085)
	a = m.M
	i = 0
	goto c
v:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ad = m.G1
	Fn762(m, ad+50480, 464, ad+2085)
	a = m.M
	goto k
w:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto n
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Z
	if Z != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aa = m.G1
	Fn762(m, aa+50480, 462, aa+2085)
	a = m.M
	i = 0
	goto c
e:
	aB = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	c = Fn768(m, k, v, w)
	a = m.M
	if h == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < R {
		goto o
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = S
	if S != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if c == 0 {
		goto l
	}
	aC = m.G11
	if c == aC {
		goto p
	}
	aD = m.G12
	if c == aD {
		goto p
	}
	aE = m.G5
	if c != aE {
		goto x
	}
p:
	aF = m.G11
	U = base.B2i32(c == aF)
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if U == 0 {
		goto z
	}
	if 1073741823 < l {
		goto q
	}
	V = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[90])))
	W = m.Env.PyObject_HasAttrWithError(m, e, aH)
	a = m.M
	if W == -1 {
		goto l
	}
	aI = m.G12
	aJ = m.G11
	if W != 0 {
		goto A
	}
	q = aI
B:
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		f = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	f = q
	goto a
C:
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < K {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = K + 1
D:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
E:
	z = 3
	A = b + 64
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O != 0 {
		v = A
		h = p
		k = o
		w = z
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = A
	h = p
	k = o
	w = z
	goto e
F:
	if j == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
f:
	E = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[89])))
	g = Fn758(m, at, b+64, 1)
	a = m.M
	if g == 0 {
		goto u
	}
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[88])))
	d = Fn759(m, g, av)
	a = m.M
	if d == 0 {
		goto w
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto r
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
G:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G28
	if aw == ax {
		goto C
	}
	v = b + 68
	h = 0
	k = d
	w = -2147483646
	goto e
i:
	if l2 != 1 {
		goto t
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		e = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	e = t
	goto f
j:
	an = m.G1
	ao = Fn860(m, l3, l1+l2<<2, b+64, b+60, l2, x, an+50499)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ao < 0 {
		goto F
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 50499
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 89434
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, s+88888, b+32)
	a = m.M
	goto b
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < C {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = C + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto j
x:
	T = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if T < 0 {
		goto v
	}
	U = T
	goto y
z:
	if 1073741823 < l {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
A:
	q = aJ
	goto B
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aV = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[91])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 48388
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 89434
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, t+88888, b)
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
	Fn956(m, ay+48370, 225, ay+1451)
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
	Fn956(m, ar+48370, 226, ar+1451)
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
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[92])))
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
	m.Env.PyErr_SetString(m, aS, aQ+33398)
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
	aC = Fn1094(m, l3, l1+l2<<2, b+64, c, b+60, l2, w, aB+48388, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 48388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 89434
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, r+88888, b+32)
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
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, ax, b, ay, A, B, K, C, az, aA, h, u, aB, aC, aD, v int32
	var L, e, N, aE, aF, f, aG, aH, c, q, O, P, n, aI, D, i int32
	var aJ, Q, E, w, aK, aL, aM, R, S, T, F, U, aN, j, k, l int32
	var aO, V, aP, W, aQ, aR, G, aS, aT, aU, x, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, d, aV, H, aW, aX, y, aY, aZ, r, I, ah int32
	var ai, s, aj, ak, al, am, an, ao, ap, o, p, aq, ar, as, at, g int32
	var z, au, av, aw, t int32
	var a0 int64
	_, _ = aD, aM
	J = 0
	ax = m.G0
	b = ax - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	ay = m.G1
	a0 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a0
	if l3 == J {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto a
	}
	if A == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 36714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 89434
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, w+88888, b)
	a = m.M
a:
	aw = m.G1
	Fn956(m, aw+36696, 301, aw+1451)
	a = m.M
	t = 0
d:
	m.G0 = b + 64
	return t
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		t = g
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < au {
		t = g
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = av
	if av != 0 {
		t = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = g
	goto d
f:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if o == 0 {
		g = p
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		g = p
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		g = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = p
	goto b
p:
	o = ap
	p = 0
	goto f
u:
	Fn1100(m, n, k, j, l)
	a = m.M
	ao = m.G1
	Fn956(m, ao+36696, 305, ao+1451)
	a = m.M
	ap = 0
	goto p
e:
	an = m.G1
	Fn956(m, an+36696, 302, an+1451)
	a = m.M
	g = 0
	goto b
v:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
q:
	aO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[94])))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if W == 0 {
		goto w
	}
	aQ = m.T0[W].(func(*base.Module, int32, int32) int32)(m, e, V)
	a = m.M
	G = aQ
x:
	if G != 0 {
		goto y
	}
	aS = m.G4
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = Fn1096(m, n, aT)
	a = m.M
	if aU == 0 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+88))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = X
	if x == X {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Y {
		goto g
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Z
	if Z != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
z:
	Fn1100(m, n, k, j, l)
	a = m.M
	d = e
A:
	aV = m.Env.PyObject_IsSubclass(m, d, c)
	a = m.M
	switch aV + 1 {
	case 0:
		s = 309
		goto c
	case 1:
		goto B
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak <= 1073741823 {
		goto C
	}
	o = d
	p = d
	goto f
D:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
E:
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
F:
	aN = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	k = F
	l = aN
	goto q
G:
	if h == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < R {
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	if S != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	N = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[96])))
	f = Fn944(m, aF, b+56, 1)
	a = m.M
	if f == 0 {
		goto e
	}
	aG = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[95])))
	c = Fn945(m, f, aH)
	a = m.M
	if c == 0 {
		goto v
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	if q == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto r
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(n)+92))
	D = aI
H:
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	if i == 0 {
		goto I
	}
	aJ = m.G5
	if i != aJ {
		goto D
	}
I:
	Q = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if Q != 0 {
		D = Q
		goto H
	}
	E = 0
	j = E
	k = E
	l = E
	goto q
m:
	if l2 != 1 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < L {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = L + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e = v
	goto h
n:
	C = 0
	az = m.G1
	aA = Fn1094(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, az+36714, C)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aA < C {
		goto G
	}
	if l2 != 0 {
		e = h
		goto h
	}
	if h != 0 {
		e = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 36714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 89434
	aB = m.G13
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = m.Env.PyErr_Format(m, aC, u+88888, b+32)
	a = m.M
	goto a
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < K {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = K + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto n
w:
	aR = m.Env.PyObject_GetAttr(m, e, V)
	a = m.M
	G = aR
	goto x
y:
	if k == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if l == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	d = G
	goto A
c:
	aj = m.G1
	Fn956(m, aj+36696, s, aj+1451)
	a = m.M
	ap = d
	goto p
B:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	y = 310
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	r = Fn949(m, aZ, b+60, -2147483647, H)
	a = m.M
	if r == H {
		s = y
		goto c
	}
	I = 0
	Fn992(m, r, I, I, I)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		s = y
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ai
	if ai != 0 {
		s = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = y
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
	o = d
	p = d
	goto f
}
func Fn1963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ay, b, c, v, w, D, x, E, y, az, aA, F, aB, G, aC int32
	var H, d, I, aD, J, aE, K, e, L, aF, N, aG, O, f, P, aH int32
	var Q, aI, R, g, aJ, z, aK, A, aL, aM, aN, aO, h, aP, aQ, aR int32
	var S, i, aS, aT, aU, j, T, aV, aW, aX, aY, aZ, k, U, V, l int32
	var W, X, n, Y, Z, o, aa, ab, p, ac, ad, q, ae, af, r, ag int32
	var ah, ai, a0, aj, a1, s, ak, al, t, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, a2, ax, a3, a4, u int32
	var B, a5, a6, a7, a8 int64
	_, _, _, _ = aO, aR, aU, aZ
	C = 0
	ay = m.G0
	b = ay - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	c = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	if l3 == C {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 32771
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 18628
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, h+88888, b+16)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if l == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+144))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ai = m.G1
	Fn1783(m, ai+32745, 2520, ai+2303)
	a = m.M
	u = 0
i:
	m.G0 = b + 160
	return u
w:
	a0 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < aj {
		goto x
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = aj + 1
x:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = m.G5
	if 1073741823 < aw {
		u = a2
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	a3 = m.G5
	if ax != 0 {
		u = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a4 = m.G5
	u = a4
	goto i
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if k == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if j != 0 {
		goto w
	}
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 32771
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, T+81565, b+48)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 32771
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 18628
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, i+88888, b+64)
	a = m.M
	goto a
m:
	if l2 != 2 {
		goto v
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 32771
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, A+81565, b)
	a = m.M
	goto a
n:
	y = 0
	az = m.G1
	aA = Fn1888(m, l3, l1+l2<<2, b+96, y, b+128, l2, v, az+32771, y)
	a = m.M
	if aA < y {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F != 0 {
		d = F
		goto y
	}
	aB = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < G {
		goto z
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = G + 1
z:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	d = H
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if I != 0 {
		e = I
		goto A
	}
	aD = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < J {
		goto B
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = J + 1
B:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	e = K
A:
	L = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if L != 0 {
		f = L
		goto C
	}
	aF = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < N {
		goto D
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = N + 1
D:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	f = O
C:
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 0 {
		g = P
		goto E
	}
	aH = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Q {
		goto F
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = Q + 1
F:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	g = R
E:
	if 2 <= uint32(l2) {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if aJ == 0 {
		S = l2
		goto t
	}
	z = l2 + 1
	if z == 2 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+128+z<<2)))
	if aK != 0 {
		goto l
	}
	S = z
	goto t
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	goto o
}
func Fn1972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ay, b, c, v, w, D, x, E, y, az, aA, F, aB, G, aC int32
	var H, d, I, aD, J, aE, K, e, L, aF, N, aG, O, f, P, aH int32
	var Q, aI, R, g, aJ, z, aK, A, aL, aM, aN, aO, h, aP, aQ, aR int32
	var S, i, aS, aT, aU, j, T, aV, aW, aX, aY, aZ, k, U, V, l int32
	var W, X, n, Y, Z, o, aa, ab, p, ac, ad, q, ae, af, r, ag int32
	var ah, ai, a0, aj, a1, s, ak, al, t, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, a2, ax, a3, a4, u int32
	var B, a5, a6, a7, a8 int64
	_, _, _, _ = aO, aR, aU, aZ
	C = 0
	ay = m.G0
	b = ay - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	c = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a8
	if l3 == C {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto a
	}
	if v == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 32301
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 18628
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, h+88888, b+16)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if l == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if n == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	if Z != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if o == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aa {
		goto e
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	if ab != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+144))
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
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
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
	r = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if r == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	ai = m.G1
	Fn1783(m, ai+32275, 2823, ai+2303)
	a = m.M
	u = 0
i:
	m.G0 = b + 160
	return u
w:
	a0 = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < aj {
		goto x
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = aj + 1
x:
	s = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if s == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if t == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto k
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto s
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = m.G5
	if 1073741823 < aw {
		u = a2
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	a3 = m.G5
	if ax != 0 {
		u = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a4 = m.G5
	u = a4
	goto i
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if k == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if j != 0 {
		goto w
	}
	T = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 32301
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, T+81565, b+48)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 32301
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 18628
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, i+88888, b+64)
	a = m.M
	goto a
m:
	if l2 != 2 {
		goto v
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 32301
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	aM = m.G13
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = m.Env.PyErr_Format(m, aN, A+81565, b)
	a = m.M
	goto a
n:
	y = 0
	az = m.G1
	aA = Fn1888(m, l3, l1+l2<<2, b+96, y, b+128, l2, v, az+32301, y)
	a = m.M
	if aA < y {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if F != 0 {
		d = F
		goto y
	}
	aB = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < G {
		goto z
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = G + 1
z:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	d = H
y:
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if I != 0 {
		e = I
		goto A
	}
	aD = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < J {
		goto B
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = J + 1
B:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	e = K
A:
	L = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if L != 0 {
		f = L
		goto C
	}
	aF = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < N {
		goto D
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = N + 1
D:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = O
	f = O
C:
	P = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if P != 0 {
		g = P
		goto E
	}
	aH = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Q {
		goto F
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = Q + 1
F:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	g = R
E:
	if 2 <= uint32(l2) {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if aJ == 0 {
		S = l2
		goto t
	}
	z = l2 + 1
	if z == 2 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+128+z<<2)))
	if aK != 0 {
		goto l
	}
	S = z
	goto t
o:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	goto n
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < D {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = D + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	goto o
}
func Fn2005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, n, H, u, I, v, J, w, aB, aC, x, K, y int32
	var L, o, aD, aE, aF, z, aG, aH, N, A, B, O, aI, P, Q, C int32
	var g, h, aJ, aK, aL, aM, R, S, aN, aO, aP, D, aQ, i, T, U int32
	var aR, aS, aT, V, d, aU, aV, E, F, W, X, Y, Z, e, c, aa int32
	var ab, ac, aW, f, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, j, p, aq, ar, q, as, at, k, r, aX, aY, aZ, s, au, av int32
	var t, aw, ax, ay, l int32
	var a0 int64
	_, _ = aF, aZ
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	a0 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	H = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 60115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+88888, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ay = m.G1
	Fn1783(m, ay+60089, 4693, ay+2303)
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
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 60115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 18628
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, r+88888, b+32)
	a = m.M
	goto c
u:
	k = g + 2
	goto b
v:
	k = g + 3
	goto b
f:
	S = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[110])))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aP, D, aQ)
	a = m.M
	if i == 0 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		d = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
	d = i
m:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = m.G28
	if aU == aV {
		goto x
	}
	e = d
	c = 0
	aa = b + 64 | 4
	ab = -2147483648
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	ac = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	f = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[112])))
	if f == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
A:
	ae = m.Env.PyObject_Vectorcall(m, e, aa, ab, f)
	a = m.M
	if c == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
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
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if ae == 0 {
		goto a
	}
	j = ae
B:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = j
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		l = j
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = j
	goto e
p:
	N = (2 - l2) & 3
	if N == 0 {
		C = l2
		goto C
	}
	A = l2
	B = b + 56 + l2<<2
	O = N
D:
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
		goto D
	}
	C = P
C:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = C
	h = b + 56 + C<<2
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ == 0 {
		k = g
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto F
	}
	k = g + 1
	goto b
r:
	z = 0
	aG = m.G1
	aH = Fn1888(m, l3, H, b+64, z, b+56, l2, n, aG+60115, z)
	a = m.M
	if aH < z {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < J {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	w = 0
	aB = m.G1
	aC = Fn1888(m, l3, H, b+64, w, b+56, l2, n, aB+60115, w)
	a = m.M
	if aC < w {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
s:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto l
F:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aL == 0 {
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aM == 0 {
		goto v
	}
	R = g + 4
	if R != 2 {
		g = R
		h = h + 16
		goto E
	}
	goto f
a:
	ap = m.G1
	Fn1783(m, ap+60089, 4713, ap+2303)
	a = m.M
	j = 0
	goto B
w:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto K
	}
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_GivenExceptionMatches(m, U, aS)
	a = m.M
	if aT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	V = Fn1799(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	d = V
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
L:
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
M:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto q
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	e = E
	c = F
	aa = b + 64
	ab = 1
	goto y
z:
	if c == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, b, G, aC, n, H, v, I, w, J, aD, aE, x, K, y, L int32
	var o, aF, aG, aH, aI, aJ, N, z, A, O, aK, P, Q, B, d, e int32
	var aL, aM, aN, aO, R, S, aP, C, aQ, D, aR, i, T, U, aS, aT int32
	var aU, V, c, aV, W, aW, X, aX, aY, f, aZ, a0, E, F, Y, Z int32
	var aa, ab, j, g, ac, ad, p, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, h, q, as, at, r, au, av, k, s, a1, a2 int32
	var a3, t, aw, ax, u, ay, az, aA, l int32
	var a4 int64
	_, _ = aH, a3
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	G = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	a4 = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 4247
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, o+88888, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn2503(m, aA+4189, 292, aA+2152)
	a = m.M
	l = 0
e:
	m.G0 = b + 80
	return l
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 4247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 18628
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+88888, b+32)
	a = m.M
	goto c
v:
	k = d + 2
	goto b
w:
	k = d + 3
	goto b
f:
	S = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[115])))
	D = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[116])))
	aR = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, D, aR)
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
	aV = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[117])))
	aW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if X == 0 {
		goto y
	}
	aX = m.T0[X].(func(*base.Module, int32, int32) int32)(m, C, W)
	a = m.M
	f = aX
z:
	if f == 0 {
		goto A
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = m.G28
	if aZ == a0 {
		goto B
	}
	j = c
	g = 0
	ac = b + 68
	ad = -2147483646
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	p = Fn2517(m, j, ac, ad)
	a = m.M
	if g == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto m
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if p == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		h = am
		goto p
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	h = ao
p:
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto i
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		l = h
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		l = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = h
	goto e
q:
	N = (2 - l2) & 3
	if N == 0 {
		B = l2
		goto D
	}
	z = l2
	A = b + 56 + l2<<2
	O = N
E:
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if aK == 0 {
		k = z
		goto b
	}
	P = z + 1
	Q = O + -1
	if Q != 0 {
		z = P
		A = A + 4
		O = Q
		goto E
	}
	B = P
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	d = B
	e = b + 56 + B<<2
F:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if aL == 0 {
		k = d
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aM != 0 {
		goto G
	}
	k = d + 1
	goto b
s:
	aI = m.G1
	aJ = Fn2558(m, l3, H, b+64, b+56, l2, n, aI+4247)
	a = m.M
	if aJ < 0 {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto f
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aD = m.G1
	aE = Fn2558(m, l3, H, b+64, b+56, l2, n, aD+4247)
	a = m.M
	if aE < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
G:
	aN = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aN == 0 {
		goto v
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aO == 0 {
		goto w
	}
	R = d + 4
	if R != 2 {
		d = R
		e = e + 16
		goto F
	}
	goto f
a:
	ar = m.G1
	Fn2503(m, ar+4189, 293, ar+2152)
	a = m.M
	h = 0
	goto p
x:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto L
	}
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, U, aT)
	a = m.M
	if aU == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	V = Fn2522(m, D)
	a = m.M
	if V == 0 {
		goto a
	}
	c = V
	goto l
y:
	aY = m.Env.PyObject_GetAttr(m, C, W)
	a = m.M
	f = aY
	goto z
A:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
M:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto r
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	j = E
	g = F
	ac = b + 64
	ad = 3
	goto C
}
func Fn2873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var az, b, G, aA, p, H, y, I, z, J, aB, K, aC, A, L, B int32
	var N, q, aD, aE, aF, aG, O, aH, P, C, D, Q, aI, R, S, E int32
	var g, h, aJ, aK, aL, aM, T, e, U, c, F, aN, aO, f, V, W int32
	var X, aP, aQ, Y, r, Z, aa, ab, ac, d, ad, ae, aR, aS, s, af int32
	var ag, ah, ai, aj, ak, i, j, al, k, l, am, an, ao, ap, t, aq int32
	var ar, u, as, at, n, v, aT, aU, aV, w, au, av, x, aw, ax, ay int32
	var o int32
	var aW int64
	_, _ = aF, aV
	az = m.G0
	b = az - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	aW = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aW
	if l3 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto k
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto l
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, q+88888, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	ay = m.G1
	Fn2755(m, ay+11663, 245, ay+1948)
	a = m.M
	o = 0
d:
	m.G0 = b + 80
	return o
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 11677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, v+88888, b+32)
	a = m.M
	goto b
v:
	n = g + 2
	goto a
w:
	n = g + 3
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = U + 1
x:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, aO, b+56, int32(-2147483647), F)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f != 0 {
		goto y
	}
	i = F
	j = 248
f:
	al = m.G1
	Fn2755(m, al+11663, j, al+1948)
	a = m.M
	k = 0
	l = i
z:
	if f == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto h
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		o = k
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		o = k
		goto d
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		o = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = k
	goto d
n:
	P = (2 - l2) & 3
	if P == 0 {
		E = l2
		goto A
	}
	C = l2
	D = b + 72 + l2<<2
	Q = P
B:
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI == 0 {
		n = C
		goto a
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
		goto e
	}
	g = E
	h = b + 72 + E<<2
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if aJ == 0 {
		n = g
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aK != 0 {
		goto D
	}
	n = g + 1
	goto a
s:
	aG = m.G1
	O = 0
	aH = Fn2840(m, l3, H, b+56, b+72, l2, p, aG+11677, O)
	a = m.M
	if aH < O {
		goto b
	}
	goto n
k:
	if l2 != 2 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto e
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aB = m.G1
	K = 0
	aC = Fn2840(m, l3, H, b+56, b+72, l2, p, aB+11677, K)
	a = m.M
	if aC < K {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < I {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto l
D:
	aL = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aL == 0 {
		goto v
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aM == 0 {
		goto w
	}
	T = g + 4
	if T != 2 {
		g = T
		h = h + 16
		goto C
	}
	goto e
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Y = 0
	r = m.Env.PyObject_VectorcallMethod(m, aQ, b+56, int32(-2147483646), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if r == 0 {
		i = Y
		j = 249
		goto f
	}
	ab = 250
	ac = Fn2874(m, r, e)
	a = m.M
	if !(0 <= ac) {
		i = r
		j = ab
		goto f
	}
	d = r
	ad = ac
J:
	if ad == 0 {
		goto K
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483646), int32(0))
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto p
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if s != 0 {
		goto M
	}
	i = d
	j = 251
	goto f
K:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
N:
	k = d
	l = d
	goto z
q:
	i = s
	j = ab
	goto f
M:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	aj = Fn2874(m, s, e)
	a = m.M
	if 0 <= aj {
		d = s
		ad = aj
		goto J
	}
	goto q
	goto q
}
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, D, av, n, E, u, F, v, G, aw, H, ax, w, I, x int32
	var J, o, ay, az, aA, aB, K, aC, L, y, z, N, aD, O, P, A int32
	var f, g, aE, aF, aG, aH, Q, c, e, R, S, aI, aJ, T, B, U int32
	var V, W, aK, aL, aM, aN, aO, aP, aQ, aR, i, h, aS, aT, d, X int32
	var Y, Z, aa, ab, ac, aU, aV, ad, ae, C, af, ag, ah, ai, aj, ak int32
	var j, p, al, am, q, an, ao, k, r, aW, aX, aY, s, ap, aq, t int32
	var ar, as, at, l int32
	var aZ int64
	var a0 float64
	_, _ = aA, aY
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	if l3 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto c
	}
	if n == 0 {
		goto k
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto l
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 16073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	ay = m.G13
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+88888, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	at = m.G1
	Fn2755(m, at+16059, 287, at+1948)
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
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 16073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 18628
	aW = m.G13
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, r+88888, b+32)
	a = m.M
	goto c
t:
	k = f + 2
	goto a
u:
	k = f + 3
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
v:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = m.G26
	aJ = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[122])))
	if S != aI {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if B&1 == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		h = c
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
	h = c
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, aT, b+64, int32(-2147483646), int32(0))
	a = m.M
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
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if d == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ac = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ad = m.Env.PyObject_VectorcallMethod(m, aV, b+64, int32(-2147483645), int32(0))
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto i
	}
	C = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		ag = C
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto i
	}
	ag = af
z:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if ad == 0 {
		goto b
	}
	j = ad
A:
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if p == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto j
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if q == 0 {
		l = j
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		l = j
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = j
	goto e
p:
	L = (2 - l2) & 3
	if L == 0 {
		A = l2
		goto B
	}
	y = l2
	z = b + 56 + l2<<2
	N = L
C:
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if aD == 0 {
		k = y
		goto a
	}
	O = y + 1
	P = N + -1
	if P != 0 {
		y = O
		z = z + 4
		N = P
		goto C
	}
	A = O
B:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = A
	g = b + 56 + A<<2
D:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		k = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto E
	}
	k = f + 1
	goto a
q:
	aB = m.G1
	K = 0
	aC = Fn2840(m, l3, E, b+64, b+56, l2, n, aB+16073, K)
	a = m.M
	if aC < K {
		goto c
	}
	goto p
k:
	if l2 != 2 {
		goto s
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < I {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	aw = m.G1
	H = 0
	ax = Fn2840(m, l3, E, b+64, b+56, l2, n, aw+16073, H)
	a = m.M
	if ax < H {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
r:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	goto l
E:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto t
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto u
	}
	Q = f + 4
	if Q != 2 {
		f = Q
		g = g + 16
		goto D
	}
	goto f
b:
	ak = m.G1
	Fn2755(m, ak+16059, 289, ak+1948)
	a = m.M
	j = 0
	goto A
J:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
g:
	if i == 0 {
		goto J
	}
	h = i
	goto m
w:
	aP = m.G27
	if S != aP {
		goto K
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aQ = m.Env.PyFloat_FromDouble(m, base.F64_mul(a0, float64(8)))
	a = m.M
	i = aQ
	goto g
x:
	if B&-8 != 8 {
		goto L
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if B&2 != 0 {
		goto M
	}
	W = V
N:
	aK = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(W)<<3)
	a = m.M
	i = aK
	goto g
L:
	aL = m.G26
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aO = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, T)
	a = m.M
	i = aO
	goto g
M:
	W = 0 - V
	goto N
K:
	aR = m.Env.PyNumber_Multiply(m, c, T)
	a = m.M
	i = aR
	goto g
}
func Fn2921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aD, b, J, p, K, x, L, y, N, z, O, aE, P, aF, A int32
	var Q, B, R, C, S, q, aG, aH, aI, aJ, T, aK, U, V, D, E int32
	var aL, F, G, i, j, aM, aN, aO, aP, W, c, l, k, e, X, Y int32
	var aQ, aR, d, Z, aa, ab, f, ac, ad, ae, af, ag, r, s, ah, ai int32
	var aj, ak, al, am, an, ao, ap, H, g, aq, ar, h, as, at, au, av int32
	var n, t, aS, aT, aU, u, aw, ax, v, ay, az, w, aA, aB, aC, o int32
	var aV, aW int64
	_, _ = aI, aU
	I = 0
	aD = m.G0
	b = aD - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	aV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == I {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto l
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 35377
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	aG = m.G13
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = m.Env.PyErr_Format(m, aH, q+88888, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aC = m.G1
	Fn2755(m, aC+35363, 500, aC+1948)
	a = m.M
	o = 0
e:
	m.G0 = b + 96
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 35377
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+88888, b+32)
	a = m.M
	goto c
y:
	n = j + 2
	goto b
z:
	n = j + 3
	goto b
A:
	n = l2 + E
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = Fn2882(m, l, k)
	a = m.M
	if e == 0 {
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X + 1
C:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, aR, b+64, int32(-2147483647), Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto o
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	ab = 0
	f = Fn2881(m, e, d, ab)
	a = m.M
	if f == ab {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto q
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto r
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ag = 0
	r = Fn2852(m, k, f, ag)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == ag {
		goto D
	}
	if 1073741823 < s {
		g = r
		goto g
	}
	ah = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		g = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = r
g:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		h = g
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		h = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = g
j:
	if k == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	if l == 0 {
		o = h
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		o = h
		goto e
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		o = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = h
	goto e
s:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto E
	}
	D = b + 80 + l2<<2
	E = 0
F:
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aL == 0 {
		goto A
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto F
	}
	G = l2 + F
E:
	if uint32(l2) < 3 {
		goto f
	}
	i = b + 80 + G<<2
	j = G
G:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if aM == 0 {
		n = j
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aN != 0 {
		goto H
	}
	n = j + 1
	goto b
v:
	aJ = m.G1
	T = 0
	aK = Fn2840(m, l3, K, b+64, b+80, l2, p, aJ+35377, T)
	a = m.M
	if aK < T {
		goto c
	}
	goto s
l:
	if l2 != 3 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto f
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aE = m.G1
	P = 0
	aF = Fn2840(m, l3, K, b+64, b+80, l2, p, aE+35377, P)
	a = m.M
	if aF < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto s
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
w:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
H:
	aO = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aO == 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aP == 0 {
		goto z
	}
	W = j + 4
	if W != 3 {
		i = i + 16
		j = W
		goto G
	}
	goto f
B:
	ap = m.G1
	Fn2755(m, ap+35363, 509, ap+1948)
	a = m.M
	H = 0
	if c == H {
		h = H
		goto j
	}
	g = H
	goto g
a:
	ao = m.G1
	Fn2755(m, ao+35363, 509, ao+1948)
	a = m.M
	g = 0
	goto g
t:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto a
D:
	if 1073741823 < s {
		goto a
	}
	am = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto a
	}
	an = f
	goto t
p:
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
	if d == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto a
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al == 0 {
		an = d
		goto t
	}
	goto a
	goto a
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, s, az, t, u, F, v, G, w, H, x, I, aA, aB, J int32
	var aC, K, aD, L, f, aE, y, aF, z, aG, i, N, A, B, O, C int32
	var P, D, Q, aH, R, aI, S, g, aJ, T, U, aK, aL, aM, d, e int32
	var c, V, h, aN, aO, j, W, X, Y, Z, aa, aP, aQ, ab, ac, ad int32
	var ae, af, k, ag, ah, ai, aj, ak, al, am, an, E, l, aR, aS, aT int32
	var n, ao, ap, o, aq, ar, p, as, at, q, au, av, aw, r int32
	var ax, aU, aV int64
	_, _, _ = aJ, aM, aT
	ay = m.G0
	b = ay - 112
	m.G0 = b
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	s = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = az
	aU = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aV
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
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
		goto o
	case 4:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 2830
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 18628
	aJ = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto w
	}
	T = g + 4318
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if l2 < 3 {
		goto y
	}
	U = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, g+88888, b)
	a = m.M
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ar
	if ar != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aw = m.G1
	Fn3185(m, aw+2737, 141, aw+1049)
	a = m.M
	r = 0
g:
	m.G0 = b + 112
	return r
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 2830
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 18628
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, l+88888, b+32)
	a = m.M
	goto c
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	h = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, aO, b+64, int32(-2147483646), int32(0))
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto p
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if j != 0 {
		goto B
	}
	ae = 155
C:
	af = m.G1
	Fn3185(m, af+2737, ae, af+1049)
	a = m.M
	k = 0
D:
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
	if e == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto j
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		r = k
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		r = k
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	r = k
	goto g
k:
	switch l2 + -3 {
	case 0:
		A = 0
		goto r
	case 1:
		goto E
	default:
		goto v
	}
l:
	aA = m.G1
	aB = Fn3225(m, l3, l1+l2<<2, b+64, b+96, l2, t, aA+2830)
	a = m.M
	if aB < 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		f = J
		goto F
	}
	aC = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < K {
		goto G
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = K + 1
G:
	L = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	f = L
F:
	if 2 < uint32(l2) {
		d = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aE != 0 {
		goto H
	}
	E = l2
	goto h
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	goto l
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	goto n
u:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	goto o
H:
	y = l2 + 1
	if y == 3 {
		d = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+96+y<<2)))
	if aF == 0 {
		E = y
		goto h
	}
	z = l2 + 2
	if z == 3 {
		d = f
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+96+z<<2)))
	if aG == 0 {
		E = z
		goto h
	}
	d = f
	goto a
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	if A != 0 {
		d = A
		goto a
	}
	aH = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < R {
		goto P
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = R + 1
P:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	d = S
	goto a
E:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	A = i
	goto r
w:
	T = g + 5029
	goto x
y:
	U = 3
	goto z
B:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto s
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ab = m.Env.PyObject_VectorcallMethod(m, aQ, b+64, int32(-2147483644), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if ab != 0 {
		k = ab
		goto D
	}
	ae = 156
	goto C
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, ay, b, az, w, x, E, aA, F, aB, h, p, aC, aD, aE, q int32
	var G, c, H, aF, y, aG, k, I, r, aH, aI, aJ, J, K, L, aK int32
	var aL, aM, N, d, aN, O, aO, P, aP, aQ, g, s, Q, R, t, S int32
	var T, U, aR, aS, V, W, X, Y, aT, z, aU, l, Z, aa, aV, aW int32
	var aX, ab, e, aY, ac, aZ, ad, a0, a1, f, u, ae, a2, a3, A, B int32
	var af, ag, ah, ai, n, aj, i, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, C, au, j, v, av, aw, ax, o int32
	var a4 int64
	_, _ = aE, aJ
	D = 0
	ay = m.G0
	b = ay - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	az = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a4
	if l3 == D {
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
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 9838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 89434
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, r+88888, b)
	a = m.M
b:
	ax = m.G1
	Fn3477(m, ax+9831, 277, ax+1979)
	a = m.M
	o = 0
c:
	m.G0 = b + 64
	return o
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		o = j
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		o = j
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		o = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = j
	goto c
a:
	au = m.G1
	Fn3477(m, au+9831, 278, au+1979)
	a = m.M
	j = 0
	goto d
e:
	aN = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[136])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if P == 0 {
		goto t
	}
	aP = m.T0[P].(func(*base.Module, int32, int32) int32)(m, d, O)
	a = m.M
	g = aP
u:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto v
	}
	if 1073741823 < s {
		goto k
	}
	Q = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	R = m.Env.PyObject_IsInstance(m, c, g)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if R == -1 {
		goto w
	}
	if 1073741823 < t {
		goto l
	}
	S = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	if S != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if R == 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
y:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, aS, b+56, int32(-2147483647), U)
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
	if V == 0 {
		goto a
	}
	j = V
	goto d
z:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto A
	}
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, L, aL)
	a = m.M
	if aM == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
A:
	N = Fn3501(m, y)
	a = m.M
	if N == 0 {
		goto a
	}
	d = N
	goto e
B:
	if h == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
f:
	H = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[134])))
	y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[135])))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aF, y, aG)
	a = m.M
	if k == 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		d = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = I + 1
	d = k
	goto e
i:
	if l2 != 1 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	c = q
	goto f
j:
	aA = m.G1
	F = 0
	aB = Fn3620(m, l3, l1+l2<<2, b+56, b+52, l2, w, aA+9838, F)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aB < F {
		goto B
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 9838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 89434
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, p+88888, b+32)
	a = m.M
	goto b
r:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < E {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	goto j
t:
	aQ = m.Env.PyObject_GetAttr(m, d, O)
	a = m.M
	g = aQ
	goto u
g:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto a
E:
	if 1073741823 < u {
		goto a
	}
	at = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto a
	}
	C = e
	goto g
w:
	if 1073741823 < t {
		goto a
	}
	as = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		C = g
		goto g
	}
	goto a
v:
	if 1073741823 < s {
		goto a
	}
	ar = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar == 0 {
		C = d
		goto g
	}
	goto a
x:
	Y = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[134])))
	z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[135])))
	aU = *(*int32)(unsafe.Add(a, uint32(z)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aT, z, aU)
	a = m.M
	if l == 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		e = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
	e = l
n:
	aY = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[137])))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ad == 0 {
		goto G
	}
	a0 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, e, ac)
	a = m.M
	f = a0
H:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto E
	}
	if 1073741823 < u {
		goto o
	}
	ae = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a3 = m.G28
	if a2 == a3 {
		goto I
	}
	n = f
	aj = b + 60
	i = 0
	ak = -2147483647
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	al = 0
	am = Fn3502(m, n, aj, ak, al)
	a = m.M
	if i == al {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto p
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if am == 0 {
		goto a
	}
	j = am
	goto d
F:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto K
	}
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_GivenExceptionMatches(m, aa, aW)
	a = m.M
	if aX == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ab = Fn3501(m, z)
	a = m.M
	if ab == 0 {
		goto a
	}
	e = ab
	goto n
G:
	a1 = m.Env.PyObject_GetAttr(m, e, ac)
	a = m.M
	f = a1
	goto H
I:
	A = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
L:
	ag = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ag + 1
M:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	n = A
	aj = b + 56
	i = B
	ak = 2
	goto J
}
func Fn4126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, b, aR, H, I, d, h, o, J, K, p, aS, aT, L, N, q int32
	var i, O, r, s, c, t, u, P, v, aU, Q, R, aV, aW, S, T int32
	var aX, w, x, y, U, z, V, e, aY, W, aZ, A, X, Y, Z, B int32
	var aa, a0, ab, ac, a1, ad, a2, ae, af, C, ag, ah, D, a3, f, a4 int32
	var ai, a5, E, aj, ak, al, F, am, a6, an, ao, a7, ap, a8, aq, ar int32
	var as, a9, ba, bb, G, at, j, bc, bd, be, bf, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, bg, bh, bi, bj, g, aE, aF, aG, k, aH, aI int32
	var aJ, aK, l, bk, bl, bm, n, aL, aM, aN, aO, aP int32
	var bn int64
	_, _, _ = bb, be, bm
	aQ = m.G0
	b = aQ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aR = m.G1
	H = 1
	if H < l2 {
		goto n
	}
	I = H
o:
	d = m.Env.PyTuple_FromArray(m, l1+4, I+-1)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bn
	if l3 == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	if l2 == 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < J {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = J + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
p:
	K = 1
	if l2 < K {
		goto r
	}
	p = K
s:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+87)))
	if aT&4 == 0 {
		goto t
	}
	L = 2
	N = l1 + l2<<(uint(L)%32)
	q = p << (uint(L) % 32)
	i = b + 88 + q
	O = i + 4
	r = 0
u:
	s = r << 2
	c = *(*int32)(unsafe.Add(a, uint32(l3+16+s)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == 0 {
		goto v
	}
	u = O
	P = t
	v = b + 80 + q
w:
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if aU == c {
		goto x
	}
	Q = 4
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if R != 0 {
		u = u + Q
		P = R
		v = v + Q
		goto w
	}
v:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = m.G10
	if aV != aW {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != -1 {
		w = t
		x = S
		goto z
	}
	T = m.Env.PyObject_Hash(m, c)
	a = m.M
	if T == -1 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	w = aX
	x = T
z:
	if w != 0 {
		goto A
	}
B:
	if l2 == 0 {
		goto c
	}
	ah = q
	D = b + 88
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	f = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x != a4 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ai != a5 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = 2
	ak = 7
	al = int32(uint32(E)>>(uint(aj)%32)) & ak
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if al != int32(uint32(F)>>(uint(aj)%32))&ak {
		goto d
	}
	if E&32 == 0 {
		goto D
	}
	if E&64 != 0 {
		goto E
	}
	am = 28
F:
	an = f + am
G:
	if F&32 == 0 {
		goto H
	}
	if F&64 != 0 {
		goto I
	}
	ao = 28
J:
	ap = c + ao
K:
	a8 = m.Env.Memcmp(m, an, ap, al*ai)
	a = m.M
	if a8 == 0 {
		goto L
	}
d:
	aq = ah + -4
	if aq != 0 {
		ah = aq
		D = D + 4
		goto C
	}
c:
	ar = r + 1
	if ar != h {
		r = ar
		goto u
	}
M:
	if 0 < l2 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	av = (1 - l2) & 7
	if av == 0 {
		aA = l2
		goto N
	}
	aw = av
	ax = l2
O:
	if au == 0 {
		goto k
	}
	ay = ax + 1
	az = aw + -1
	if az != 0 {
		aw = az
		ax = ay
		goto O
	}
	aA = ay
N:
	if uint32(l2+6) < 7 {
		goto e
	}
	aB = aA + -1
P:
	if au == 0 {
		goto k
	}
	aC = aB + 8
	if aC != 0 {
		aB = aC
		goto P
	}
e:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	bi = m.G59
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	g = Fn4088(m, bj, b+92, -2147483647)
	a = m.M
	if g == aD {
		goto f
	}
	Fn4129(m, g)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aG = m.G1
	Fn4086(m, aG+67610, 37, aG+1965)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if k == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	m.G0 = b + 96
	return 0
n:
	I = l2
	goto o
b:
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	aP = m.G1
	Fn4086(m, aP+67610, 36, aP+1965)
	a = m.M
	goto h
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aL {
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 89434
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, l+88888, b+32)
	a = m.M
	goto a
t:
	bf = Fn4128(m, l3, b+88, b+80, p, h)
	a = m.M
	if bf < 0 {
		goto a
	}
	goto M
j:
	if l2 < 1 {
		goto Q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = at + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto e
r:
	p = l2
	goto s
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as + 68419
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, as+89339, b+64)
	a = m.M
	goto a
m:
	C = *(*int32)(unsafe.Add(a, uint32(N+s)))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto c
y:
	af = Fn4127(m, c, b+88, i, b+84)
	a = m.M
	if af == 1 {
		goto m
	}
	if af != -1 {
		goto c
	}
	goto a
A:
	z = O
	V = w
T:
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x != aY {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W != aZ {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+16))
	X = 2
	Y = 7
	Z = int32(uint32(A)>>(uint(X)%32)) & Y
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z != int32(uint32(B)>>(uint(X)%32))&Y {
		goto i
	}
	if A&32 == 0 {
		goto U
	}
	if A&64 != 0 {
		goto V
	}
	aa = 28
W:
	ab = e + aa
X:
	if B&32 == 0 {
		goto Y
	}
	if B&64 != 0 {
		goto Z
	}
	ac = 28
aa:
	ad = c + ac
ab:
	a2 = m.Env.Memcmp(m, ab, ad, Z*W)
	a = m.M
	if a2 == 0 {
		goto m
	}
i:
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if ae == 0 {
		goto B
	}
	z = z + 4
	V = ae
	goto T
x:
	y = *(*int32)(unsafe.Add(a, uint32(N+s)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(v))) = y
	goto c
U:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ab = a0
	goto X
V:
	aa = 20
	goto W
Y:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ad = a1
	goto ab
Z:
	ac = 20
	goto aa
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	an = a6
	goto G
E:
	am = 20
	goto F
H:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = a7
	goto K
I:
	ao = 20
	goto J
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 89434
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, j+88888, b)
	a = m.M
	goto b
}
func Fn4269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aF, b, N, k, O, x, P, y, Q, z, R, aG, aH, A, S int32
	var B, T, C, U, l, aI, aJ, aK, aL, aM, V, W, D, E, aN, F int32
	var G, e, f, aO, aP, aQ, aR, X, Y, n, H, I, J, Z, aS, aa int32
	var ab, o, aT, aU, ac, ad, ae, af, c, K, ag, ah, ai, aj, aV, g int32
	var aW, aX, aY, aZ, a0, p, ak, al, h, am, an, ao, ap, aq, ar, d int32
	var q, as, at, r, au, av, s, aw, ax, i, t, a1, a2, a3, u, ay int32
	var az, v, aA, aB, w, aC, aD, aE, j int32
	var a4, a5 int64
	_, _, _ = aK, aT, a3
	L = 0
	aF = m.G0
	b = aF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == L {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 29155
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 18628
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, l+88888, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aE = m.G1
	Fn4151(m, aE+29097, 31, aE+1647)
	a = m.M
	j = 0
d:
	m.G0 = b + 96
	return j
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 29155
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, t+88888, b+32)
	a = m.M
	goto b
u:
	i = f + 2
	goto a
v:
	i = f + 3
	goto a
w:
	i = l2 + E
	goto a
e:
	Y = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[142])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[143])))
	if Z < 1 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aS != 68 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[143]))) = ab
	o = *(*int32)(unsafe.Add(a, uint32(aa+792116+ab<<2)+524))
	base.MemoryFill(m, o, int32(0), int32(68))
	aT = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
x:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
B:
	aV = m.G2
	g = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	p = Fn4271(m, aW, aV+2182, aX, c, aY, aZ, a0)
	a = m.M
	if p == 0 {
		h = c
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		d = p
		goto f
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al == 0 {
		aq = c
		ar = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		j = d
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		j = d
		goto d
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		j = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = d
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		G = l2
		goto C
	}
	D = b + 80 + l2<<2
	E = 0
D:
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if aN == 0 {
		goto w
	}
	F = E + 1
	if W^F != 3 {
		D = D + 4
		E = F
		goto D
	}
	G = l2 + F
C:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
E:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if aO == 0 {
		i = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aP != 0 {
		goto F
	}
	i = f + 1
	goto a
r:
	aL = m.G1
	aM = Fn4258(m, l3, O, b+64, b+80, l2, k, aL+29155)
	a = m.M
	if aM < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aG = m.G1
	aH = Fn4258(m, l3, O, b+64, b+80, l2, k, aG+29155)
	a = m.M
	if aH < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
F:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aQ == 0 {
		goto u
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aR == 0 {
		goto v
	}
	X = f + 4
	if X != 3 {
		e = e + 16
		f = X
		goto E
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	d = ar
	goto f
i:
	am = m.G1
	Fn4151(m, am+29097, 31, am+1647)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		d = 0
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	ap = 0
	if ao != 0 {
		d = ap
		goto f
	}
	aq = h
	ar = ap
	goto p
o:
	aU = *(*int32)(unsafe.Add(a, uint32(n)+152))
	ac = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if ac != 0 {
		c = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		h = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	h = af
	goto i
}
func Fn4446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[149])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G38
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 39158
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G39
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn4452(m, c)
	a = m.M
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
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn4441(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 39186
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G40
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+48549)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[149])))
	if al != bf {
		goto I
	}
	am = Fn4446(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G18
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G18
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn4442(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[150])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn4446(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[151])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn4416(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn4453(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn4441(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn4444(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42199)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+31874)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+81623, b)
	a = m.M
	y = n
	goto af
H:
	Fn4444(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aF, b, aG, D, E, O, F, aH, aI, j, u, aJ, aK, aL, v int32
	var P, d, aM, Q, aN, R, aO, w, aP, aQ, aR, S, T, aS, f, U int32
	var aT, V, aU, W, aV, aW, c, X, Y, Z, aa, ab, aX, aY, g, ac int32
	var ad, G, aZ, ae, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, x int32
	var e, bb, af, y, bc, bd, be, ag, h, ah, bf, bg, ai, bh, bi, H int32
	var aj, ak, al, am, z, an, ao, ap, aq, ar, as, I, A, J, K, at int32
	var au, p, q, r, av, aw, s, B, ax, L, k, l, ay, az, n, o int32
	var aA, aB, i, C, aC, aD, aE, t int32
	var bj int64
	_, _ = aL, aR
	N = 0
	aF = m.G0
	b = aF - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aG = m.G1
	bj = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bj
	if l3 == N {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 89434
	aP = m.G13
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = m.Env.PyErr_Format(m, aQ, w+88888, b)
	a = m.M
a:
	aE = m.G1
	Fn4649(m, aE+73083, 340, aE+1526)
	a = m.M
	t = 0
b:
	m.G0 = b + 80
	return t
j:
	if f != 0 {
		goto t
	}
	U = m.G1
	Fn4649(m, U+73083, 341, U+1526)
	a = m.M
	i = 0
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		t = i
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aC {
		t = i
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aD
	if aD != 0 {
		t = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = i
	goto b
u:
	aS = m.Env.PyObject_GetAttr(m, d, Q)
	a = m.M
	f = aS
	goto j
v:
	if j == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
e:
	aM = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[153])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aN)+72))
	if R == 0 {
		goto u
	}
	aO = m.T0[R].(func(*base.Module, int32, int32) int32)(m, d, Q)
	a = m.M
	f = aO
	goto j
h:
	if l2 != 1 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < P {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = P + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	d = v
	goto e
i:
	F = 0
	aH = m.G1
	aI = Fn4767(m, l3, l1+l2<<2, b+64, F, b+60, l2, D, aH+74669, F)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI < F {
		goto v
	}
	if l2 != 0 {
		d = j
		goto e
	}
	if j != 0 {
		d = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 74669
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 89434
	aJ = m.G13
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, u+88888, b+32)
	a = m.M
	goto a
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto i
t:
	aT = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[154])))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aU)+72))
	if W == 0 {
		goto y
	}
	aV = m.T0[W].(func(*base.Module, int32, int32) int32)(m, f, V)
	a = m.M
	c = aV
z:
	if c != 0 {
		goto A
	}
	X = 0
	I = X
	A = f
	J = X
	K = 341
B:
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if I == 0 {
		s = J
		B = K
		goto f
	}
	p = I
	q = J
	r = K
l:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		s = q
		B = r
		goto f
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		s = q
		B = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	s = q
	B = r
f:
	ax = m.G1
	Fn4649(m, ax+73083, B, ax+1526)
	a = m.M
	L = 0
	if c == L {
		n = s
		o = L
		goto g
	}
	k = s
	l = L
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		n = k
		o = l
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		n = k
		o = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = k
	o = l
g:
	if n == 0 {
		i = o
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		i = o
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		i = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	i = o
	goto c
y:
	aW = m.Env.PyObject_GetAttr(m, f, V)
	a = m.M
	c = aW
	goto z
A:
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
C:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g = m.Env.PyObject_VectorcallMethod(m, aY, b+64, int32(-2147483647), ab)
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
	if g != 0 {
		goto D
	}
	ar = 342
E:
	as = m.G1
	Fn4649(m, as+73083, ar, as+1526)
	a = m.M
	k = g
	l = 0
	goto d
D:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G10
	if G != aZ {
		goto F
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		e = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
	e = c
o:
	bb = m.G1
	af = 343
	y = m.Env.PyObject_Repr(m, g)
	a = m.M
	if y == 0 {
		p = e
		q = g
		r = af
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[156])))
	bd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	be = m.G10
	if bd == be {
		h = y
		goto G
	}
	ag = Fn4827(m, y, bc)
	a = m.M
	if ag == 0 {
		p = e
		q = g
		r = af
		goto l
	}
	h = ag
G:
	ah = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = 2
	aj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ak = 25
	al = 31
	am = 7
	z = Fn4774(m, b+64, 4, bh+bi+H, aj<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(aj)>>(uint(H)%32))&am|(ai<<(uint(ak)%32)>>(uint(al)%32)+int32(uint32(ai)>>(uint(H)%32))&am))
	a = m.M
	if z != 0 {
		goto H
	}
	I = e
	A = h
	J = g
	K = 343
	goto B
F:
	a0 = m.G26
	if G != a0 {
		goto I
	}
	a1 = m.G26
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
	a3 = m.T0[a2].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = a3
p:
	if x != 0 {
		e = x
		goto o
	}
	ar = 343
	goto E
I:
	a4 = m.G27
	if G == a4 {
		a5 = m.G27
		a6 = *(*int32)(unsafe.Add(a, uint32(a5)+44))
		a7 = m.T0[a6].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		x = a7
		goto p
	}
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[156])))
	ba = m.Env.PyObject_Format(m, c, a9)
	a = m.M
	x = ba
	goto p
H:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		k = g
		l = z
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		k = g
		l = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = g
	l = z
	goto d
}
func Fn4885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, aJ, c, j, aK, aL, B, aM, aN, aO, aP, C, s, aQ, D, aR int32
	var aS, d, o, aT, aU, aV, aW, E, F, G, H, aX, I, t, aY, J int32
	var aZ, a0, g, K, L, a1, a2, a3, p, N, u, O, P, Q, R, S int32
	var T, a4, v, a5, k, U, V, a6, a7, a8, W, X, Y, e, a9, Z int32
	var w, ba, aa, bb, bc, f, bd, ab, be, ac, bf, bg, h, ad, ae, bh int32
	var bi, x, y, af, ag, ah, ai, i, l, aj, ak, bj, al, n, am, an int32
	var ao, ap, aq, ar, as, at, au, av, z, aw, ax, q, ay, az, aA, aB int32
	var r, aC, aD, b, bk, aE, aF, aG, aH, bl, bm, aI int32
	A = 0
	aJ = m.G0
	c = aJ - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aK {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aI = A
	}
v:
	m.G0 = c + 16
	return aI
h:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = bm
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4662(m, l0)
	a = m.M
	goto h
b:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		goto c
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = aH + 1
	goto c
i:
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto b
a:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bk == 0 {
		goto c
	}
	aE = m.G1
	Fn4831(m)
	a = m.M
	Fn4649(m, aE+37643, b, aE+1526)
	a = m.M
	goto c
d:
	a9 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[162])))
	w = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if aa == 0 {
		goto w
	}
	bb = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, w, Z)
	a = m.M
	f = bb
x:
	if f == 0 {
		goto j
	}
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[163])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ac == 0 {
		goto y
	}
	bf = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, f, ab)
	a = m.M
	h = bf
z:
	if h == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G28
	if bh == bi {
		goto A
	}
	i = 0
	l = e
	aj = c + 4
	ak = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bj
	al = 0
	n = Fn4644(m, l, aj, ak, al)
	a = m.M
	if i == al {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ao {
		goto l
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto m
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	as = 494
	if n == 0 {
		b = as
		goto a
	}
	at = Fn4880(m, l0, n, c+12)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if at == 1 {
		goto C
	}
	if at != 0 {
		b = as
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ax
	if ax == 0 {
		aF = z
		goto i
	}
	goto b
D:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		b = o
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		b = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = o
	goto a
u:
	if l2 != 0 {
		goto b
	}
	b = 494
	goto a
t:
	aL = m.G5
	if l2 == aL {
		goto E
	}
	B = 490
	if l2 == 0 {
		b = B
		goto a
	}
	aM = m.G1
	aN = m.G13
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	m.Env.PyErr_SetString(m, aO, aM+48817)
	a = m.M
	b = B
	goto a
E:
	aP = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[159])))
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aQ)+72))
	if D == 0 {
		goto F
	}
	aR = m.T0[D].(func(*base.Module, int32, int32) int32)(m, s, C)
	a = m.M
	d = aR
G:
	o = 491
	if d == 0 {
		b = o
		goto a
	}
	aT = m.G11
	if d == aT {
		goto o
	}
	aU = m.G12
	if d == aU {
		goto o
	}
	aV = m.G5
	if d != aV {
		goto H
	}
o:
	aW = m.G11
	F = base.B2i32(d == aW)
I:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto p
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if F == 0 {
		goto J
	}
	aX = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[162])))
	t = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aY)+72))
	if J == 0 {
		goto K
	}
	aZ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, t, I)
	a = m.M
	g = aZ
L:
	K = 492
	if g == 0 {
		b = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	p = m.Env.PyObject_VectorcallMethod(m, a3, c, int32(-2147483646), int32(0))
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < N {
		goto f
	}
	u = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		P = u
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O
N:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if p == 0 {
		b = K
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto b
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = S
	if S != 0 {
		goto b
	}
	aF = p
	goto i
F:
	aS = m.Env.PyObject_GetAttr(m, s, C)
	a = m.M
	d = aS
	goto G
H:
	E = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if E < 0 {
		goto D
	}
	F = E
	goto I
J:
	T = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[160])))
	v = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[161])))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a4, v, a5)
	a = m.M
	if k == 0 {
		goto O
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		e = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
	e = k
	goto d
K:
	a0 = m.Env.PyObject_GetAttr(m, t, I)
	a = m.M
	g = a0
	goto L
O:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto q
	}
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, V, a7)
	a = m.M
	if a8 != 0 {
		goto P
	}
	b = 494
	goto a
q:
	W = Fn4652(m, v)
	a = m.M
	if W != 0 {
		e = W
		goto d
	}
	b = 494
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
w:
	bc = m.Env.PyObject_GetAttr(m, w, Z)
	a = m.M
	f = bc
	goto x
j:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	r = 494
	if f == 0 {
		b = r
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		b = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = r
	goto a
y:
	bg = m.Env.PyObject_GetAttr(m, f, ab)
	a = m.M
	h = bg
	goto z
A:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < af {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = af + 1
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
R:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	i = y
	l = x
	aj = c
	ak = 3
	goto B
C:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn4887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, aK, c, r, aL, aM, B, aN, aO, aP, aQ, C, s, aR, D, aS int32
	var aT, d, n, aU, aV, aW, aX, E, F, G, H, aY, I, t, aZ, J int32
	var a0, a1, g, K, L, N, a2, a3, o, O, u, P, Q, R, S, T int32
	var U, a4, v, a5, j, V, W, a6, a7, a8, X, Y, Z, e, a9, aa int32
	var w, ba, ab, bb, bc, f, bd, ac, be, ad, bf, bg, h, ae, af, bh int32
	var bi, x, y, ag, ah, ai, aj, i, k, ak, al, am, l, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, z, ax, ay, p, az, aA, aB, aC, q int32
	var aD, aE, b, bj, aF, aG, aH, aI, bk, bl, aJ int32
	A = 0
	aK = m.G0
	c = aK - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto t
	case 1:
		goto u
	default:
		aJ = A
	}
v:
	m.G0 = c + 16
	return aJ
h:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = bl
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4662(m, l0)
	a = m.M
	goto h
b:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		goto c
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aI + 1
	goto c
i:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto b
a:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bj == 0 {
		goto c
	}
	aF = m.G1
	Fn4831(m)
	a = m.M
	Fn4649(m, aF+46041, b, aF+1526)
	a = m.M
	goto c
d:
	a9 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[162])))
	w = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if ab == 0 {
		goto w
	}
	bb = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, w, aa)
	a = m.M
	f = bb
x:
	if f == 0 {
		goto j
	}
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[164])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ad == 0 {
		goto y
	}
	bf = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	h = bf
z:
	if h == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto k
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bi = m.G28
	if bh == bi {
		goto A
	}
	i = 0
	k = e
	ak = c + 8
	al = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	am = 0
	l = Fn4644(m, k, ak, al, am)
	a = m.M
	if i == am {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto e
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto m
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	at = 500
	if l == 0 {
		b = at
		goto a
	}
	au = Fn4880(m, l0, l, c+12)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if au == 1 {
		goto C
	}
	if au != 0 {
		b = at
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ax {
		goto b
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ay
	if ay == 0 {
		aG = z
		goto i
	}
	goto b
D:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		b = n
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = n
	goto a
u:
	if l2 != 0 {
		goto b
	}
	b = 500
	goto a
t:
	aM = m.G5
	if l2 == aM {
		goto E
	}
	B = 496
	if l2 == 0 {
		b = B
		goto a
	}
	aN = m.G1
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+48817)
	a = m.M
	b = B
	goto a
E:
	aQ = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[159])))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if D == 0 {
		goto F
	}
	aS = m.T0[D].(func(*base.Module, int32, int32) int32)(m, s, C)
	a = m.M
	d = aS
G:
	n = 497
	if d == 0 {
		b = n
		goto a
	}
	aU = m.G11
	if d == aU {
		goto o
	}
	aV = m.G12
	if d == aV {
		goto o
	}
	aW = m.G5
	if d != aW {
		goto H
	}
o:
	aX = m.G11
	F = base.B2i32(d == aX)
I:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto p
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if F == 0 {
		goto J
	}
	aY = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[162])))
	t = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if J == 0 {
		goto K
	}
	a0 = m.T0[J].(func(*base.Module, int32, int32) int32)(m, t, I)
	a = m.M
	g = a0
L:
	K = 498
	if g == 0 {
		b = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
M:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	o = m.Env.PyObject_VectorcallMethod(m, a3, c+4, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	u = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		Q = u
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto f
	}
	Q = P
N:
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if o == 0 {
		b = K
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	if T != 0 {
		goto b
	}
	aG = o
	goto i
F:
	aT = m.Env.PyObject_GetAttr(m, s, C)
	a = m.M
	d = aT
	goto G
H:
	E = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if E < 0 {
		goto D
	}
	F = E
	goto I
J:
	U = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[160])))
	v = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, a4, v, a5)
	a = m.M
	if j == 0 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		e = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	e = j
	goto d
K:
	a1 = m.Env.PyObject_GetAttr(m, t, I)
	a = m.M
	g = a1
	goto L
O:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto q
	}
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, W, a7)
	a = m.M
	if a8 != 0 {
		goto P
	}
	b = 500
	goto a
q:
	X = Fn4652(m, v)
	a = m.M
	if X != 0 {
		e = X
		goto d
	}
	b = 500
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
w:
	bc = m.Env.PyObject_GetAttr(m, w, aa)
	a = m.M
	f = bc
	goto x
j:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	q = 500
	if f == 0 {
		b = q
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		b = q
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		b = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = q
	goto a
y:
	bg = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	h = bg
	goto z
A:
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	i = y
	k = x
	ak = c + 4
	al = 2
	goto B
C:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto h
}
func Fn4913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, b, H, az, l, I, w, J, x, K, y, aA, aB, z, L, A int32
	var N, n, aC, aD, aE, B, aF, aG, O, C, D, P, aH, Q, R, E int32
	var f, g, aI, aJ, aK, aL, S, e, T, o, U, aM, aN, d, V, W int32
	var aO, aP, aQ, X, Y, Z, aR, p, F, aa, c, aS, G, ab, aT, aU int32
	var aV, aW, h, ac, ad, aX, aY, aZ, ae, af, ag, ah, ai, aj, ak, q int32
	var al, am, an, ao, i, r, ap, aq, s, ar, as, j, t, a0, a1, a2 int32
	var u, at, au, v, av, aw, ax, k int32
	var a3 int64
	_, _ = aE, a2
	ay = m.G0
	b = ay - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	a3 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a3
	if l3 == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto c
	}
	if l == 0 {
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
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 28357
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, n+88888, b)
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
	Fn4649(m, ax+28317, 681, ax+1526)
	a = m.M
	k = 0
e:
	m.G0 = b + 80
	return k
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
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 28357
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+88888, b+32)
	a = m.M
	goto c
w:
	j = f + 2
	goto a
x:
	j = f + 3
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = T + 1
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	d = m.Env.PyObject_VectorcallMethod(m, aN, b+56, int32(-2147483646), int32(0))
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto l
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if d == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = m.G20
	if aO != aP {
		goto m
	}
	aQ = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, d)
	a = m.M
	if aQ == 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if X <= 1073741823 {
		goto z
	}
	c = d
h:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS <= G {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aT+G<<2))) = o
C:
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[169])))
	h = m.Env.PyUnicode_Join(m, aW, c)
	a = m.M
	if h == 0 {
		goto n
	}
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
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[167])))
	aZ = m.Env.PyObject_SetItem(m, e, aY, h)
	a = m.M
	if 0 <= aZ {
		goto D
	}
	q = h
E:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto b
	}
	an = q
F:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b:
	ao = m.G1
	Fn4649(m, ao+28317, 682, ao+1526)
	a = m.M
	i = 0
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		k = i
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		k = i
		goto e
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		k = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = i
	goto e
q:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto G
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
H:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto H
	}
	E = Q
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = E
	g = b + 72 + E<<2
I:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if aI == 0 {
		j = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aJ != 0 {
		goto J
	}
	j = f + 1
	goto a
t:
	B = 0
	aF = m.G1
	aG = Fn4767(m, l3, I, b+56, B, b+72, l2, l, aF+28357, B)
	a = m.M
	if aG < B {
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
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto f
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aA = m.G1
	aB = Fn4767(m, l3, I, b+56, y, b+72, l2, l, aA+28357, y)
	a = m.M
	if aB < y {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
J:
	aK = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aK == 0 {
		goto w
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aL == 0 {
		goto x
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto I
	}
	goto f
r:
	if 1073741823 < F {
		c = p
		goto h
	}
	aa = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		c = p
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = p
	goto h
m:
	Z = m.Env.PySequence_List(m, d)
	a = m.M
	if Z != 0 {
		goto O
	}
	q = d
	goto E
z:
	Y = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	p = d
	F = Y
	goto r
O:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	p = Z
	F = aR
	goto r
n:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto b
	}
	an = c
	goto F
A:
	aU = m.Env.PyList_Append(m, c, o)
	a = m.M
	if aU < 0 {
		goto n
	}
	goto C
D:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		i = ag
		goto p
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	i = ai
	goto p
}
func Fn4914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, E, aE, u, v, F, w, G, x, aF, aG, H, aH, I, aI int32
	var J, y, aJ, j, aK, aL, aM, k, K, L, l, N, z, A, O, aN int32
	var P, aO, Q, d, aP, R, aQ, aR, n, f, aS, S, T, U, aT, aU int32
	var aV, o, V, W, X, aW, Y, aX, Z, aY, g, e, aZ, a0, a1, aa int32
	var ab, ac, p, B, a2, a3, a4, ad, ae, a5, a6, c, af, ag, ah, ai int32
	var aj, a7, a8, q, ak, C, al, am, an, ao, ap, aq, ar, as, at, D int32
	var au, av, aw, r, h, ax, ay, s, az, aA, t, aB, aC, i int32
	var a9 int64
	_, _, _ = aM, aS, aV
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE
	a9 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 68419
	aS = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	S = f + 4318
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
	U = f + 18628
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, f+88888, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn4649(m, X+66631, 694, X+1526)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
l:
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if s == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if t == 0 {
		i = h
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		i = h
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		i = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = h
	goto b
n:
	aw = m.G1
	Fn4649(m, aw+66631, av, aw+1526)
	a = m.M
	r = au
	h = 0
	goto l
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	aZ = m.G1
	a0 = m.G6
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.Env.PyErr_SetString(m, a1, aZ+36336)
	a = m.M
	D = 697
o:
	au = g
	av = D
	goto n
C:
	aW = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Y {
		g = n
		goto c
	}
	aX = m.G5
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Z
	if Z != 0 {
		g = n
		goto c
	}
	aY = m.G5
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	g = n
	goto c
d:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = R + 1
D:
	aQ = m.G5
	if d != aQ {
		g = d
		goto c
	}
	aR = m.G5
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto C
	}
	au = aR
	av = 696
	goto n
i:
	switch l2 + -1 {
	case 0:
		z = 0
		goto p
	case 1:
		goto E
	default:
		goto u
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	x = 0
	aF = m.G1
	aG = Fn4767(m, l3, l1+l2<<2, b+64, x, b+56, l2, u, aF+68419, x)
	a = m.M
	if aG < x {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H != 0 {
		y = H
		goto F
	}
	aH = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < I {
		goto G
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = I + 1
G:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	y = J
F:
	if l2 != 0 {
		d = y
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aJ != 0 {
		d = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 89434
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, j+88888, b+32)
	a = m.M
	goto e
k:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	goto j
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < F {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = F + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto k
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	if z != 0 {
		d = z
		goto d
	}
	aN = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < P {
		goto K
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = P + 1
K:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	d = Q
	goto d
E:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	z = l
	goto p
v:
	S = f + 5029
	goto w
x:
	T = 1
	goto y
z:
	U = f + 89434
	goto A
B:
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = b + 68
	ac = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[172])))
	B = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[173])))
	if B != a2 {
		goto N
	}
	ad = 24
O:
	ae = *(*int32)(unsafe.Add(a, uint32(p+ad)))
	if ae == 0 {
		goto q
	}
	a5 = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, ab, -2147483646, 0)
	a = m.M
	c = a5
P:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto r
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	ah = 697
	if c == 0 {
		D = ah
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	q = m.Env.PyObject_VectorcallMethod(m, a8, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto h
	}
	C = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		am = C
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto h
	}
	am = al
R:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if q == 0 {
		D = ah
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		at = aq
		goto S
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	at = as
S:
	r = g
	h = at
	goto l
q:
	a6 = m.Env.PyObject_VectorcallDict(m, p, ab, int32(-2147483646), int32(0))
	a = m.M
	c = a6
	goto P
N:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if a3&8 == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+28))
	ad = a4
	goto O
}
func Fn5446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[176])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G38
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 39158
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G39
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn5452(m, c)
	a = m.M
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
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn5440(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 39186
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G40
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+48549)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[176])))
	if al != bf {
		goto I
	}
	am = Fn5446(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G18
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G18
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn5441(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[177])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn5446(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[178])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn5420(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn5453(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn5440(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn5444(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42199)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+31874)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+81623, b)
	a = m.M
	y = n
	goto af
H:
	Fn5444(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn5831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, az, b, J, n, K, x, L, y, N, z, O, aA, aB, A, P int32
	var B, Q, C, R, o, aC, aD, aE, aF, aG, S, T, D, E, aH, F int32
	var G, e, f, aI, aJ, aK, aL, U, V, g, p, aM, aN, aO, W, aP int32
	var X, aQ, aR, c, Y, aS, Z, aa, aT, aU, ab, aV, aW, aX, aY, ac int32
	var aZ, ad, a0, a1, d, ae, a2, af, ag, ah, ai, aj, ak, H, a3, a4 int32
	var h, i, al, j, q, am, an, r, ao, ap, s, aq, ar, k, t, a5 int32
	var a6, a7, u, as, at, v, au, av, w, aw, ax, ay, l int32
	var a8, a9 int64
	_, _ = aE, a7
	I = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	a8 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a9
	if l3 == I {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto l
	}
	K = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 27997
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aC = m.G13
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = m.Env.PyErr_Format(m, aD, o+88888, b)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto h
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	ay = m.G1
	Fn5721(m, ay+27945, 36, ay+1313)
	a = m.M
	l = 0
f:
	m.G0 = b + 96
	return l
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 27997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, t+88888, b+32)
	a = m.M
	goto d
u:
	k = f + 2
	goto a
v:
	k = f + 3
	goto a
w:
	k = l2 + E
	goto a
g:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+87)))
	if aN&1 == 0 {
		goto x
	}
	aO = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[181])))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if X == 0 {
		goto y
	}
	aQ = m.T0[X].(func(*base.Module, int32, int32) int32)(m, g, W)
	a = m.M
	c = aQ
z:
	Y = 42
	if c != 0 {
		goto A
	}
	h = 0
	i = Y
b:
	Fn5707(m, h)
	a = m.M
	al = m.G1
	Fn5721(m, al+27945, i, al+1313)
	a = m.M
	j = 0
o:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		l = j
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		l = j
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		l = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = j
	goto f
p:
	S = 3
	T = l2 & S
	if T == S {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	if aH == 0 {
		goto w
	}
	F = E + 1
	if T^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto g
	}
	e = b + 80 + G<<2
	f = G
D:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if aI == 0 {
		k = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aJ != 0 {
		goto E
	}
	k = f + 1
	goto a
r:
	aF = m.G1
	aG = Fn5822(m, l3, K, b+64, b+80, l2, n, aF+27997)
	a = m.M
	if aG < 0 {
		goto d
	}
	goto p
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto g
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aA = m.G1
	aB = Fn5822(m, l3, K, b+64, b+80, l2, n, aA+27997)
	a = m.M
	if aB < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto p
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aK = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aK == 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aL == 0 {
		goto v
	}
	U = f + 4
	if U != 3 {
		e = e + 16
		f = U
		goto D
	}
	goto g
L:
	H = 0
	a3 = m.G50
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Fn5753(m, a4, H, H)
	a = m.M
	h = H
	i = ab
	goto b
c:
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		j = ai
		goto o
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	j = ak
	goto o
q:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
x:
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[182])))
	if aU == 0 {
		goto M
	}
	ab = 44
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyObject_IsSubclass(m, p, aW)
	a = m.M
	switch aX + 1 {
	case 0:
		h = 0
		i = ab
		goto b
	case 1:
		goto L
	default:
	}
M:
	aY = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[183])))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if ad == 0 {
		goto N
	}
	a0 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	d = a0
O:
	ae = 45
	if d != 0 {
		goto P
	}
	h = 0
	i = ae
	goto b
y:
	aR = m.Env.PyObject_GetAttr(m, g, W)
	a = m.M
	c = aR
	goto z
A:
	aS = m.Env.PyObject_SetItem(m, c, p, V)
	a = m.M
	if aS < 0 {
		h = c
		i = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa == 0 {
		ah = c
		goto q
	}
	goto c
N:
	a1 = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	d = a1
	goto O
P:
	a2 = m.Env.PyObject_SetItem(m, d, p, V)
	a = m.M
	if a2 < 0 {
		h = d
		i = ae
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto c
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto c
	}
	ah = d
	goto q
}
func Fn5841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, l, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, n, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, o, H, I, J, Y, aR, Z int32
	var aa, g, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, h, aV, aW int32
	var aX, aY, aZ, p, ai, aj, i, ak, al, am, an, ao, ap, d, q, aq int32
	var ar, r, as, at, s, au, av, j, t, a0, a1, a2, u, aw, ax, v int32
	var ay, az, w, aA, aB, aC, k int32
	var a3, a4, aD int64
	_, _, _ = aJ, aS, a2
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == K {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	N = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 31811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+88888, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aC = m.G1
	Fn5721(m, aC+31759, 65, aC+1313)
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
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 31811
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+88888, b+32)
	a = m.M
	goto b
u:
	j = f + 2
	goto a
v:
	j = f + 3
	goto a
w:
	j = l2 + E
	goto a
e:
	X = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[186])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[187])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 20 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[187]))) = aa
	g = *(*int32)(unsafe.Add(a, uint32(Z+803012+aa<<2)+600))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(g))) = aD
	aS = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	p = Fn5834(m, aV, aU+3077, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = p
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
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
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		k = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		j = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	j = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn5822(m, l3, N, b+64, b+80, l2, l, aK+31811)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn5822(m, l3, N, b+64, b+80, l2, l, aF+31811)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto f
i:
	ak = m.G1
	Fn5721(m, ak+31759, 65, ak+1313)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto f
	}
	ao = i
	ap = an
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto i
}
func Fn5843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, aE, b, L, l, N, x, O, y, P, z, Q, aF, aG, A, R int32
	var B, S, C, T, n, aH, aI, aJ, aK, aL, U, V, D, E, aM, F int32
	var G, e, f, aN, aO, aP, aQ, W, X, o, H, I, J, Y, aR, Z int32
	var aa, g, aS, aT, ab, ac, ad, ae, c, af, ag, ah, aU, h, aV, aW int32
	var aX, aY, aZ, p, ai, aj, i, ak, al, am, an, ao, ap, d, q, aq int32
	var ar, r, as, at, s, au, av, j, t, a0, a1, a2, u, aw, ax, v int32
	var ay, az, w, aA, aB, aC, k int32
	var a3, a4, aD int64
	_, _, _ = aJ, aS, a2
	K = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == K {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	N = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 31671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, n+88888, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto g
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	aC = m.G1
	Fn5721(m, aC+31619, 71, aC+1313)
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
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 31671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, t+88888, b+32)
	a = m.M
	goto b
u:
	j = f + 2
	goto a
v:
	j = f + 3
	goto a
w:
	j = l2 + E
	goto a
e:
	X = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[195])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[196])))
	if Y < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aR != 20 {
		goto o
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[196]))) = aa
	g = *(*int32)(unsafe.Add(a, uint32(Z+803012+aa<<2)+636))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(g))) = aD
	aS = m.Env.PyObject_Init(m, g, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
A:
	aU = m.G2
	h = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[197])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	p = Fn5834(m, aV, aU+3078, aW, c, aX, aY, aZ)
	a = m.M
	if p == 0 {
		i = c
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		d = p
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj == 0 {
		ao = c
		ap = p
		goto p
	}
	d = p
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = at
	if at != 0 {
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
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		k = d
		goto d
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = av
	if av != 0 {
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = d
	goto d
q:
	U = 3
	V = l2 & U
	if V == U {
		G = l2
		goto B
	}
	D = b + 80 + l2<<2
	E = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if aM == 0 {
		goto w
	}
	F = E + 1
	if V^F != 3 {
		D = D + 4
		E = F
		goto C
	}
	G = l2 + F
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + G<<2
	f = G
D:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN == 0 {
		j = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aO != 0 {
		goto E
	}
	j = f + 1
	goto a
r:
	aK = m.G1
	aL = Fn5822(m, l3, N, b+64, b+80, l2, l, aK+31671)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto e
m:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	aF = m.G1
	aG = Fn5822(m, l3, N, b+64, b+80, l2, l, aF+31671)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	goto m
s:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aQ == 0 {
		goto v
	}
	W = f + 4
	if W != 3 {
		e = e + 16
		f = W
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	d = ap
	goto f
i:
	ak = m.G1
	Fn5721(m, ak+31619, 71, ak+1313)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < al {
		d = 0
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	an = 0
	if am != 0 {
		d = an
		goto f
	}
	ao = i
	ap = an
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ab = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ab != 0 {
		c = ab
		goto x
	}
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ac
		goto i
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ae
	goto i
}
func Fn6090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, aT, aU, P, aV, aW, aX, aY, Q, c, R, aZ, d, a0, a1 int32
	var a2, a3, S, a4, T, z, U, A, B, V, W, C, X, a5, i, Y int32
	var D, E, Z, a6, aa, F, f, a7, a8, a9, r, G, ab, H, ac, ba int32
	var ad, I, ae, bb, af, j, J, bc, K, bd, ag, ah, ai, s, aj, ak int32
	var be, al, bf, am, bg, bh, bi, an, bj, bk, bl, k, ao, ap, bm, aq int32
	var ar, t, as, at, g, au, av, bn, L, u, aw, ax, bo, bp, l, ay int32
	var az, aA, aB, aC, aD, bq, aE, br, bs, bt, bu, bv, v, bw, N, aF int32
	var aG, bx, by, bz, bA, w, aH, aI, bB, bC, bD, bE, aJ, aK, bF, O int32
	var h, n, aL, aM, aN, bG, bH, bI, bJ, bK, bL, bM, bN, o, p, x int32
	var bO, y, aO, aP, q, aQ, aR, e int32
	_, _, _, _ = bl, bp, bK, bO
	aS = m.G0
	b = aS - 64
	m.G0 = b
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aU)
	if aT == 0 {
		goto y
	}
	P = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[200])))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = m.G38
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aW == aV {
		goto z
	}
	Q = 39158
A:
	m.Env.PyErr_SetString(m, aY, P+Q)
	a = m.M
	e = 0
b:
	m.G0 = b + 64
	return e
y:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
B:
	aZ = m.G39
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if l1 == d {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+84))
	if -1 < a1 {
		goto h
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if a2&64 == 0 {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(a3)+84))
	if -1 < S {
		goto o
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if a4&64 == 0 {
		goto o
	}
	T = 1
	if l1 == d {
		i = T
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if z == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= U {
		goto E
	}
	Y = 0
F:
	K = Y
p:
	if K == 0 {
		goto G
	}
C:
	bd = Fn6097(m, c)
	a = m.M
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
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == ai {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	if 0 <= bd {
		goto g
	}
a:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	aQ = Fn6084(m, l0, q, b+32, q)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q)
	aR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 1 {
		goto H
	}
	e = aR
	goto b
z:
	Q = 39186
	goto A
g:
	bq = m.G5
	if l3 == bq {
		v = 0
		goto j
	}
	aE = 0
	if l3 == aE {
		v = aE
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bs = m.G40
	if br == bs {
		v = l3
		goto j
	}
	bt = m.G1
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	m.Env.PyErr_SetString(m, bv, bt+48549)
	a = m.M
	goto a
G:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[200])))
	if al != bf {
		goto I
	}
	am = Fn6090(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	g = am
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if g == 0 {
		goto J
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bn)
	e = g
	goto b
h:
	bc = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	K = bc
	goto p
o:
	if S&67108864 == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= D {
		goto K
	}
	J = 0
s:
	K = J
	goto p
c:
	Y = i
	goto F
D:
	C = l1
L:
	if C == 0 {
		goto M
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+128))
	if X != d {
		C = X
		goto L
	}
	i = T
	goto c
E:
	A = z + 16
	B = U + -1
N:
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = base.B2i32(V == d)
	if V == d {
		i = W
		goto c
	}
	if B != 0 {
		A = A + 4
		B = B + -1
		goto N
	}
	i = W
	goto c
M:
	a5 = m.G18
	i = base.B2i32(d == a5)
	goto c
K:
	E = d + 16
	Z = D
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if l1 == a6 {
		goto P
	}
	aa = Z + -1
	if aa != 0 {
		E = E + 4
		Z = aa
		goto O
	}
	F = 0
Q:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+F<<2)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+84))
	if -1 < a8 {
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if a9&64 == 0 {
		goto d
	}
	r = 1
	if l1 == f {
		j = r
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if G == 0 {
		goto R
	}
	ab = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ab < 1 {
		goto d
	}
	H = G + 16
	ac = ab
S:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if ba == f {
		j = r
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	H = H + 4
	ac = ad
	goto S
P:
	J = 1
	goto s
e:
	J = j
	goto s
T:
	j = 0
	goto e
d:
	af = F + 1
	if af != D {
		F = af
		goto Q
	}
	goto T
R:
	I = l1
U:
	if I == 0 {
		goto V
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I)+128))
	if ae != f {
		I = ae
		goto U
	}
	j = r
	goto e
V:
	bb = m.G18
	if f == bb {
		j = r
		goto e
	}
	goto d
W:
	Fn6085(m, l0)
	a = m.M
	goto g
I:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[201])))
	if al == bh {
		bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
		an = Fn6090(m, bi, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
		g = an
		goto f
	}
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[202])))
	bl = m.Env.PyObject_GetOptionalAttr(m, c, bk, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k != 0 {
		goto X
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto W
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	e = aq
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	if l2 != 0 {
		goto Y
	}
	ar = 1
Z:
	t = Fn6093(m, k, b+32|4, ar+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		g = t
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		g = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = t
	goto f
Y:
	ar = 2
	goto Z
J:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u == L {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	bo = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = Fn6098(m, bo, b+32)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ay = 0
	az = Fn6084(m, l0, l, b+60, ay)
	a = m.M
	if l == ay {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az == 1 {
		e = aD
		goto b
	}
	Fn6088(m, az, aD, 0)
	a = m.M
	e = aC
	goto b
j:
	bw = m.G5
	if l2 == bw {
		goto aa
	}
	N = l2
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if aG&1073741824 == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	o = l1
	p = 0
	x = aF
m:
	m.Env.PyErr_SetObject(m, x, o)
	a = m.M
	if v == 0 {
		goto ae
	}
	bO = m.Env.PyException_SetTraceback(m, o, v)
	a = m.M
ae:
	if p == 0 {
		goto a
	}
	y = p
af:
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto a
aa:
	N = 0
	goto ab
ac:
	if -1 < aG {
		goto u
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if bA&64 == 0 {
		goto u
	}
	if N == 0 {
		goto ag
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aH&1073741824 == 0 {
		aJ = aH
		goto v
	}
	aI = 0
	if w != l1 {
		goto ah
	}
	o = l2
	p = aI
	x = l1
	goto m
ad:
	bx = m.G1
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+42199)
	a = m.M
	goto a
u:
	bL = m.G1
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	m.Env.PyErr_SetString(m, bN, bL+31874)
	a = m.M
	goto a
n:
	n = m.Env.PyObject_Call(m, l1, h, int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if n == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+87)))
	if bG&64 == 0 {
		goto ai
	}
	o = n
	p = n
	x = l1
	goto m
x:
	if O == 0 {
		goto a
	}
	h = O
	goto n
v:
	if aJ&67108864 == 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < aK {
		h = l2
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = aK + 1
	h = l2
	goto n
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+84))
	aJ = bE
	goto v
ag:
	bC = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	O = bC
	goto x
ah:
	bB = m.Env.PyObject_IsSubclass(m, w, l1)
	a = m.M
	switch bB + 1 {
	case 0:
		goto a
	case 1:
		goto ak
	default:
		o = l2
		p = aI
		x = w
		goto m
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	bF = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	O = bF
	goto x
ai:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN
	bH = m.G1
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, bH+81623, b)
	a = m.M
	y = n
	goto af
H:
	Fn6088(m, aQ, aR, 0)
	a = m.M
	e = q
	goto b
}
func Fn6807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aE, b, N, n, O, y, P, z, Q, A, R, aF, aG, B, S int32
	var C, T, D, U, o, aH, aI, aJ, aK, aL, V, W, E, F, aM, G int32
	var H, f, g, aN, aO, aP, aQ, X, Y, p, I, J, K, Z, aR, aa int32
	var ab, c, aS, aT, ac, ad, ae, af, d, ag, ah, ai, aU, i, aV, aW int32
	var aX, aY, aZ, q, aj, ak, j, al, am, an, ao, ap, aq, e, r, ar int32
	var as, s, at, au, t, av, aw, k, u, a0, a1, a2, v, ax, ay, w int32
	var az, aA, x, aB, aC, aD, l int32
	var a3, a4, h int64
	_, _, _ = aJ, aS, a2
	L = 0
	aE = m.G0
	b = aE - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	a3 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a4
	if l3 == L {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto l
	}
	O = l1 + l2<<2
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 46287
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 18628
	aH = m.G13
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, o+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto g
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aD = m.G1
	Fn6677(m, aD+46253, 115, aD+1615)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto c
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 46287
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	a0 = m.G13
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, u+88888, b+32)
	a = m.M
	goto b
u:
	k = g + 2
	goto a
v:
	k = g + 3
	goto a
w:
	k = l2 + F
	goto a
e:
	Y = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[205])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[206])))
	if Z < 1 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aR != 52 {
		goto o
	}
	aa = m.G1
	ab = Z + -1
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[206]))) = ab
	c = *(*int32)(unsafe.Add(a, uint32(aa+809460+ab<<2)+1072))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aS = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = I
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
A:
	aU = m.G2
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[209])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[210])))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	q = Fn6798(m, aV, aU+3652, aW, d, aX, aY, aZ)
	a = m.M
	if q == 0 {
		j = d
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		e = q
		goto f
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak == 0 {
		ap = d
		aq = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto j
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		l = e
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		l = e
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = e
	goto d
q:
	V = 3
	W = l2 & V
	if W == V {
		H = l2
		goto B
	}
	E = b + 80 + l2<<2
	F = 0
C:
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM == 0 {
		goto w
	}
	G = F + 1
	if W^G != 3 {
		E = E + 4
		F = G
		goto C
	}
	H = l2 + G
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + H<<2
	g = H
D:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if aN == 0 {
		k = g
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aO != 0 {
		goto E
	}
	k = g + 1
	goto a
r:
	aK = m.G1
	aL = Fn6784(m, l3, O, b+64, b+80, l2, n, aK+46287)
	a = m.M
	if aL < 0 {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < S {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aF = m.G1
	aG = Fn6784(m, l3, O, b+64, b+80, l2, n, aF+46287)
	a = m.M
	if aG < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aP = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aP == 0 {
		goto u
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aQ == 0 {
		goto v
	}
	X = g + 4
	if X != 3 {
		f = f + 16
		g = X
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	goto f
i:
	al = m.G1
	Fn6677(m, al+46253, 115, al+1615)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		e = 0
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	ao = 0
	if an != 0 {
		e = ao
		goto f
	}
	ap = j
	aq = ao
	goto p
o:
	aT = *(*int32)(unsafe.Add(a, uint32(p)+152))
	ac = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if ac != 0 {
		d = ac
		goto x
	}
	ad = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ae {
		j = ad
		goto i
	}
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(af))) = ae + 1
	j = af
	goto i
}
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aM, b, J, y, z, K, A, L, B, N, aN, aO, O, aP, P int32
	var aQ, Q, C, R, aR, S, aS, T, D, aT, n, aU, aV, aW, o, U int32
	var V, p, W, X, q, Y, E, F, G, Z, aX, aa, aY, ab, H, aZ int32
	var ac, a0, ad, e, f, ae, r, I, af, a1, ag, ah, g, a2, h, a3 int32
	var ai, aj, ak, a4, a5, a6, s, al, am, t, an, ao, ap, a7, aq, ar int32
	var as, at, c, au, av, aw, a8, i, a9, ba, bb, bc, bd, u, ax, ay int32
	var j, az, aA, aB, aC, aD, aE, d, v, aF, aG, w, aH, aI, x, aJ int32
	var aK, k int32
	var be, bf, aL int64
	_, _, _, _ = aW, a2, a3, a6
	l = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bf
	if l3 == l {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5943
	a3 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	ai = h + 4318
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto x
	}
	aj = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto z
	}
	ak = h + 18628
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, h+88888, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	ap = m.G1
	Fn6933(m, ap+5912, 106, ap+944)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		k = d
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		k = d
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = d
	goto c
o:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = aE
	goto a
j:
	az = m.G1
	Fn6933(m, az+5912, 106, az+944)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		d = 0
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	aC = 0
	if aB != 0 {
		d = aC
		goto a
	}
	aD = j
	aE = aC
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
D:
	a8 = m.G2
	i = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[218])))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	u = Fn7137(m, a9, a8+3798, ba, c, bb, bc, bd)
	a = m.M
	if u == 0 {
		j = c
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = u
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		aD = c
		aE = u
		goto o
	}
	d = u
	goto a
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+152))
	aq = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if aq != 0 {
		c = aq
		goto p
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto j
d:
	ae = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[214])))
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[215])))
	if af < 1 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a1 != 20 {
		goto q
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[215]))) = ah
	g = *(*int32)(unsafe.Add(a, uint32(ag+811844+ah<<2)+1120))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(g))) = aL
	a2 = m.Env.PyObject_Init(m, g, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto p
k:
	switch l2 + -1 {
	case 0:
		E = 0
		F = l
		goto r
	case 1:
		X = l
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if o == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
l:
	aN = m.G1
	aO = Fn7124(m, l3, l1+l2<<2, b+64, b+80, l2, y, aN+5943)
	a = m.M
	if aO < 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O != 0 {
		C = O
		goto F
	}
	aP = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < P {
		goto G
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = P + 1
G:
	Q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	C = Q
F:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R != 0 {
		D = R
		goto H
	}
	aR = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < S {
		goto I
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = S + 1
I:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	D = T
H:
	if l2 != 0 {
		e = C
		f = D
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aT != 0 {
		e = C
		f = D
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 5943
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 89434
	aU = m.G13
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, n+88888, b+32)
	a = m.M
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto l
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < L {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = L + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	goto m
t:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto n
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	if E != 0 {
		H = E
		goto N
	}
	aX = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aa {
		goto O
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa + 1
O:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	H = ab
N:
	if F != 0 {
		e = H
		f = F
		goto d
	}
	aZ = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ac {
		goto P
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = ac + 1
P:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	e = H
	f = ad
	goto d
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	E = q
	F = X
	goto r
E:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	X = p
	goto s
v:
	ai = h + 5029
	goto w
x:
	aj = 1
	goto y
z:
	ak = h + 89434
	goto A
}
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, aM, b, L, A, B, N, C, O, D, P, aN, aO, Q, aP, n int32
	var R, E, S, aQ, T, aR, U, F, aS, o, aT, aU, aV, p, V, W int32
	var q, X, Y, r, Z, G, H, I, aa, aW, s, ab, J, aX, ac, aY int32
	var ad, e, f, ae, t, K, af, aZ, ag, ah, g, a0, h, a1, ai, aj int32
	var ak, a2, a3, a4, u, al, am, v, an, ao, ap, a5, aq, ar, as, at int32
	var c, au, av, aw, a6, i, a7, a8, a9, ba, bb, w, ax, ay, j, az int32
	var aA, aB, aC, aD, aE, d, x, aF, aG, y, aH, aI, z, aJ, aK, k int32
	var bc, bd, aL int64
	_, _, _, _ = aV, a0, a1, a4
	l = 0
	aM = m.G0
	b = aM - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	L = m.G1
	bc = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bd
	if l3 == l {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 46041
	a1 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto v
	}
	ai = h + 4318
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 1 {
		goto x
	}
	aj = 3
y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	if l2 < 1 {
		goto z
	}
	ak = h + 18628
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, h+88888, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto f
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn6933(m, ap+45215, 186, ap+944)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto h
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto i
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		k = d
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		k = d
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		k = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = d
	goto c
o:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = aE
	goto a
j:
	az = m.G1
	Fn6933(m, az+45215, 186, az+944)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		d = 0
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	aC = 0
	if aB != 0 {
		d = aC
		goto a
	}
	aD = j
	aE = aC
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = K
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < au {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
D:
	a6 = m.G2
	i = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[226])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[227])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	w = Fn7137(m, a7, a6+3808, a8, c, a9, ba, bb)
	a = m.M
	if w == 0 {
		j = c
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = w
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay == 0 {
		aD = c
		aE = w
		goto o
	}
	d = w
	goto a
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+152))
	aq = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if aq != 0 {
		c = aq
		goto p
	}
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		j = ar
		goto j
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	j = at
	goto j
d:
	ae = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[224])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[225])))
	if af < 1 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aZ != 20 {
		goto q
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[225]))) = ah
	g = *(*int32)(unsafe.Add(a, uint32(ag+811844+ah<<2)+1480))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aL
	*(*int64)(unsafe.Add(a, uint32(g))) = aL
	a0 = m.Env.PyObject_Init(m, g, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	c = g
	goto p
k:
	switch l2 + -1 {
	case 0:
		G = 0
		H = l
		goto r
	case 1:
		Y = l
		goto s
	case 2:
		goto E
	default:
		goto u
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	if W != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
l:
	aN = m.G1
	aO = Fn7124(m, l3, l1+l2<<2, b+64, b+80, l2, A, aN+46041)
	a = m.M
	if aO < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q != 0 {
		E = Q
		goto F
	}
	aP = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[223])))
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	E = n
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S != 0 {
		F = S
		goto H
	}
	aQ = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < T {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = T + 1
I:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	F = U
H:
	if l2 != 0 {
		e = E
		f = F
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aS != 0 {
		e = E
		f = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 46041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 89434
	aT = m.G13
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, o+88888, b+32)
	a = m.M
	goto e
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto m
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto n
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if G != 0 {
		J = G
		goto N
	}
	aW = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[223])))
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	J = s
N:
	if H != 0 {
		e = J
		f = H
		goto d
	}
	aX = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ac {
		goto P
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = ac + 1
P:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	e = J
	f = ad
	goto d
s:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Z {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = Z + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = r
	G = r
	H = Y
	goto r
E:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	Y = q
	goto s
v:
	ai = h + 5029
	goto w
x:
	aj = 1
	goto y
z:
	ak = h + 89434
	goto A
}
func Fn7730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, aI, b, y, z, A, P, B, Q, C, R, D, S, E, T, aJ int32
	var aK, U, aL, V, aM, W, e, X, aN, Y, aO, Z, f, aP, F, aQ int32
	var G, aR, j, aa, ab, k, ac, H, I, J, ad, K, ae, L, af, aS int32
	var ag, aT, ah, N, aU, ai, aV, aj, g, aW, ak, al, aX, aY, aZ, c int32
	var d, a0, a1, l, n, am, an, o, ao, ap, p, aq, ar, q, as, at int32
	var r, au, av, O, s, a2, a3, a4, t, aw, ax, u, ay, az, v, aA int32
	var aB, w, aC, aD, x, aE, aF, aG, h int32
	var aH, a5, a6, a7 int64
	_, _, _ = aW, aZ, a4
	i = 0
	aI = m.G0
	b = aI - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aH
	y = m.G1
	a5 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	if l3 == i {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58239
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 18628
	aW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto x
	}
	ak = g + 4318
y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if l2 < 3 {
		goto z
	}
	al = 5
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, g+88888, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto e
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto f
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if x == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aG = m.G1
	Fn7499(m, aG+58183, 975, aG+2191)
	a = m.M
	h = 0
c:
	m.G0 = b + 128
	return h
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aw {
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ax
	if ax != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 58239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 18628
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+88888, b+32)
	a = m.M
	goto d
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	l = Fn7731(m, l0, a0, a1, d, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto j
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto k
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if p == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if q == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == 0 {
		h = l
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		h = l
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		h = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = l
	goto c
n:
	switch l2 + -3 {
	case 0:
		H = i
		I = 0
		goto t
	case 1:
		ab = i
		goto u
	case 2:
		goto B
	default:
		goto w
	}
o:
	aJ = m.G1
	aK = Fn7624(m, l3, l1+l2<<2, b+64, b+96, l2, z, aJ+58239)
	a = m.M
	if aK < 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		e = U
		goto C
	}
	aL = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < V {
		goto D
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = V + 1
D:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	e = W
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X != 0 {
		f = X
		goto E
	}
	aN = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Y {
		goto F
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = Y + 1
F:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	f = Z
E:
	if 2 < uint32(l2) {
		c = f
		d = e
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aP != 0 {
		goto G
	}
	O = l2
	goto i
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto o
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto p
r:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto q
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto r
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto s
G:
	F = l2 + 1
	if F == 3 {
		c = f
		d = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if aQ == 0 {
		O = F
		goto i
	}
	G = l2 + 2
	if G == 3 {
		c = f
		d = e
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if aR == 0 {
		O = G
		goto i
	}
	c = f
	d = e
	goto a
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	if I != 0 {
		N = I
		goto P
	}
	aS = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ag {
		goto Q
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = ag + 1
Q:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
P:
	if H != 0 {
		c = H
		d = N
		goto a
	}
	aU = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ai {
		goto R
	}
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aV))) = ai + 1
R:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	c = aj
	d = N
	goto a
u:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	H = ab
	I = k
	goto t
B:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	ab = j
	goto u
x:
	ak = g + 5029
	goto y
z:
	al = 3
	goto A
}
func Fn8174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aE, b, J, aF, q, K, y, L, z, N, A, aG, aH, B, O, C int32
	var P, r, aI, aJ, aK, D, aL, aM, Q, E, F, R, aN, S, T, G int32
	var h, i, aO, aP, aQ, aR, U, aS, V, j, c, aT, W, aU, aV, X int32
	var H, aW, Y, aX, Z, aY, aZ, e, a0, aa, a1, ab, a2, a3, ac, ad int32
	var ae, af, a4, I, a5, k, ag, ah, a6, a7, a8, ai, d, a9, aj, ba int32
	var ak, bb, bc, al, am, an, ao, ap, aq, s, t, ar, as, f, at, au int32
	var l, n, av, aw, g, u, ax, ay, o, v, bd, be, bf, w, az, aA int32
	var x, aB, aC, aD, p int32
	var bg int64
	_, _ = aK, bf
	aE = m.G0
	b = aE - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	J = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	bg = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bg
	if l3 == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto i
	}
	K = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 18628
	aI = m.G13
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = m.Env.PyErr_Format(m, aJ, r+88888, b)
	a = m.M
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	aD = m.G1
	Fn7925(m, aD+66014, 1551, aD+2114)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto d
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 18628
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, v+88888, b+32)
	a = m.M
	goto c
t:
	o = h + 2
	goto b
u:
	o = h + 3
	goto b
f:
	aS = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[234])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aT)+76))
	if W == 0 {
		goto v
	}
	aU = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, c, V, j)
	a = m.M
	X = aU
w:
	H = 0
	if H <= X {
		goto x
	}
	f = 1552
a:
	at = m.G1
	Fn7925(m, at+66014, f, at+2114)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		g = H
		goto h
	}
	l = au
	n = H
k:
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		g = n
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		g = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		p = g
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		p = g
		goto e
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = g
	goto e
l:
	Q = (2 - l2) & 3
	if Q == 0 {
		G = l2
		goto y
	}
	E = l2
	F = b + 72 + l2<<2
	R = Q
z:
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if aN == 0 {
		o = E
		goto b
	}
	S = E + 1
	T = R + -1
	if T != 0 {
		E = S
		F = F + 4
		R = T
		goto z
	}
	G = S
y:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = G
	i = b + 72 + G<<2
A:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if aO == 0 {
		o = h
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aP != 0 {
		goto B
	}
	o = h + 1
	goto b
q:
	D = 0
	aL = m.G1
	aM = Fn8017(m, l3, K, b+56, D, b+72, l2, q, aL+68419, D)
	a = m.M
	if aM < D {
		goto c
	}
	goto l
i:
	if l2 != 2 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = 0
	aG = m.G1
	aH = Fn8017(m, l3, K, b+56, A, b+72, l2, q, aG+68419, A)
	a = m.M
	if aH < A {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto l
r:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto j
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aQ == 0 {
		goto t
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if aR == 0 {
		goto u
	}
	U = h + 4
	if U != 2 {
		h = U
		i = i + 16
		goto A
	}
	goto f
v:
	aV = m.Env.PyObject_SetAttr(m, c, V, j)
	a = m.M
	X = aV
	goto w
x:
	aW = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[235])))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aX)+72))
	if Z == 0 {
		goto G
	}
	aY = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, j, Y)
	a = m.M
	e = aY
H:
	if e != 0 {
		goto I
	}
	f = 1553
	goto a
G:
	aZ = m.Env.PyObject_GetAttr(m, j, Y)
	a = m.M
	e = aZ
	goto H
I:
	a0 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[236])))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a1)+76))
	if ab == 0 {
		goto J
	}
	a2 = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, e)
	a = m.M
	ac = a2
K:
	if 0 <= ac {
		goto L
	}
	s = e
	t = 1553
M:
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		f = t
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	f = t
	goto a
J:
	a3 = m.Env.PyObject_SetAttr(m, c, aa, e)
	a = m.M
	ac = a3
	goto K
L:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	af = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[237])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[238])))
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a4, I, a5)
	a = m.M
	if k == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		d = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ag + 1
	d = k
n:
	a9 = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[239])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+76))
	if ak == 0 {
		goto O
	}
	bb = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, d, aj, c)
	a = m.M
	al = bb
P:
	if 0 <= al {
		goto Q
	}
	s = d
	t = 1560
	goto M
N:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto o
	}
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, ah, a7)
	a = m.M
	if a8 != 0 {
		goto R
	}
	f = 1560
	goto a
o:
	ai = Fn7944(m, I)
	a = m.M
	if ai != 0 {
		d = ai
		goto n
	}
	f = 1560
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
O:
	bc = m.Env.PyObject_SetAttr(m, d, aj, c)
	a = m.M
	al = bc
	goto P
Q:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ao = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ap {
		l = c
		n = ao
		goto k
	}
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap + 1
	l = c
	n = aq
	goto k
}
func Fn8790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aH, b, P, l, Q, y, R, z, S, A, T, B, aI, aJ, C int32
	var U, D, V, E, W, n, aK, aL, aM, F, aN, aO, X, Y, G, H int32
	var aP, I, J, f, g, aQ, aR, aS, aT, Z, aa, o, K, L, N, ab int32
	var aU, ac, ad, c, aV, aW, ae, af, ag, ah, d, ai, aj, ak, aX, p int32
	var aY, aZ, al, a0, q, am, an, i, ao, ap, aq, ar, as, at, e, r int32
	var au, av, s, aw, ax, t, ay, az, j, u, a1, a2, a3, v, aA, aB int32
	var w, aC, aD, x, aE, aF, aG, k int32
	var a4, a5, h int64
	_, _, _ = aM, aV, a3
	O = 0
	aH = m.G0
	b = aH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	P = m.G1
	a4 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	if l3 == O {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto l
	}
	Q = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 10698
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, n+88888, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aG = m.G1
	Fn8555(m, aG+10685, 826, aG+2168)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 10698
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 18628
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, u+88888, b+32)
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
	aa = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[242])))
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[243])))
	if ab < 1 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aU != 48 {
		goto o
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[243]))) = ad
	c = *(*int32)(unsafe.Add(a, uint32(ac+827732+ad<<2)+3120))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	aV = m.Env.PyObject_Init(m, c, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
x:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = N
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
A:
	aX = m.G2
	p = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[244])))
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[245])))
	al = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247])))
	q = Fn8694(m, aY, aX+4710, aZ, d, al, al, a0)
	a = m.M
	if q == 0 {
		i = d
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		e = q
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an == 0 {
		as = d
		at = q
		goto p
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		k = e
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		k = e
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	k = e
	goto d
q:
	X = 3
	Y = l2 & X
	if Y == X {
		J = l2
		goto B
	}
	G = b + 80 + l2<<2
	H = 0
C:
	aP = *(*int32)(unsafe.Add(a, uint32(G)))
	if aP == 0 {
		goto w
	}
	I = H + 1
	if Y^I != 3 {
		G = G + 4
		H = I
		goto C
	}
	J = l2 + I
B:
	if uint32(l2) < 3 {
		goto e
	}
	f = b + 80 + J<<2
	g = J
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ == 0 {
		j = g
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aR != 0 {
		goto E
	}
	j = g + 1
	goto a
r:
	F = 0
	aN = m.G1
	aO = Fn8685(m, l3, Q, b+64, F, b+80, l2, l, aN+10698, F)
	a = m.M
	if aO < F {
		goto b
	}
	goto q
l:
	if l2 != 3 {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto e
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	B = 0
	aI = m.G1
	aJ = Fn8685(m, l3, Q, b+64, B, b+80, l2, l, aI+10698, B)
	a = m.M
	if aJ < B {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto q
n:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto m
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto n
E:
	aS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aS == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aT == 0 {
		goto v
	}
	Z = g + 4
	if Z != 3 {
		f = f + 16
		g = Z
		goto D
	}
	goto e
p:
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	e = at
	goto f
i:
	ao = m.G1
	Fn8555(m, ao+10685, 826, ao+2168)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		e = 0
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	ar = 0
	if aq != 0 {
		e = ar
		goto f
	}
	as = i
	at = ar
	goto p
o:
	aW = *(*int32)(unsafe.Add(a, uint32(o)+152))
	ae = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if ae != 0 {
		d = ae
		goto x
	}
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		i = af
		goto i
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	i = ah
	goto i
}
func Fn9085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aG, c, aH, D, aI, E, aJ, v, aK, k, F, G, aL, aM, aN, H int32
	var d, aO, I, aP, J, aQ, aR, e, K, L, aS, aT, w, x, N, O int32
	var P, Q, h, l, R, S, aU, aV, n, T, U, V, W, aW, aX, X int32
	var b, Y, aY, Z, aZ, aa, ab, a0, a1, a2, ac, y, ad, ae, af, a3 int32
	var a4, a5, a6, a7, ag, ah, a8, ai, a9, o, aj, f, ba, bb, ak, g int32
	var t, al, bc, bd, i, u, am, an, ao, ap, aq, z, A, B, ar, as int32
	var at, p, q, r, au, av, aw, ax, ay, az, s, be, aA, bf, aB, bg int32
	var aC, aD, aE, j int32
	var bh, bi, aF, C int64
	aG = m.G0
	c = aG - 16
	m.G0 = c
	aH = m.G26
	D = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < D {
		goto u
	}
	aI = m.G26
	*(*int32)(unsafe.Add(a, uint32(aI))) = D + 1
u:
	E = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[248])))
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[249])))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, aJ, v, aK)
	a = m.M
	if k == 0 {
		goto v
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	d = k
h:
	aO = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[250])))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if J == 0 {
		goto w
	}
	aQ = m.T0[J].(func(*base.Module, int32, int32) int32)(m, d, I)
	a = m.M
	e = aQ
x:
	if e == 0 {
		s = d
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aT = m.G28
	if aS == aT {
		goto y
	}
	h = 0
	l = e
	R = c + 12
	S = -2147483647
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aV
	n = Fn8850(m, l, R, S)
	a = m.M
	if h == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto k
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = W
	if W != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if n == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[252])))
	X = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	b = m.Env.PyObject_VectorcallMethod(m, aX, c+8, int32(-2147483646), int32(0))
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		goto l
	}
	aY = m.G26
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Z
	if Z != 0 {
		goto l
	}
	aZ = m.G26
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto m
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if b == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = m.G26
	a2 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[253])))
	if a0 != a1 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y&1 == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ad {
		f = b
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 1
	f = b
n:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[254])))
	ak = 0
	g = Fn9046(m, f, bb, ak)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == ak {
		goto C
	}
	if 1073741823 < t {
		goto o
	}
	al = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[255])))
	i = Fn9046(m, b, bd, 0)
	a = m.M
	if i != 0 {
		goto D
	}
	z = 841
	A = g
	B = 0
p:
	ar = m.G1
	Fn8860(m, ar+36572, z, ar+2241)
	a = m.M
	as = A
	at = B
E:
	p = 0
	q = as
	r = at
F:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
q:
	if q == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto f
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	if r == 0 {
		j = p
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		j = p
		goto a
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		j = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = p
a:
	m.G0 = c + 16
	return j
i:
	be = m.G26
	aA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aA {
		goto r
	}
	bf = m.G26
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = aB
	if aB != 0 {
		goto r
	}
	bg = m.G26
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
r:
	if s == 0 {
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	aE = m.G1
	Fn8860(m, aE+36572, 837, aE+2241)
	a = m.M
	j = 0
	goto a
d:
	s = 0
	goto i
v:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto G
	}
	aL = m.G15
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = m.Env.PyErr_GivenExceptionMatches(m, G, aM)
	a = m.M
	if aN == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
G:
	H = Fn8866(m, v)
	a = m.M
	if H == 0 {
		goto d
	}
	d = H
	goto h
w:
	aR = m.Env.PyObject_GetAttr(m, d, I)
	a = m.M
	e = aR
	goto x
y:
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
H:
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto s
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	h = x
	l = w
	R = c + 8
	S = 2
	goto z
b:
	if o != 0 {
		f = o
		goto n
	}
	aj = 0
	z = 839
	A = aj
	B = aj
	goto p
J:
	a9 = m.Env.PyLong_FromLong(m, int32(0))
	a = m.M
	o = a9
	goto b
A:
	ai = m.G1
	Fn8860(m, ai+36572, 837, ai+2241)
	a = m.M
	j = 0
	goto a
e:
	a8 = m.Env.PyNumber_Rshift(m, b, ac)
	a = m.M
	o = a8
	goto b
B:
	ae = y & 2
	af = int32(uint32(y) >> 3)
	if af == 1 {
		goto K
	}
	if af != 2 {
		goto L
	}
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	aF = bh<<30 | bi
	if ae != 0 {
		goto M
	}
	C = aF
N:
	if C < 0 {
		goto e
	}
	a3 = m.Env.PyLong_FromLongLong(m, int64(uint64(C)>>32))
	a = m.M
	o = a3
	goto b
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae != 0 {
		goto O
	}
	ah = ag
P:
	if 0 <= ah {
		goto J
	}
	goto e
L:
	a4 = m.G26
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+48))
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, b, ac)
	a = m.M
	o = a7
	goto b
M:
	C = 0 - aF
	goto N
O:
	ah = 0 - ag
	goto P
C:
	if 1073741823 < t {
		goto t
	}
	ao = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	ap = m.G1
	Fn8860(m, ap+36572, 839, ap+2241)
	a = m.M
	aq = 0
	as = aq
	at = aq
	goto E
D:
	u = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if u == 0 {
		z = 842
		A = g
		B = i
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = g
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
R:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	p = u
	q = g
	r = i
	goto F
}
func Fn9809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, aL, b, C, D, E, O, F, P, G, Q, H, R, aM, aN, S int32
	var aO, f, T, g, U, aP, V, aQ, W, h, X, aR, Y, aS, Z, i int32
	var aT, I, aU, j, aa, ab, k, ac, J, K, L, ad, N, ae, aV, l int32
	var af, ag, aW, ah, aX, ai, aj, aY, ak, aZ, al, c, a0, am, an, a1 int32
	var a2, a3, n, o, p, a4, a5, q, r, ao, ap, s, aq, ar, t, as int32
	var at, u, au, av, v, aw, ax, ay, w, a6, a7, a8, x, az, aA, y int32
	var aB, aC, z, aD, aE, A, aF, aG, B, aH, aI, aJ, d int32
	var aK, a9, ba, bb int64
	_, _, _ = a0, a3, a8
	e = 0
	aL = m.G0
	b = aL - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aK
	C = m.G1
	a9 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	if l3 == e {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 35113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 18628
	a0 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto w
	}
	am = c + 4318
x:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 2 {
		goto y
	}
	an = 4
z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, c+88888, b)
	a = m.M
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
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
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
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
	aJ = m.G1
	Fn9467(m, aJ+35097, 1718, aJ+2593)
	a = m.M
	d = 0
b:
	m.G0 = b + 128
	return d
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 35113
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 18628
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, w+88888, b+32)
	a = m.M
	goto d
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q = Fn9810(m, a4, a5, p, o, n)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto l
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto l
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		d = q
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		d = q
		goto b
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		d = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = q
	goto b
m:
	switch l2 + -2 {
	case 0:
		J = e
		K = 0
		goto s
	case 1:
		ab = e
		goto t
	case 2:
		goto A
	default:
		goto v
	}
n:
	aM = m.G1
	aN = Fn9620(m, l3, l1+l2<<2, b+64, b+96, l2, D, aM+35113)
	a = m.M
	if aN < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		g = S
		goto B
	}
	aO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[259])))
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	g = f
B:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		h = U
		goto D
	}
	aP = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < V {
		goto E
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = V + 1
E:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	h = W
D:
	X = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if X != 0 {
		i = X
		goto F
	}
	aR = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Y {
		goto G
	}
	aS = m.G12
	*(*int32)(unsafe.Add(a, uint32(aS))) = Y + 1
G:
	Z = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	i = Z
F:
	if 1 < uint32(l2) {
		n = i
		o = h
		p = g
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if aT == 0 {
		ay = l2
		goto r
	}
	I = l2 + 1
	if I == 2 {
		n = i
		o = h
		p = g
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b+96+I<<2)))
	if aU == 0 {
		ay = I
		goto r
	}
	n = i
	o = h
	p = g
	goto c
o:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < R {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = R + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	goto n
p:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Q {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Q + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto o
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto p
u:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < O {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	if K != 0 {
		ag = K
		goto N
	}
	aV = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[259])))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	ag = l
N:
	if J != 0 {
		aj = J
		goto P
	}
	aW = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ah {
		goto Q
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = ah + 1
Q:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	aj = ai
P:
	aY = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ak {
		goto R
	}
	aZ = m.G12
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ak + 1
R:
	al = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	n = al
	o = aj
	p = ag
	goto c
t:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	J = ab
	K = k
	goto s
A:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	ab = j
	goto t
w:
	am = c + 5029
	goto x
y:
	an = 2
	goto z
}
func Fn9954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, aB, b, aC, v, w, G, x, aD, aE, f, q, aF, aG, aH, r int32
	var H, y, I, aI, z, aJ, i, J, s, aK, aL, aM, K, L, N, aN int32
	var aO, aP, O, d, aQ, P, aR, Q, aS, aT, c, t, R, S, aU, A int32
	var aV, j, T, U, aW, aX, aY, V, e, aZ, a0, B, C, W, X, Y int32
	var Z, g, k, aa, ab, l, ac, ad, ae, af, a1, a2, D, E, ag, ah int32
	var ai, aj, h, n, ak, al, a3, a4, a5, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, o, u, ay, az, aA, p int32
	var a6 int64
	_, _ = aH, aM
	F = 0
	aB = m.G0
	b = aB - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	aC = m.G1
	a6 = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a6
	if l3 == F {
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
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 10813
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 89434
	aK = m.G13
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_Format(m, aL, s+88888, b)
	a = m.M
b:
	aA = m.G1
	Fn9872(m, aA+10799, 26, aA+2403)
	a = m.M
	p = 0
c:
	m.G0 = b + 80
	return p
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		p = o
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		p = o
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		p = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = o
	goto c
a:
	ax = m.G1
	Fn9872(m, ax+10799, 42, ax+2403)
	a = m.M
	o = 0
	goto k
d:
	aQ = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[263])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aR)+72))
	if Q == 0 {
		goto v
	}
	aS = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, P)
	a = m.M
	c = aS
w:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto x
	}
	if 1073741823 < t {
		goto l
	}
	R = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	S = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[261])))
	A = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[264])))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, aU, A, aV)
	a = m.M
	if j == 0 {
		goto y
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		e = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	e = j
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = m.G28
	if aZ == a0 {
		goto z
	}
	g = 0
	k = e
	aa = b + 68
	ab = -2147483647
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	l = Fn9866(m, k, aa, ab)
	a = m.M
	if g == 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if l == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = m.G28
	if a1 == a2 {
		goto B
	}
	h = 0
	n = c
	ak = b + 64 | 4
	al = -2147483645
C:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a3
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	am = Fn9866(m, n, ak, al)
	a = m.M
	if h == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if am == 0 {
		goto a
	}
	o = am
	goto k
D:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto E
	}
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_GivenExceptionMatches(m, N, aO)
	a = m.M
	if aP == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	O = Fn9879(m, z)
	a = m.M
	if O == 0 {
		goto a
	}
	d = O
	goto d
F:
	if f == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
h:
	I = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[261])))
	z = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[262])))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aI, z, aJ)
	a = m.M
	if i == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	d = i
	goto d
i:
	if l2 != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	y = r
	goto h
j:
	x = 0
	aD = m.G1
	aE = Fn9955(m, l3, l1+l2<<2, b+64, x, b+60, l2, v, aD+10813, x)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE < x {
		goto F
	}
	if l2 != 0 {
		y = f
		goto h
	}
	if f != 0 {
		y = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 10813
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 89434
	aF = m.G13
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, q+88888, b+32)
	a = m.M
	goto b
t:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < G {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	goto j
v:
	aT = m.Env.PyObject_GetAttr(m, d, P)
	a = m.M
	c = aT
	goto w
q:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto a
f:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto a
	}
	aw = c
	goto q
x:
	if 1073741823 < t {
		goto a
	}
	at = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at == 0 {
		aw = d
		goto q
	}
	goto a
y:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto I
	}
	aW = m.G15
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_GivenExceptionMatches(m, U, aX)
	a = m.M
	if aY == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	V = Fn9879(m, A)
	a = m.M
	if V == 0 {
		goto f
	}
	e = V
	goto m
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
J:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
K:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto r
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	g = C
	k = B
	aa = b + 64
	ab = 2
	goto A
B:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ag + 1
L:
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
M:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	h = E
	n = D
	ak = b + 64
	al = 4
	goto C
}
func Fn10199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, K, au, p, L, z, N, A, O, av, aw, B, P, C, Q int32
	var q, ax, ay, az, aA, aB, R, D, E, S, aC, T, U, F, g, h int32
	var aD, aE, aF, aG, V, f, G, aH, W, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, k, X, c, aT, d, r, Y, s, Z, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, H, a2, a3, aa, ab, ac, a4, ad, ae, a5, t int32
	var af, ag, a6, I, J, i, j, ah, ai, l, aj, e, u, ak, al, v int32
	var am, an, n, w, a7, a8, a9, x, ao, ap, y, aq, ar, as, o int32
	var ba int64
	_, _ = az, a9
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	ba = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto e
	}
	if p == 0 {
		goto l
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 12372
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 18628
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, q+88888, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto i
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	if ar != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	as = m.G1
	Fn10105(m, as+12342, 43, as+2256)
	a = m.M
	o = 0
g:
	m.G0 = b + 80
	return o
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto f
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ap
	if ap != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 12372
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 18628
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+88888, b+32)
	a = m.M
	goto e
t:
	n = g + 2
	goto b
u:
	n = g + 3
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = m.G10
	if G != aH {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < W {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = f
x:
	aT = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[268])))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y <= 1073741823 {
		goto z
	}
	i = d
	j = c
j:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		e = i
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		e = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = i
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		o = e
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		o = e
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		o = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	o = e
	goto g
n:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto A
	}
	D = l2
	E = b + 72 + l2<<2
	S = R
B:
	aC = *(*int32)(unsafe.Add(a, uint32(E)))
	if aC == 0 {
		n = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto B
	}
	F = T
A:
	if uint32(l2+1) < 3 {
		goto h
	}
	g = F
	h = b + 72 + F<<2
C:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if aD == 0 {
		n = g
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aE != 0 {
		goto D
	}
	n = g + 1
	goto b
q:
	aA = m.G1
	aB = Fn10190(m, l3, L, b+56, b+72, l2, p, aA+12372)
	a = m.M
	if aB < 0 {
		goto e
	}
	goto n
l:
	if l2 != 2 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto h
m:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	av = m.G1
	aw = Fn10190(m, l3, L, b+56, b+72, l2, p, av+12372)
	a = m.M
	if aw < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto n
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto m
D:
	aF = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aF == 0 {
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aG == 0 {
		goto u
	}
	V = g + 4
	if V != 2 {
		g = V
		h = h + 16
		goto C
	}
	goto h
d:
	Fn10090(m, l)
	a = m.M
	aj = m.G1
	Fn10105(m, aj+12342, 49, aj+2256)
	a = m.M
	e = 0
	goto c
v:
	aI = m.G26
	if G != aI {
		goto I
	}
	aJ = m.G26
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	aL = m.T0[aK].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	k = aL
o:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	X = 0
	if k == X {
		l = X
		goto d
	}
	c = k
	goto x
I:
	aM = m.G27
	if G == aM {
		aN = m.G27
		aO = *(*int32)(unsafe.Add(a, uint32(aN)+44))
		aP = m.T0[aO].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		k = aP
		goto o
	}
	aQ = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[269])))
	aS = m.Env.PyObject_Format(m, f, aR)
	a = m.M
	k = aS
	goto o
y:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z <= 1073741823 {
		goto K
	}
	e = c
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(d))) = Y + 1
	i = d
	j = c
	goto j
J:
	if r <= s^2147483647 {
		goto L
	}
	aV = m.G1
	aW = m.G23
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	m.Env.PyErr_SetString(m, aX, aV+10099)
	a = m.M
	l = c
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = c
	j = aU
	goto j
L:
	if c == d {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY != 1 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aZ != -1 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = m.G10
	if a0 != a1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if H&3 != 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = m.G10
	if a2 != a3 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = 2
	ac = 7
	if uint32(int32(uint32(H)>>(uint(ab)%32))&ac) < uint32(int32(uint32(aa)>>(uint(ab)%32))&ac) {
		goto a
	}
	if H&64 == 0 {
		goto M
	}
	if aa&64 == 0 {
		goto a
	}
M:
	a4 = m.Env.PyUnicode_Resize(m, b+56, s+r)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a4 != 0 {
		l = ad
		goto d
	}
	ae = 0
	a5 = m.Env.PyUnicode_CopyCharacters(m, ad, r, d, ae, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5 < ae {
		l = t
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if af <= 1073741823 {
		goto N
	}
	e = t
	goto c
p:
	if I == 0 {
		l = J
		goto d
	}
	i = I
	j = J
	goto j
a:
	a6 = m.Env.PyUnicode_Concat(m, c, d)
	a = m.M
	I = a6
	J = c
	goto p
N:
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = ag
	J = ag
	goto p
}
