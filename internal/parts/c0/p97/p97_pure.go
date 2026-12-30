//go:build !arm64 && !amd64

package p97

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p96"
	"unsafe"
)

func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 77423
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+77316, 4268, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 77423
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 4302
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+77316, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+77423, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+77423, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4302
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4302
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4302
	k = c
	goto c
ab:
	i = d
	j = 4303
	k = d
	goto c
K:
	W = 4302
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[6])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4303
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 57556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+57503, 4305, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 57556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 4337
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+57503, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+57556, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+57556, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4337
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4337
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4337
	k = c
	goto c
ab:
	i = d
	j = 4338
	k = d
	goto c
K:
	W = 4337
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4338
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, s, Q, C, R, D, S, E, aT, aU, F, T, G int32
	var U, t, aV, aW, aX, H, aY, aZ, V, I, J, W, a0, X, Y, K int32
	var j, k, a1, a2, a3, a4, Z, c, aa, ab, a5, L, a6, l, ac, ad int32
	var a7, a8, a9, ae, d, ba, bb, u, f, af, ag, ah, ai, bc, bd, aj int32
	var be, N, bf, ak, n, g, o, al, am, an, e, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, bg, bh, ay, az, aA, aB, aC, v, O, aD, aE int32
	var h, i, aF, w, p, aG, aH, x, aI, aJ, y, aK, aL, q, z, bi int32
	var bj, bk, A, aM, aN, B, aO, aP, aQ, r int32
	var bl int64
	_, _ = aX, bk
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bl = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	Q = l1 + l2<<2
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
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 30503
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, t+124823, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	aQ = m.G1
	Fn389(m, aQ+30456, 4378, aQ+2451)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 30503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 30796
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+124823, b+32)
	a = m.M
	goto c
z:
	q = j + 2
	goto b
A:
	q = j + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
B:
	ab = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[2])))
	L = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[3])))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a5, L, a6)
	a = m.M
	if l == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		d = l
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
	d = l
l:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bb = m.G43
	if ba != bb {
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = af + 1
E:
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
F:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bc = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bd = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	if aj == 0 {
		goto G
	}
	n = u
	g = aj
	o = f
	al = b + 64
	am = 2
H:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
I:
	e = m.Env.PyObject_Vectorcall(m, n, al, am, g)
	a = m.M
	if o == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto n
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if e != 0 {
		goto J
	}
	h = c
	i = 4388
a:
	aF = m.G1
	Fn389(m, aF+30456, i, aF+2451)
	a = m.M
	w = h
	p = 0
K:
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		r = p
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		r = p
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	r = p
	goto e
q:
	V = (2 - l2) & 3
	if V == 0 {
		K = l2
		goto L
	}
	I = l2
	J = b + 56 + l2<<2
	W = V
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a0 == 0 {
		q = I
		goto b
	}
	X = I + 1
	Y = W + -1
	if Y != 0 {
		I = X
		J = J + 4
		W = Y
		goto M
	}
	K = X
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = K
	k = b + 56 + K<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a1 == 0 {
		q = j
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a2 != 0 {
		goto O
	}
	q = j + 1
	goto b
w:
	H = 0
	aY = m.G1
	aZ = Fn526(m, l3, Q, b+64, H, b+56, l2, s, aY+30503, H)
	a = m.M
	if aZ < H {
		goto c
	}
	goto q
j:
	if l2 != 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
k:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = 0
	aT = m.G1
	aU = Fn526(m, l3, Q, b+64, E, b+56, l2, s, aT+30503, E)
	a = m.M
	if aU < E {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto k
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a4 == 0 {
		goto A
	}
	Z = j + 4
	if Z != 2 {
		j = Z
		k = k + 16
		goto N
	}
	goto f
C:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto r
	}
	a7 = m.G11
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_GivenExceptionMatches(m, ad, a8)
	a = m.M
	if a9 != 0 {
		goto T
	}
	h = c
	i = 4388
	goto a
r:
	ae = Fn411(m, L)
	a = m.M
	if ae != 0 {
		d = ae
		goto l
	}
	h = c
	i = 4388
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
s:
	O = 4388
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		h = c
		i = O
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aE
	if aE != 0 {
		h = c
		i = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	h = c
	i = O
	goto a
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	v = u
	goto s
D:
	be = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[4])))
	if ak == N {
		v = d
		goto s
	}
	n = d
	g = ak
	o = N
	al = b + 68
	am = -2147483647
	goto H
J:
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
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
U:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ay = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483647), ax)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if ay != 0 {
		w = e
		p = ay
		goto K
	}
	h = e
	i = 4389
	goto a
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 87366
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+87316, 4821, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 87366
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 4845
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+87316, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+87366, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+87366, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4845
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4845
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4845
	k = c
	goto c
ab:
	i = d
	j = 4846
	k = d
	goto c
K:
	W = 4845
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[11])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4846
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 35704
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+35655, 4867, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 35704
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 4891
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+35655, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+35704, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+35704, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4891
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4891
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4891
	k = c
	goto c
ab:
	i = d
	j = 4892
	k = d
	goto c
K:
	W = 4891
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[12])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4892
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 34028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+33978, 4894, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 34028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 4918
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+33978, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+34028, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+34028, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4918
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4918
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4918
	k = c
	goto c
ab:
	i = d
	j = 4919
	k = d
	goto c
K:
	W = 4918
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[13])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4919
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 4729
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+4687, 4921, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 4729
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 4945
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+4687, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+4729, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+4729, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4945
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4945
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4945
	k = c
	goto c
ab:
	i = d
	j = 4946
	k = d
	goto c
K:
	W = 4945
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[14])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4946
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 65549
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+65503, 4948, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 65549
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 4962
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+65503, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+65549, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+65549, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4962
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4962
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4962
	k = c
	goto c
ab:
	i = d
	j = 4963
	k = d
	goto c
K:
	W = 4962
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[15])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4963
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 51802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+51760, 4965, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 51802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 4989
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+51760, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+51802, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+51802, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 4989
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 4989
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 4989
	k = c
	goto c
ab:
	i = d
	j = 4990
	k = d
	goto c
K:
	W = 4989
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[16])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 4990
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 65603
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+65557, 4992, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 65603
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5006
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+65557, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+65603, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+65603, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5006
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5006
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5006
	k = c
	goto c
ab:
	i = d
	j = 5007
	k = d
	goto c
K:
	W = 5006
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[17])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5007
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 85472
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+85422, 5098, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 85472
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5130
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+85422, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+85472, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+85472, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5130
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5130
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5130
	k = c
	goto c
ab:
	i = d
	j = 5131
	k = d
	goto c
K:
	W = 5130
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[18])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5131
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 67477
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+67430, 5304, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 67477
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5359
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+67430, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+67477, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+67477, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5359
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5359
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5359
	k = c
	goto c
ab:
	i = d
	j = 5360
	k = d
	goto c
K:
	W = 5359
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[19])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5360
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 42416
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+42363, 5408, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 42416
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5439
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+42363, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+42416, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+42416, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5439
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5439
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5439
	k = c
	goto c
ab:
	i = d
	j = 5440
	k = d
	goto c
K:
	W = 5439
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[20])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5440
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 71912
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+71867, 5442, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 71912
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5468
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+71867, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+71912, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+71912, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5468
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5468
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5468
	k = c
	goto c
ab:
	i = d
	j = 5469
	k = d
	goto c
K:
	W = 5468
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[21])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5469
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 93997
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+93952, 5495, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 93997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5511
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+93952, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+93997, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+93997, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5511
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5511
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5511
	k = c
	goto c
ab:
	i = d
	j = 5512
	k = d
	goto c
K:
	W = 5511
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[22])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5512
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a6, b, Y, x, Z, H, aa, I, ab, J, ac, K, a7, a8, L int32
	var ad, N, ae, O, af, y, a9, ba, bb, P, bc, bd, ag, ah, Q, R int32
	var be, S, T, o, p, bf, bg, bh, bi, ai, c, aj, bj, bk, ak, bl int32
	var U, bm, r, al, am, bn, bo, bp, an, e, bq, br, q, f, ao, ap int32
	var aq, ar, bs, bt, as, bu, V, bv, at, g, s, t, au, av, aw, d int32
	var ax, ay, az, aA, aB, aC, aD, aE, aF, bw, h, aG, bx, by, aH, aI int32
	var aJ, aK, aL, W, aM, aN, i, j, k, aO, aP, l, n, aQ, u, z int32
	var aR, aS, A, aT, aU, B, aV, aW, C, aX, aY, v, D, bz, bA, bB int32
	var E, aZ, a0, F, a1, a2, G, a3, a4, a5, w int32
	var bC, bD int64
	_, _ = bb, bB
	X = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bC = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == X {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto m
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 14652
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30796
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124823, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	a5 = m.G1
	Fn389(m, a5+14608, 5514, a5+2451)
	a = m.M
	w = 0
f:
	m.G0 = b + 96
	return w
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 14652
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+124823, b+32)
	a = m.M
	goto d
C:
	v = p + 2
	goto b
D:
	v = p + 3
	goto b
E:
	v = l2 + R
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
F:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bl, U, bm)
	a = m.M
	if r == 0 {
		goto G
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		e = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	e = r
p:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G43
	if bq != br {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ao + 1
I:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
J:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bt = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[4])))
	if as == 0 {
		goto K
	}
	g = as
	s = q
	t = f
	au = b + 64
	av = 2
L:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
M:
	d = m.Env.PyObject_Vectorcall(m, s, au, av, g)
	a = m.M
	if t == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d != 0 {
		goto N
	}
	l = 5541
	n = c
a:
	aQ = m.G1
	Fn389(m, aQ+14608, l, aQ+2451)
	a = m.M
	u = 0
	z = n
O:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		w = u
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		w = u
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		w = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	w = u
	goto f
u:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		T = l2
		goto P
	}
	Q = b + 80 + l2<<2
	R = 0
Q:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if be == 0 {
		goto E
	}
	S = R + 1
	if ah^S != 3 {
		Q = Q + 4
		R = S
		goto Q
	}
	T = l2 + S
P:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + T<<2
	p = T
R:
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if bf == 0 {
		v = p
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bg != 0 {
		goto S
	}
	v = p + 1
	goto b
z:
	P = 0
	bc = m.G1
	bd = Fn526(m, l3, Z, b+64, P, b+80, l2, x, bc+14652, P)
	a = m.M
	if bd < P {
		goto d
	}
	goto u
m:
	if l2 != 3 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	goto g
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = 0
	a7 = m.G1
	a8 = Fn526(m, l3, Z, b+64, K, b+80, l2, x, a7+14652, K)
	a = m.M
	if a8 < K {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto n
A:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto o
S:
	bh = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bi == 0 {
		goto D
	}
	ai = p + 4
	if ai != 3 {
		o = o + 16
		p = ai
		goto R
	}
	goto g
G:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto v
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp != 0 {
		goto Z
	}
	l = 5541
	n = c
	goto a
v:
	an = Fn411(m, U)
	a = m.M
	if an != 0 {
		e = an
		goto p
	}
	l = 5541
	n = c
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
c:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		l = j
		n = k
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		l = j
		n = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	n = k
	goto a
aa:
	i = e
	j = 5541
	k = c
	goto c
ab:
	i = d
	j = 5542
	k = d
	goto c
K:
	W = 5541
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto ac
	}
	i = q
	j = W
	k = c
	goto c
H:
	bu = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	bv = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
	if at == V {
		goto aa
	}
	g = at
	s = e
	t = V
	au = b + 68
	av = -2147483647
	goto L
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aF + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bw = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[5])))
	if h == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
ae:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[23])))
	aH = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), h)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if aH != 0 {
		u = aH
		z = d
		goto O
	}
	l = 5542
	n = d
	goto a
ac:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		i = q
		j = W
		k = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = q
	j = W
	k = c
	goto c
}
func Fn3094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, bn, b, H, I, J, ab, K, ac, L, ad, N, ae, O, af, bo int32
	var bp, ag, bq, ah, br, ai, o, aj, bs, ak, bt, al, p, am, bu, an int32
	var bv, ao, q, bw, P, bx, Q, r, ap, aq, s, ar, as, at, t, au int32
	var R, S, T, U, av, V, aw, by, ax, bz, ay, W, bA, az, bB, aA int32
	var X, bC, aB, bD, aC, j, bE, aD, aE, bF, bG, bH, e, f, g, aF int32
	var u, Y, Z, aG, bI, aH, aI, h, bJ, bK, aJ, aK, aL, aM, c, aN int32
	var aO, aP, aQ, aR, bL, k, bM, bN, bO, bP, bQ, v, aS, aT, l, aU int32
	var aV, aW, aX, aY, aZ, d, w, a0, a1, x, a2, a3, y, a4, a5, z int32
	var a6, a7, A, a8, a9, ba, B, bR, bS, bT, C, bb, bc, D, bd, be int32
	var E, bf, bg, F, bh, bi, G, bj, bk, bl, n int32
	var bm, bU, bV, bW, aa int64
	_, _, _, _ = bE, bH, bJ, bT
	i = 0
	bn = m.G0
	b = bn - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	H = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == i {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 5559
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30796
	bE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	aD = j + 6360
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 2 {
		goto E
	}
	aE = 5
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, j+124823, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bl = m.G1
	Fn2382(m, bl+5534, 1030, bl+2328)
	a = m.M
	n = 0
c:
	m.G0 = b + 128
	return n
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 5559
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 30796
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, B+124823, b+32)
	a = m.M
	goto e
a:
	aF = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[27])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[28])))
	if aG < 1 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bI != 28 {
		goto v
	}
	aH = m.G1
	aI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[28]))) = aI
	h = *(*int32)(unsafe.Add(a, uint32(aH+933860+aI<<2)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = aa
	*(*int64)(unsafe.Add(a, uint32(h))) = aa
	bJ = m.Env.PyObject_Init(m, h, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	c = h
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aP + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
L:
	bL = m.G2
	k = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	v = Fn2895(m, bM, bL+1447, bN, c, bO, bP, bQ)
	a = m.M
	if v == 0 {
		l = c
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		d = v
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT == 0 {
		aY = c
		aZ = v
		goto w
	}
	d = v
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto l
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto n
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		n = d
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		n = d
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		n = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = d
	goto c
o:
	Q = 0
	switch l2 + -2 {
	case 0:
		R = Q
		S = i
		T = Q
		goto x
	case 1:
		as = i
		at = Q
		goto y
	case 2:
		aq = i
		goto z
	case 3:
		goto M
	default:
		goto B
	}
p:
	bo = m.G1
	bp = Fn2878(m, l3, l1+l2<<2, b+64, b+96, l2, I, bo+5559)
	a = m.M
	if bp < 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != 0 {
		o = ag
		goto N
	}
	bq = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ah {
		goto O
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ah + 1
O:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	o = ai
N:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		p = aj
		goto P
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto Q
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
Q:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	p = al
P:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		q = am
		goto R
	}
	bu = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < an {
		goto S
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = an + 1
S:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	q = ao
R:
	if 1 < uint32(l2) {
		e = p
		f = q
		g = o
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		ba = l2
		goto u
	}
	P = l2 + 1
	if P == 2 {
		e = p
		f = q
		g = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bx == 0 {
		ba = P
		goto u
	}
	e = p
	f = q
	g = o
	goto a
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < af {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = af + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto t
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if T != 0 {
		W = T
		goto aa
	}
	by = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ax {
		goto ab
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ax + 1
ab:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	W = ay
aa:
	if R != 0 {
		X = R
		goto ac
	}
	bA = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < az {
		goto ad
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = az + 1
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	X = aA
ac:
	if S != 0 {
		e = X
		f = S
		g = W
		goto a
	}
	bC = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aB {
		goto ae
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aB + 1
ae:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	e = X
	f = aC
	g = W
	goto a
y:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	R = at
	S = as
	T = t
	goto x
z:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	as = aq
	at = s
	goto y
M:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aq = r
	goto z
C:
	aD = j + 7330
	goto D
E:
	aE = 2
	goto F
w:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aZ
	goto d
j:
	aU = m.G1
	Fn2382(m, aU+5534, 1030, aU+2328)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aV {
		d = 0
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aW
	aX = 0
	if aW != 0 {
		d = aX
		goto d
	}
	aY = l
	aZ = aX
	goto w
v:
	bK = *(*int32)(unsafe.Add(a, uint32(u)+152))
	aJ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if aJ != 0 {
		c = aJ
		goto G
	}
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		l = aK
		goto j
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	l = aM
	goto j
}
func Fn3705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var be, b, n, bf, S, T, ab, U, ac, bg, bh, ad, bi, o, ae, p int32
	var af, bj, q, ag, r, ah, bk, s, ai, t, aj, bl, u, ak, v, bm int32
	var V, bn, W, al, X, am, bo, w, an, bp, x, ao, bq, y, ap, br int32
	var z, aq, A, bs, bt, bu, g, h, i, j, ar, B, Y, Z, as, bv int32
	var at, au, d, bw, bx, av, aw, ax, ay, c, az, aA, aB, aC, aD, aE int32
	var by, C, bz, bA, aF, bB, D, aG, aH, k, aI, aJ, aK, aL, aM, aN int32
	var e, E, aO, aP, F, aQ, aR, G, aS, aT, H, aU, aV, I, aW, aX int32
	var J, aY, aZ, a0, K, bC, bD, bE, L, a1, a2, N, a3, a4, O, a5 int32
	var a6, P, a7, a8, Q, a9, ba, R, bb, bc, bd, l int32
	var aa, bF, bG, bH, f int64
	_, _, _ = bu, bw, bE
	be = m.G0
	b = be - 128
	m.G0 = b
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	n = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bF = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 48354
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30796
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, A+124823, b)
	a = m.M
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	bd = m.G1
	Fn3449(m, bd+48241, 647, bd+1025)
	a = m.M
	l = 0
b:
	m.G0 = b + 128
	return l
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a1 {
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a2
	if a2 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 48354
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30796
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, K+124823, b+32)
	a = m.M
	goto e
c:
	ar = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[40])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[41])))
	if as < 1 {
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bv != 60 {
		goto u
	}
	at = m.G1
	au = as + -1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[41]))) = au
	d = *(*int32)(unsafe.Add(a, uint32(at+942068+au<<2)+2420))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	bw = m.Env.PyObject_Init(m, d, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Y
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aB + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aC + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = i
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aD + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aE + 1
E:
	by = m.G2
	C = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[42])))
	bA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	aF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	D = Fn3656(m, bz, by+2122, bA, c, aF, aF, bB)
	a = m.M
	if D == 0 {
		k = c
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		e = D
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH == 0 {
		aM = D
		aN = c
		goto v
	}
	e = D
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		l = e
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aY {
		l = e
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	if aZ != 0 {
		l = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = e
	goto b
q:
	if l2 != 2 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	bo = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[39])))
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	bp = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[39])))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	bq = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[39])))
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	br = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[39])))
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aq {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aq + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	g = x
	h = w
	i = y
	j = z
	goto c
r:
	bg = m.G1
	bh = Fn3645(m, l3, l1+l2<<2, b+64, b+96, l2, S, bg+48354)
	a = m.M
	if bh < 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad != 0 {
		p = ad
		goto L
	}
	bi = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[39])))
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	p = o
L:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		r = af
		goto N
	}
	bj = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[39])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
N:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah != 0 {
		t = ah
		goto P
	}
	bk = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[39])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ai + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
P:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aj != 0 {
		v = aj
		goto R
	}
	bl = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[39])))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = u
	v = u
R:
	if 1 < uint32(l2) {
		g = r
		h = p
		i = t
		j = v
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bm == 0 {
		a0 = l2
		goto t
	}
	V = l2 + 1
	if V == 2 {
		g = r
		h = p
		i = t
		j = v
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bn == 0 {
		a0 = V
		goto t
	}
	g = r
	h = p
	i = t
	j = v
	goto c
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	goto r
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto s
v:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	e = aM
	goto d
k:
	aI = m.G1
	Fn3449(m, aI+48241, 647, aI+1025)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		e = 0
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	aL = 0
	if aK != 0 {
		e = aL
		goto d
	}
	aM = aL
	aN = k
	goto v
u:
	bx = *(*int32)(unsafe.Add(a, uint32(B)+152))
	av = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if av != 0 {
		c = av
		goto y
	}
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		k = aw
		goto k
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	k = ay
	goto k
}
func Fn4271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, af, bm, S, T, ag, U, ah, bn, bo, ai, bp, aj, bq, ak int32
	var V, br, E, bs, bt, bu, F, al, am, G, an, W, X, ao, bv, ap int32
	var bw, aq, bx, ar, r, by, as, at, au, bz, bA, bB, H, av, aw, ax int32
	var c, ay, I, j, Y, bC, bD, az, t, e, k, u, v, aA, aB, bE int32
	var Z, bF, w, aC, aD, bG, bH, bI, aE, g, bJ, bK, x, y, aF, aG int32
	var aa, ab, aH, aI, l, o, J, K, aJ, h, aK, aL, aM, aN, z, d int32
	var bL, aO, bM, aP, bN, bO, aQ, aR, aS, aT, bP, ac, bQ, A, aU, aV int32
	var bR, bS, bT, aW, i, bU, bV, B, C, aX, aY, ad, ae, aZ, a0, n int32
	var p, L, N, a1, q, a2, a3, a4, a5, bW, a6, bX, a7, bY, bZ, a8 int32
	var a9, ba, bb, bc, bd, O, P, be, bf, f, bg, s, Q, bh, bi, R int32
	var bj, bk, D int32
	var b0 int64
	_, _, _ = bu, by, bB
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	b0 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	if l3 == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto f
	}
	if S == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 104311
	by = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	as = r + 6360
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 1 {
		goto E
	}
	at = 2
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	if l2 < 1 {
		goto G
	}
	au = r + 30796
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, r+124823, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	ax = m.G1
	Fn4009(m, ax+102743, 282, ax+2358)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		D = s
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bj {
		D = s
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bk
	if bk != 0 {
		D = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	D = s
	goto e
a:
	bg = m.G1
	Fn4009(m, bg+102743, f, bg+2358)
	a = m.M
	s = 0
	goto h
b:
	if t == 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		d = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
	d = k
c:
	bL = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[50])))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if aP == 0 {
		goto J
	}
	bN = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, e, aO, d)
	a = m.M
	aQ = bN
K:
	if 0 <= aQ {
		goto L
	}
	O = 283
	P = d
M:
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		f = O
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bf
	if bf != 0 {
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	f = O
	goto a
j:
	ay = m.G31
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = b + 60
	Y = base.B2i32(c == ay)
	if c == ay {
		t = Y
		e = I
		k = c
		u = j
		v = j
		goto b
	}
	bC = m.G30
	if c == bC {
		t = Y
		e = I
		k = c
		u = j
		v = j
		goto b
	}
	bD = m.G5
	if c == bD {
		t = Y
		e = I
		k = c
		u = j
		v = j
		goto b
	}
	az = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= az {
		t = az
		e = I
		k = c
		u = j
		v = j
		goto b
	}
	f = 283
	goto a
o:
	switch l2 + -1 {
	case 0:
		W = 0
		goto r
	case 1:
		goto N
	default:
		goto B
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
p:
	bn = m.G1
	bo = Fn4222(m, l3, l1+l2<<2, b+56, b+72, l2, S, bn+104311)
	a = m.M
	if bo < 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai != 0 {
		V = ai
		goto O
	}
	bp = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aj {
		goto P
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aj + 1
P:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	V = ak
O:
	if l2 != 0 {
		c = V
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if br != 0 {
		c = V
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 125401
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, E+124823, b+32)
	a = m.M
	goto f
q:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	goto p
A:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	goto q
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ao {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ao + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	if W != 0 {
		c = W
		goto j
	}
	bv = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ap {
		goto T
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ap + 1
T:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ar = b + 60
	t = 0
	e = bx
	k = aq
	u = ar
	v = ar
	goto b
N:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < an {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = an + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	W = G
	goto r
C:
	as = r + 7330
	goto D
E:
	at = 1
	goto F
G:
	au = r + 125401
	goto H
I:
	aB = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[48])))
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[49])))
	bF = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bE, Z, bF)
	a = m.M
	if w == 0 {
		goto V
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		g = w
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aC + 1
	g = w
s:
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = m.G43
	if bJ == bK {
		goto W
	}
	l = 0
	o = g
	J = v
	K = -2147483648
k:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	h = Fn4001(m, o, J, K)
	a = m.M
	if l == aJ {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if h != 0 {
		goto X
	}
	f = 283
	goto a
V:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto u
	}
	bG = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_GivenExceptionMatches(m, aD, bH)
	a = m.M
	if bI != 0 {
		goto Y
	}
	f = 283
	goto a
u:
	aE = Fn4012(m, Z)
	a = m.M
	if aE != 0 {
		g = aE
		goto s
	}
	f = 283
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
W:
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aF + 1
Z:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aG + 1
aa:
	aa = 1
	ab = b + 56
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		l = y
		o = x
		J = ab
		K = aa
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		l = y
		o = x
		J = ab
		K = aa
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = y
	o = x
	J = ab
	K = aa
	goto k
X:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	if z == 1073741823 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		d = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = h
	goto c
J:
	bO = m.Env.PyObject_SetAttr(m, e, aO, d)
	a = m.M
	aQ = bO
	goto K
L:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto v
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aT = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[48])))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[51])))
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bP, ac, bQ)
	a = m.M
	if A == 0 {
		goto ab
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		i = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aU + 1
	i = A
w:
	bU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = m.G43
	if bU == bV {
		goto ac
	}
	n = 0
	p = i
	L = u
	N = -2147483648
m:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	q = Fn4001(m, p, L, N)
	a = m.M
	if n == a1 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if q != 0 {
		goto ad
	}
	f = 284
	goto a
ab:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto y
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aV, bS)
	a = m.M
	if bT != 0 {
		goto ae
	}
	f = 284
	goto a
y:
	aW = Fn4012(m, ac)
	a = m.M
	if aW != 0 {
		i = aW
		goto w
	}
	f = 284
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ac:
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
af:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aY + 1
ag:
	ad = 1
	ae = b + 56
	aZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aZ {
		n = C
		p = B
		L = ae
		N = ad
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		n = C
		p = B
		L = ae
		N = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = C
	p = B
	L = ae
	N = ad
	goto m
ad:
	bW = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[52])))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if a7 == 0 {
		goto ah
	}
	bY = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, e, a6, q)
	a = m.M
	a8 = bY
ai:
	if 0 <= a8 {
		goto aj
	}
	O = 284
	P = q
	goto M
ah:
	bZ = m.Env.PyObject_SetAttr(m, e, a6, q)
	a = m.M
	a8 = bZ
	goto ai
aj:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto z
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		s = bb
		goto h
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = bc + 1
	s = bd
	goto h
}
func Fn4965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, a7, b, g, a8, a9, J, ba, bb, bc, bd, K, w, be, L, bf int32
	var bg, d, r, bh, bi, bj, bk, N, O, P, Q, R, bl, x, bm, l int32
	var S, T, bn, bo, bp, U, i, bq, br, bs, V, bt, W, X, s, y int32
	var bu, bv, bw, Y, Z, bx, by, e, aa, ab, z, ac, bz, bA, bB, n int32
	var ad, A, ae, af, ag, ah, ai, aj, t, ak, al, am, an, ao, h, bC int32
	var bD, B, C, ap, aq, ar, as, j, o, at, au, av, p, aw, ax, ay int32
	var az, aA, aB, aC, aD, D, aE, aF, bE, aG, E, bF, aH, bG, u, aI int32
	var aJ, bH, f, aK, aL, bI, bJ, bK, aM, aN, F, aO, aP, aQ, k, aR int32
	var aS, bL, bM, q, aT, aU, aV, aW, aX, aY, G, aZ, a0, H, a1, bN int32
	var a2, v, a3, a4, c, bO, a5, bP, a6 int32
	I = 0
	a7 = m.G0
	b = a7 - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a8 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	default:
		a6 = I
	}
D:
	m.G0 = b + 16
	return a6
c:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a6 = bP
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4646(m, l0)
	a = m.M
	goto c
a:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bO == 0 {
		goto b
	}
	a5 = m.G1
	Fn4905(m)
	a = m.M
	Fn4633(m, a5+28963, c, a5+2676)
	a = m.M
	goto b
E:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto c
d:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		a2 = H
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a2 = bN
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2
	goto b
l:
	aK = 453
	if f == 0 {
		c = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
G:
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aM = m.Env.PyObject_VectorcallMethod(m, bK, b, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		goto f
	}
	F = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		aP = F
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO
H:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	if aM == 0 {
		c = aK
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aM
	k = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aR + 1
I:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	q = m.Env.PyObject_VectorcallMethod(m, bM, b, int32(-2147483647), aS)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aV = 454
	if q == 0 {
		c = aV
		goto a
	}
	aW = Fn4904(m, l0, q, b+12)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if aW == 1 {
		goto E
	}
	if aW != 0 {
		c = aV
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
J:
	bH = m.Env.PyObject_GetAttr(m, E, aG)
	a = m.M
	f = bH
	goto l
K:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto c
o:
	bE = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[58])))
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aH == 0 {
		goto J
	}
	bG = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, E, aG)
	a = m.M
	f = bG
	goto l
h:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = m.G43
	if bC == bD {
		goto L
	}
	j = 0
	o = h
	at = b + 4
	au = -2147483648
M:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	p = Fn4629(m, o, at, au)
	a = m.M
	if j == av {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	aA = 452
	if p == 0 {
		c = aA
		goto a
	}
	aB = Fn4904(m, l0, p, b+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	if aB == 1 {
		goto K
	}
	if aB != 0 {
		c = aA
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto r
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto o
N:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		c = r
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		c = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = r
	goto a
C:
	if l2 != 0 {
		goto O
	}
	c = 457
	goto a
P:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		goto Q
	}
	bq = m.G1
	br = m.G6
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.Env.PyErr_SetString(m, bs, bq+55529)
	a = m.M
	c = 457
	goto a
B:
	if l2 != 0 {
		goto d
	}
	c = 454
	goto a
A:
	if l2 != 0 {
		goto o
	}
	c = 452
	goto a
z:
	a9 = m.G5
	if l2 == a9 {
		goto R
	}
	J = 440
	if l2 == 0 {
		c = J
		goto a
	}
	ba = m.G1
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+79133)
	a = m.M
	c = J
	goto a
R:
	bd = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[53])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	L = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if L == 0 {
		goto S
	}
	bf = m.T0[L].(func(*base.Module, int32, int32) int32)(m, w, K)
	a = m.M
	d = bf
T:
	r = 451
	if d == 0 {
		c = r
		goto a
	}
	bh = m.G31
	if d == bh {
		goto s
	}
	bi = m.G30
	if d == bi {
		goto s
	}
	bj = m.G5
	if d != bj {
		goto U
	}
s:
	bk = m.G31
	O = base.B2i32(d == bk)
V:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto t
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if O != 0 {
		goto P
	}
	R = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[59])))
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[60])))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bl, x, bm)
	a = m.M
	if l == 0 {
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		h = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = S + 1
	h = l
	goto h
S:
	bg = m.Env.PyObject_GetAttr(m, w, K)
	a = m.M
	d = bg
	goto T
U:
	N = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if N < 0 {
		goto N
	}
	O = N
	goto V
W:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto u
	}
	bn = m.G11
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, T, bo)
	a = m.M
	if bp != 0 {
		goto X
	}
	c = 452
	goto a
u:
	U = Fn4636(m, x)
	a = m.M
	if U != 0 {
		h = U
		goto h
	}
	c = 452
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Q:
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	W = b + 4
	X = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[54])))
	y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55])))
	if y != bu {
		goto Z
	}
	Y = 24
aa:
	Z = *(*int32)(unsafe.Add(a, uint32(s+Y)))
	if Z == 0 {
		goto v
	}
	bx = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, W, -2147483646, 0)
	a = m.M
	e = bx
ab:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aa {
		goto w
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ab
	if ab != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	z = 457
	if e == 0 {
		c = z
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
ac:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	n = m.Env.PyObject_VectorcallMethod(m, bB, b, int32(-2147483646), int32(0))
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto j
	}
	A = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		af = A
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto j
	}
	af = ae
ad:
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if n == 0 {
		c = z
		goto a
	}
	ah = Fn4904(m, l0, n, b+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if ah == 1 {
		goto ae
	}
	if ah != 0 {
		c = z
		goto a
	}
	goto b
v:
	by = m.Env.PyObject_VectorcallDict(m, s, W, int32(-2147483646), int32(0))
	a = m.M
	e = by
	goto ab
Z:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(y)+85)))
	if bv&8 == 0 {
		goto v
	}
	bw = *(*int32)(unsafe.Add(a, uint32(y)+28))
	Y = bw
	goto aa
ae:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto k
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = al
	if al != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto c
O:
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < am {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = am + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
L:
	B = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
ag:
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
ah:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto y
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	j = C
	o = B
	at = b
	au = 1
	goto M
}
func Fn6773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, bb, b, S, T, f, U, F, G, V, H, W, X, Y, bc, bd int32
	var Z, be, aa, bf, ab, q, ac, I, J, ad, bg, ae, af, K, h, i int32
	var bh, bi, bj, bk, ag, L, ah, N, ai, bl, aj, bm, ak, r, c, al int32
	var bn, am, bo, bp, s, an, ao, t, bq, br, bs, ap, aq, ar, bt, O int32
	var bu, k, as, at, bv, bw, bx, au, d, by, bz, P, Q, av, aw, ax int32
	var ay, az, l, j, aA, aB, e, aC, aD, aE, aF, aG, n, bA, bB, u int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, bC, R, v, aS, w int32
	var aT, g, x, aU, aV, y, aW, aX, z, aY, aZ, a0, a1, o, A, bD int32
	var bE, bF, B, a2, a3, C, a4, a5, D, a6, a7, a8, a9, ba, p int32
	var bG, bH int64
	_, _ = bs, bF
	E = 0
	bb = m.G0
	b = bb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = 2
	if S < l2 {
		goto A
	}
	T = S
B:
	f = m.Env.PyTuple_FromArray(m, l1+8, T+-2)
	a = m.M
	if f == 0 {
		p = E
		goto b
	}
	U = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	if l3 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto o
	}
	if F == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
C:
	X = 2
	if l2 < X {
		goto G
	}
	Y = X
H:
	bc = m.G1
	bd = Fn6710(m, l3, l1+l2<<2, b+80, b+64, Y, F, bc+49886)
	a = m.M
	if bd < 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		q = Z
		goto I
	}
	be = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aa {
		goto J
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa + 1
J:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	q = ab
I:
	if 1 < l2 {
		r = q
		goto c
	}
	ac = (2 - l2) & 3
	if ac == 0 {
		K = l2
		goto K
	}
	I = b + 64 + l2<<2
	J = l2
	ad = ac
L:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		o = J
		goto d
	}
	ae = J + 1
	af = ad + -1
	if af != 0 {
		I = I + 4
		J = ae
		ad = af
		goto L
	}
	K = ae
K:
	if uint32(l2+1) < 3 {
		r = q
		goto c
	}
	h = b + 64 + K<<2
	i = K
M:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh == 0 {
		o = i
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bi != 0 {
		goto N
	}
	o = i + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 49886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30796
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, A+124823, b+32)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	ba = m.G1
	Fn6553(m, ba+49853, 459, ba+2799)
	a = m.M
	p = E
b:
	m.G0 = b + 112
	return p
A:
	T = l2
	goto B
O:
	o = i + 2
	goto d
P:
	o = i + 3
	goto d
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= a0 {
		p = g
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		p = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = g
	goto b
f:
	aT = m.G1
	Fn6553(m, aT+49853, w, aT+2799)
	a = m.M
	g = 0
	goto a
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	ar = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[63])))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[64])))
	bu = *(*int32)(unsafe.Add(a, uint32(O)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bt, O, bu)
	a = m.M
	if k == 0 {
		goto R
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		d = k
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = as + 1
	d = k
r:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G43
	if by == bz {
		goto S
	}
	az = b + 84
	l = d
	j = 0
	aA = -2147483648
T:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	e = Fn6546(m, l, az, aA)
	a = m.M
	if j == aB {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if e != 0 {
		goto U
	}
	w = 484
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 49886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30796
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, t+124823, b)
	a = m.M
	goto e
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
W:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bp, b+80, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if s != 0 {
		goto Q
	}
	w = 483
	goto f
n:
	if l2 < 2 {
		goto V
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	bl = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aj {
		goto Z
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = aj + 1
Z:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	r = ak
	goto c
G:
	Y = l2
	goto H
N:
	bj = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bj == 0 {
		goto O
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bk == 0 {
		goto P
	}
	ag = i + 4
	if ag != 2 {
		h = h + 16
		i = ag
		goto M
	}
	r = q
	goto c
R:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto u
	}
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, at, bw)
	a = m.M
	if bx != 0 {
		goto aa
	}
	w = 484
	goto f
u:
	au = Fn6556(m, O)
	a = m.M
	if au != 0 {
		d = au
		goto r
	}
	w = 484
	goto f
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
S:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	az = b + 80
	l = P
	j = Q
	aA = 1
	goto T
U:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
ad:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bB, b+80, int32(-2147483642), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if u == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN <= 1073741823 {
		goto af
	}
	g = e
	goto a
z:
	if 1073741823 < R {
		g = v
		goto a
	}
	aS = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		g = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto a
g:
	aR = m.G1
	Fn6553(m, aR+49853, 485, aR+2799)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	R = bC
	v = 0
	goto z
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto g
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
af:
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	R = aO
	v = e
	goto z
}
func Fn7000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a7, b, S, A, B, T, C, U, D, V, E, a8, a9, ba, bb int32
	var W, bc, bd, be, F, bf, G, X, Y, H, Z, I, aa, bg, ab, bh int32
	var bi, j, bj, ac, ad, bk, bl, bm, ae, bn, q, bo, J, bp, k, af int32
	var ag, bq, br, bs, ah, d, bt, bu, K, L, ai, aj, ak, al, am, l int32
	var g, an, e, ao, ap, aq, ar, as, bv, N, bw, n, at, au, bx, by int32
	var bz, av, c, bA, aw, bB, ax, bC, bD, h, bE, bF, O, P, ay, az int32
	var aA, aB, o, i, aC, aD, r, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, bG, s, Q, aR, aS, f, t, aT, aU, u, aV, aW int32
	var v, aX, aY, aZ, w, bH, bI, bJ, x, a0, a1, y, a2, a3, z, a4 int32
	var a5, a6, p int32
	var bK, bL int64
	_, _, _ = bj, bm, bJ
	R = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bL
	if l3 == R {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
	}
	if A == 0 {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 104787
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 30796
	bj = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	ac = j + 6360
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 2 {
		goto G
	}
	ad = 3
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, j+124823, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a6 = m.G1
	Fn6820(m, a6+104714, 218, a6+1532)
	a = m.M
	p = 0
d:
	m.G0 = b + 96
	return p
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 104787
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 30796
	bH = m.G10
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, w+124823, b+32)
	a = m.M
	goto f
b:
	ae = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[69])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[70])))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bo, J, bp)
	a = m.M
	if k == 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		d = k
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	d = k
s:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G43
	if bt == bu {
		goto J
	}
	am = b + 68
	l = d
	g = 0
	an = -2147483646
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	e = Fn6812(m, l, am, an)
	a = m.M
	if g == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto i
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if e == 0 {
		goto j
	}
	as = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[69])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[71])))
	bw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bv, N, bw)
	a = m.M
	if n == 0 {
		goto L
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		c = n
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	c = n
u:
	bA = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[72])))
	bB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ax == 0 {
		goto M
	}
	bC = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, q, aw)
	a = m.M
	h = bC
N:
	if h == 0 {
		goto O
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bF = m.G43
	if bE == bF {
		goto P
	}
	o = c
	i = 0
	aC = b + 68
	aD = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	r = Fn6812(m, o, aC, aD)
	a = m.M
	if i == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if r == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if aM <= 1073741823 {
		goto R
	}
	f = e
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		p = f
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		p = f
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = f
	goto d
n:
	switch l2 + -2 {
	case 0:
		Y = 1
		goto y
	case 1:
		goto S
	default:
		goto D
	}
o:
	E = 0
	a8 = m.G1
	a9 = Fn6957(m, l3, l1+l2<<2, b+64, E, b+80, l2, A, a8+104787, E)
	a = m.M
	if a9 < E {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ba != 0 {
		goto T
	}
	bb = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < W {
		goto U
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = W + 1
U:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
T:
	if 1 < uint32(l2) {
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if be == 0 {
		aZ = l2
		goto r
	}
	F = l2 + 1
	if F == 2 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b+80+F<<2)))
	if bf == 0 {
		aZ = F
		goto r
	}
	goto b
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto q
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if Y == 0 {
		goto b
	}
	bg = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ab {
		goto aa
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ab + 1
aa:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	goto b
S:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	Y = 0
	goto y
E:
	ac = j + 7330
	goto F
G:
	ad = 2
	goto H
j:
	aS = m.G1
	Fn6820(m, aS+104714, 221, aS+1532)
	a = m.M
	f = 0
	goto e
I:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto ac
	}
	bq = m.G11
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ag, br)
	a = m.M
	if bs == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	ah = Fn6823(m, J)
	a = m.M
	if ah == 0 {
		goto j
	}
	d = ah
	goto s
J:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto z
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	am = b + 64
	l = K
	g = L
	an = 3
	goto K
A:
	if 1073741823 < Q {
		f = s
		goto e
	}
	aR = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		f = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = s
	goto e
a:
	aQ = m.G1
	Fn6820(m, aQ+104714, 222, aQ+1532)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	s = 0
	Q = bG
	goto A
L:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto af
	}
	bx = m.G11
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, au, by)
	a = m.M
	if bz == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	av = Fn6823(m, N)
	a = m.M
	if av == 0 {
		goto a
	}
	c = av
	goto u
M:
	bD = m.Env.PyObject_GetAttr(m, q, aw)
	a = m.M
	h = bD
	goto N
O:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
P:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ay + 1
ag:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
ah:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto B
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	o = O
	i = P
	aC = b + 64
	aD = 3
	goto Q
R:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	s = e
	Q = aN
	goto A
}
func Fn7778(m *base.Module) int32 {
	a := m.M
	var ag, b, D, c, g, ah, ai, aj, ak, al, am, an, E, n, ao, ap int32
	var aq, ar, as, F, d, at, au, av, aw, ax, ay, az, aA, aB, G, o int32
	var aC, aD, aE, aF, aG, H, l, aH, aI, aJ, aK, aL, aM, I, p, aN int32
	var aO, aP, aQ, aR, J, q, aS, aT, aU, aV, aW, K, h, aX, aY, aZ int32
	var a0, a1, a2, a3, L, r, a4, a5, a6, a7, a8, N, i, a9, ba, bb int32
	var bc, bd, be, bf, O, s, bg, bh, bi, bj, bk, P, t, bl, bm, bn int32
	var bo, bp, Q, j, bq, br, bs, bt, bu, bv, R, u, bw, bx, by, bz int32
	var bA, S, v, bB, bC, bD, bE, bF, T, e, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, U, w, bO, bP, bQ, bR, bS, V, f, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, W, x, b1, b2, b3, b4, b5, X, y, b6, b7, b8, b9 int32
	var ca, Y, k, cb, cc, cd, ce, cf, cg, Z, z, ch, ci, cj, ck, cl int32
	var aa, ab, ac, B, ad, C, ae, af, A int32
	var cm, cn int64
	ag = m.G0
	b = ag - 128
	m.G0 = b
	D = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		A = D
		goto b
	}
	g = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	E = Fn7795(m, b+92, b+96, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))) = E
	if E == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[82])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	F = Fn7795(m, b+88, b+96, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91])))
	G = Fn7795(m, b+84, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[92]))) = G
	if G == 0 {
		goto a
	}
	o = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	H = Fn7795(m, b+80, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[96])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	I = Fn7795(m, b+76, b+96, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98]))) = I
	if I == 0 {
		goto a
	}
	p = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	J = Fn7795(m, b+72, b+96, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102]))) = J
	if J == 0 {
		goto a
	}
	q = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[77])))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	K = Fn7795(m, b+68, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	L = Fn7795(m, b+64, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[77])))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113])))
	N = Fn7795(m, b+60, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[114]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	O = Fn7795(m, b+56, b+96, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	P = Fn7795(m, b+52, b+96, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	Q = Fn7795(m, b+48, b+96, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	cm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cm
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	R = Fn7795(m, b+44, b+96, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133]))) = R
	if R == 0 {
		goto a
	}
	u = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[77])))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135])))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[136])))
	S = Fn7795(m, b+40, b+96, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	T = Fn7795(m, b+36, b+96, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	U = Fn7795(m, b+32, b+96, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[77])))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112])))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	V = Fn7795(m, b+28, b+96, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[147]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77])))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	W = Fn7795(m, b+24, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[77])))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[122])))
	X = Fn7795(m, b+20, b+96, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[153]))) = X
	if X == 0 {
		goto a
	}
	y = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[77])))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[125])))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[126])))
	Y = Fn7795(m, b+16, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cn = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cn
	cc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	Z = Fn7795(m, b+12, b+96, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[77])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[136])))
	aa = Fn7795(m, b+8, b+96, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159]))) = aa
	if aa == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		A = 0
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	B = 0
	if ac == B {
		af = B
		goto c
	}
	A = B
b:
	m.G0 = b + 128
	return A
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	A = af
	goto b
a:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		A = D
		goto b
	}
	C = -1
	ae = ad + C
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		A = C
		goto b
	}
	af = C
	goto c
}
func Fn7912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bj, b, bk, Q, R, Y, bl, bm, r, D, bn, bo, bp, E, Z int32
	var c, aa, bq, S, br, w, ab, F, bs, bt, bu, ac, ad, ae, bv, bw int32
	var bx, af, g, by, ag, bz, ah, bA, bB, s, ai, x, aj, ak, al, d int32
	var bC, am, bD, an, bE, bF, e, bG, ao, bH, ap, bI, bJ, f, bK, aq int32
	var bL, ar, bM, bN, h, bO, as, bP, at, bQ, bR, t, T, au, av, aw int32
	var i, bS, ax, bT, ay, bU, bV, u, U, az, aA, aB, y, bW, bX, V int32
	var W, aC, aD, aE, aF, v, z, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, G, H, I, a0, J int32
	var K, L, N, O, j, k, l, n, o, p, q, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, A, bf, B, P, bg, bh, bi int32
	var C int32
	var bY int64
	_, _ = bp, bu
	X = 0
	bj = m.G0
	b = bj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	bk = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bY
	if l3 == X {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 30445
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 125401
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, F+124823, b)
	a = m.M
a:
	bi = m.G1
	Fn7794(m, bi+30349, 68, bi+729)
	a = m.M
	C = 0
d:
	m.G0 = b + 96
	return C
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		C = B
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bg {
		C = B
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bh
	if bh != 0 {
		C = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = B
	goto d
b:
	bf = m.G1
	Fn7794(m, bf+30349, A, bf+729)
	a = m.M
	B = 0
	goto r
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if k == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if l == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if n == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if q == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	if j == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if p == 0 {
		A = o
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		A = o
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		A = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	A = o
	goto b
e:
	j = 0
	k = J
	l = K
	n = L
	o = N
	p = x
	q = O
	goto c
f:
	a0 = 0
	J = G
	K = H
	L = a0
	N = I
	O = a0
	goto e
t:
	aZ = 0
	G = aZ
	H = aZ
	I = ai
	goto f
l:
	A = 69
	goto b
m:
	by = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[163])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ah == 0 {
		goto H
	}
	bA = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	s = bA
I:
	ai = 70
	x = 0
	if s == x {
		goto t
	}
	aj = m.Env.PyObject_Size(m, s)
	a = m.M
	if aj != -1 {
		goto J
	}
	G = s
	H = 0
	I = ai
	goto f
K:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto L
	}
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, ae, bw)
	a = m.M
	if bx == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	af = Fn7797(m, S)
	a = m.M
	if af == 0 {
		goto l
	}
	g = af
	goto m
M:
	if r == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	aa = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[161])))
	S = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[162])))
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bq, S, br)
	a = m.M
	if w == 0 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ab {
		g = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ab + 1
	g = w
	goto m
p:
	if l2 != 1 {
		goto G
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	c = E
	goto n
q:
	bl = m.G1
	bm = Fn7905(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bl+30445)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm < 0 {
		goto M
	}
	if l2 != 0 {
		c = r
		goto n
	}
	if r != 0 {
		c = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 30445
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 125401
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, D+124823, b+32)
	a = m.M
	goto a
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Y {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Y + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto q
H:
	bB = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	s = bB
	goto I
J:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	d = m.Env.PyLong_FromSsize_t(m, aj)
	a = m.M
	if d == 0 {
		goto t
	}
	bC = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[164])))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if an == 0 {
		goto P
	}
	bE = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	e = bE
Q:
	if e != 0 {
		goto R
	}
	G = d
	H = 0
	I = 71
	goto f
P:
	bF = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	e = bF
	goto Q
R:
	bG = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[165])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ap == 0 {
		goto S
	}
	bI = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	f = bI
T:
	if f != 0 {
		goto U
	}
	G = d
	H = e
	I = 72
	goto f
S:
	bJ = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	f = bJ
	goto T
U:
	bK = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[166])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ar == 0 {
		goto V
	}
	bM = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	h = bM
W:
	if h != 0 {
		goto X
	}
	J = d
	K = e
	L = f
	N = 73
	O = 0
	goto e
V:
	bN = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	h = bN
	goto W
X:
	bO = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[167])))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if at == 0 {
		goto Y
	}
	bQ = m.T0[at].(func(*base.Module, int32, int32) int32)(m, c, as)
	a = m.M
	t = bQ
Z:
	T = 74
	if t == 0 {
		J = d
		K = e
		L = f
		N = T
		O = h
		goto e
	}
	au = m.Env.PyObject_Size(m, t)
	a = m.M
	if au == -1 {
		j = t
		k = d
		l = e
		n = f
		o = T
		p = x
		q = h
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	i = m.Env.PyLong_FromSsize_t(m, au)
	a = m.M
	if i == 0 {
		J = d
		K = e
		L = f
		N = T
		O = h
		goto e
	}
	bS = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[168])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if ay == 0 {
		goto aa
	}
	bU = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	u = bU
ab:
	U = 75
	if u == 0 {
		j = i
		k = d
		l = e
		n = f
		o = U
		p = x
		q = h
		goto c
	}
	az = m.Env.PyObject_Size(m, u)
	a = m.M
	if az != -1 {
		goto ac
	}
	j = i
	k = d
	l = e
	n = f
	o = U
	p = u
	q = h
	goto c
Y:
	bR = m.Env.PyObject_GetAttr(m, c, as)
	a = m.M
	t = bR
	goto Z
aa:
	bV = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	u = bV
	goto ab
ac:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	y = m.Env.PyLong_FromSsize_t(m, az)
	a = m.M
	if y == 0 {
		j = i
		k = d
		l = e
		n = f
		o = U
		p = x
		q = h
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bX = m.G43
	if bW == bX {
		goto ad
	}
	v = 0
	z = g
	aG = b + 64 | 4
	aH = -2147483642
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	aI = Fn7787(m, z, aG, aH)
	a = m.M
	if v == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto o
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto A
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
D:
	if aI != 0 {
		B = aI
		goto r
	}
	goto l
ad:
	V = *(*int32)(unsafe.Add(a, uint32(g)+8))
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto E
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	v = W
	z = V
	aG = b + 64
	aH = 7
	goto ae
}
func Fn8367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, p, bc, K, L, V, N, W, bd, be, X, bf, Y, bg, Z int32
	var q, aa, bh, ab, bi, ac, r, ad, bj, ae, bk, af, s, ag, bl, ah int32
	var bm, ai, t, bn, O, bo, P, aj, Q, ak, bp, g, bq, al, br, am int32
	var bs, bt, bu, an, bv, ao, R, u, bw, bx, by, h, i, j, k, ap int32
	var v, S, T, aq, bz, ar, as, d, bA, bB, at, au, av, aw, c, ax int32
	var ay, az, aA, aB, aC, bC, l, bD, bE, bF, bG, bH, w, aD, aE, n int32
	var aF, aG, aH, aI, aJ, aK, e, x, aL, aM, y, aN, aO, z, aP, aQ int32
	var A, aR, aS, B, aT, aU, C, aV, aW, aX, D, bI, bJ, bK, E, aY int32
	var aZ, F, a0, a1, G, a2, a3, H, a4, a5, I, a6, a7, J, a8, a9 int32
	var ba, o int32
	var U, bL, bM, bN, f int64
	_, _, _ = by, bA, bK
	bb = m.G0
	b = bb - 128
	m.G0 = b
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	p = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bL = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bN
	if l3 == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45534
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30796
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, u+124823, b)
	a = m.M
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if J == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	ba = m.G1
	Fn8198(m, ba+45506, 100, ba+1478)
	a = m.M
	o = 0
b:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 45534
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30796
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, D+124823, b+32)
	a = m.M
	goto e
c:
	ap = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[173])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[174])))
	if aq < 1 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bz != 60 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[174]))) = as
	d = *(*int32)(unsafe.Add(a, uint32(ar+974228+as<<2)+1412))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	bA = m.Env.PyObject_Init(m, d, v)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = h
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
F:
	bC = m.G2
	l = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	w = Fn8370(m, bD, bC+5167, bE, c, bF, bG, bH)
	a = m.M
	if w == 0 {
		n = c
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		e = w
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE == 0 {
		aJ = w
		aK = c
		goto v
	}
	e = w
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto m
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if C == 0 {
		o = e
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		o = e
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = e
	goto b
q:
	if l2 != 2 {
		goto y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	bp = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bp)))
	if g < 1073741824 {
		goto I
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bq
J:
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
w:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = m.G31
	an = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < an {
		goto K
	}
	bv = m.G31
	*(*int32)(unsafe.Add(a, uint32(bv))) = an + 1
K:
	ao = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	R = m.G5
	h = R
	i = R
	j = R
	k = ao
	goto c
r:
	bd = m.G1
	be = Fn8368(m, l3, l1+l2<<2, b+64, b+96, l2, K, bd+45534)
	a = m.M
	if be < 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X != 0 {
		q = X
		goto L
	}
	bf = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Y {
		goto M
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = Y + 1
M:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	q = Z
L:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aa != 0 {
		r = aa
		goto N
	}
	bh = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ab {
		goto O
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ab + 1
O:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	r = ac
N:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ad != 0 {
		s = ad
		goto P
	}
	bj = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ae {
		goto Q
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = ae + 1
Q:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	s = af
P:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ag != 0 {
		t = ag
		goto R
	}
	bl = m.G31
	ah = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ah {
		goto S
	}
	bm = m.G31
	*(*int32)(unsafe.Add(a, uint32(bm))) = ah + 1
S:
	ai = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	t = ai
R:
	if 1 < uint32(l2) {
		h = q
		i = s
		j = r
		k = t
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn == 0 {
		aX = l2
		goto t
	}
	O = l2 + 1
	if O == 2 {
		h = q
		i = s
		j = r
		k = t
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if bo == 0 {
		aX = O
		goto t
	}
	h = q
	i = s
	j = r
	k = t
	goto c
s:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto r
x:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto s
V:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am
	if 1073741821 < g {
		goto w
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = g + 3
	goto w
I:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	if g != 1073741823 {
		goto V
	}
	goto J
v:
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	e = aJ
	goto d
k:
	aF = m.G1
	Fn8198(m, aF+45506, 100, aF+1478)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		e = 0
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = 0
	if aH != 0 {
		e = aI
		goto d
	}
	aJ = aI
	aK = n
	goto v
u:
	bB = *(*int32)(unsafe.Add(a, uint32(v)+152))
	at = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, v, 0)
	a = m.M
	if at != 0 {
		c = at
		goto z
	}
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		n = au
		goto k
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	n = aw
	goto k
}
func Fn9687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a9, b, j, N, ba, O, X, P, Y, Q, bb, bc, Z, bd, k int32
	var aa, l, ab, n, ac, o, ad, be, p, ae, q, af, bf, r, ag, s int32
	var bg, R, bh, S, bi, bj, bk, bl, t, bm, bn, bo, ah, u, bp, bq int32
	var br, v, ai, bs, bt, bu, bv, bw, w, aj, ak, x, al, am, y, an int32
	var ao, z, ap, aq, A, ar, as, B, at, au, C, av, aw, ax, ay, D int32
	var T, U, az, bx, aA, aB, d, by, bz, aC, aD, aE, aF, c, aG, aH int32
	var aI, aJ, aK, aL, aM, bA, g, bB, bC, bD, bE, bF, E, aN, aO, h int32
	var aP, aQ, aR, aS, aT, aU, e, F, aV, aW, G, aX, aY, H, aZ, a0 int32
	var I, a1, a2, J, a3, a4, K, a5, a6, L, a7, a8, i int32
	var V, bG, bH, bI, bJ, f int64
	_, _, _, _, _ = bl, bo, br, bw, by
	W = 0
	a9 = m.G0
	b = a9 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	j = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	if l3 == W {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t + 87938
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t + 30796
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, t+124823, b+16)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		goto e
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = am
	if am != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if A == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if B == 0 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < at {
		goto i
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if C == 0 {
		goto j
	}
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto j
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	ax = m.G1
	Fn9193(m, ax+87904, 1520, ax+967)
	a = m.M
	i = 0
c:
	m.G0 = b + 160
	return i
A:
	ay = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[185])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	U = *(*int32)(unsafe.Add(a, uint32(b)+128))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[186])))
	if az < 1 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bx != 48 {
		goto v
	}
	aA = m.G1
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[186]))) = aB
	d = *(*int32)(unsafe.Add(a, uint32(aA+981428+aB<<2)+uint32(_consts[187])))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	by = m.Env.PyObject_Init(m, d, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
B:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = T
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aH {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aK + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aL + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aM + 1
I:
	bA = m.G2
	g = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192])))
	E = Fn9518(m, bB, bA+5792, bC, c, bD, bE, bF)
	a = m.M
	if E == 0 {
		h = c
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		e = E
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO == 0 {
		aT = E
		aU = c
		goto w
	}
	e = E
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if F == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if G == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto m
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if H == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if I == 0 {
		goto o
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J == 0 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if K == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if L == 0 {
		i = e
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		i = e
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i = e
	goto c
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
r:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v != 0 {
		goto A
	}
	ai = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai + 87938
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, ai+115467, b+48)
	a = m.M
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u + 87938
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u + 30796
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, u+124823, b+64)
	a = m.M
	goto a
s:
	if l2 != 2 {
		goto z
	}
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 87938
	bi = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, S+115467, b)
	a = m.M
	goto a
t:
	Q = 0
	bb = m.G1
	bc = Fn9492(m, l3, l1+l2<<2, b+96, Q, b+128, l2, N, bb+87938, Q)
	a = m.M
	if bc < Q {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if Z != 0 {
		l = Z
		goto J
	}
	bd = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[193])))
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	l = k
J:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ab != 0 {
		o = ab
		goto L
	}
	n = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	o = n
L:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ad != 0 {
		q = ad
		goto N
	}
	be = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[193])))
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	q = p
N:
	af = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if af != 0 {
		s = af
		goto P
	}
	bf = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[193])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = r
	s = r
P:
	if 2 <= uint32(l2) {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if bg == 0 {
		ah = l2
		goto x
	}
	R = l2 + 1
	if R == 2 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b+128+R<<2)))
	if bh != 0 {
		goto r
	}
	ah = R
	goto x
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	goto t
y:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	goto u
w:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	e = aT
	goto d
k:
	aP = m.G1
	Fn9193(m, aP+87904, 1520, aP+967)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		e = 0
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	aS = 0
	if aR != 0 {
		e = aS
		goto d
	}
	aT = aS
	aU = h
	goto w
v:
	bz = *(*int32)(unsafe.Add(a, uint32(D)+152))
	aC = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if aC != 0 {
		c = aC
		goto B
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		h = aD
		goto k
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	h = aF
	goto k
}
func Fn13056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, be, b, V, G, H, W, I, X, bf, bg, Y, bh, Z, bi, aa int32
	var J, ab, bj, t, ac, K, bk, u, bl, bm, bn, v, ad, ae, w, af int32
	var L, N, ag, bo, ah, bp, ai, aj, bq, x, ak, O, P, al, br, bs int32
	var Q, bt, p, am, o, bu, an, ao, ap, bv, bw, bx, y, aq, ar, z int32
	var as, at, au, av, by, bz, bA, aw, f, bB, ax, bC, ay, bD, bE, c int32
	var az, aA, aB, bF, R, bG, q, aC, aD, bH, bI, bJ, aE, g, bK, aF int32
	var bL, aG, bM, bN, d, aH, aI, bO, bP, S, T, aJ, aK, aL, aM, h int32
	var e, aN, aO, bQ, n, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, A int32
	var aZ, a0, B, U, a1, a2, i, k, j, a3, a4, a5, a6, l, a7, r int32
	var C, a8, a9, D, ba, bb, E, bc, bd, s int32
	var bR, bS int64
	_, _, _ = bn, bu, bx
	F = 0
	be = m.G0
	b = be - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	V = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bS
	if l3 == F {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto e
	}
	if G == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 83768
	bu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	an = o + 6360
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 1 {
		goto G
	}
	ao = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	if l2 < 1 {
		goto I
	}
	ap = o + 30796
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, o+124823, b)
	a = m.M
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	au = m.G1
	Fn12972(m, au+83761, 384, au+3058)
	a = m.M
	s = 0
d:
	m.G0 = b + 112
	return s
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		s = r
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		s = r
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		s = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = r
	goto d
a:
	a7 = m.G1
	Fn12972(m, a7+83761, l, a7+3058)
	a = m.M
	r = 0
	goto p
j:
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[199])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ay == 0 {
		goto K
	}
	bD = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	c = bD
L:
	if c != 0 {
		goto M
	}
	B = f
	U = 395
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	if c == 0 {
		l = U
		goto a
	}
	i = 0
	k = c
	j = U
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto r
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if i == 0 {
		l = j
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		l = j
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		l = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	l = j
	goto a
O:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto s
	}
	by = m.G11
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, av, bz)
	a = m.M
	if bA != 0 {
		goto P
	}
	l = 395
	goto a
k:
	al = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[197])))
	Q = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[198])))
	bt = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bs, Q, bt)
	a = m.M
	if p == 0 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		f = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	f = p
	goto j
m:
	switch l2 + -1 {
	case 0:
		L = F
		goto t
	case 1:
		goto Q
	default:
		goto D
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
n:
	bf = m.G1
	bg = Fn13018(m, l3, l1+l2<<2, b+80, b+64, l2, G, bf+83768)
	a = m.M
	if bg < 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		J = Y
		goto R
	}
	bh = m.G30
	Z = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Z {
		goto S
	}
	bi = m.G30
	*(*int32)(unsafe.Add(a, uint32(bi))) = Z + 1
S:
	aa = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	J = aa
R:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab != 0 {
		K = ab
		goto T
	}
	bj = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[196])))
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	K = t
T:
	if l2 != 0 {
		O = J
		P = K
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk != 0 {
		O = J
		P = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 83768
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125401
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, u+124823, b+32)
	a = m.M
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto n
C:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto o
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	if L != 0 {
		aj = L
		goto Y
	}
	bo = m.G30
	ah = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ah {
		goto Z
	}
	bp = m.G30
	*(*int32)(unsafe.Add(a, uint32(bp))) = ah + 1
Z:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aj = ai
Y:
	bq = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[196])))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	O = aj
	P = x
	goto k
Q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	L = w
	goto t
E:
	an = o + 7330
	goto F
G:
	ao = 1
	goto H
I:
	ap = o + 125401
	goto J
s:
	aw = Fn12978(m, Q)
	a = m.M
	if aw != 0 {
		f = aw
		goto j
	}
	l = 395
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
K:
	bE = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	c = bE
	goto L
M:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aB = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[197])))
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[198])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bF, R, bG)
	a = m.M
	if q == 0 {
		goto ac
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		g = q
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aC + 1
	g = q
v:
	bK = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[200])))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aG == 0 {
		goto ad
	}
	bM = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, g, aF)
	a = m.M
	d = bM
ae:
	if d != 0 {
		goto af
	}
	B = g
	U = 396
	goto N
w:
	i = 0
	k = c
	j = 396
	goto b
ac:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto ag
	}
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, aD, bI)
	a = m.M
	if bJ == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aE = Fn12978(m, R)
	a = m.M
	if aE == 0 {
		goto w
	}
	g = aE
	goto v
ad:
	bN = m.Env.PyObject_GetAttr(m, g, aF)
	a = m.M
	d = bN
	goto ae
af:
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bP = m.G43
	if bO == bP {
		goto ah
	}
	h = c
	e = 0
	aN = b + 80 | 4
	aO = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bQ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[201])))
	if n == 0 {
		goto aj
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aP + 1
ak:
	aQ = m.Env.PyObject_Vectorcall(m, h, aN, aO, n)
	a = m.M
	if e == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if aQ != 0 {
		r = aQ
		goto p
	}
	l = 395
	goto a
ah:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ + 1
al:
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aK + 1
am:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	h = S
	e = T
	aN = b + 80
	aO = 2
	goto ai
aj:
	A = 395
	if e == 0 {
		i = d
		k = h
		j = A
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		i = d
		k = h
		j = A
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		i = d
		k = h
		j = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = d
	k = h
	j = A
	goto b
}
