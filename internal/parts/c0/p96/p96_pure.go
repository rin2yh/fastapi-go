//go:build !arm64 && !amd64

package p96

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p95"
	"unsafe"
)

func Fn822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 76558
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+76451, 4268, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 76558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+76451, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+76558, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+76558, K)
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
	an = Fn410(m, U)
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
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 56803
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+56750, 4305, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 56803
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+56750, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+56803, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+56803, K)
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
	an = Fn410(m, U)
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
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 86380
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+86330, 4821, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 86380
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+86330, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+86380, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+86380, K)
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
	an = Fn410(m, U)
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[8])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 35342
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+35293, 4867, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 35342
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+35293, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+35342, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+35342, K)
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
	an = Fn410(m, U)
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[9])))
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
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 33666
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+33616, 4894, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 33666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+33616, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+33666, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+33666, K)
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
	an = Fn410(m, U)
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[10])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+4658, 4921, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 4700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+4658, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+4700, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+4700, K)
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
	an = Fn410(m, U)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 64796
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+64750, 4948, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 64796
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+64750, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+64796, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+64796, K)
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
	an = Fn410(m, U)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 51124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+51082, 4965, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 51124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+51082, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+51124, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+51124, K)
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
	an = Fn410(m, U)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 64850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+64804, 4992, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 64850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+64804, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+64850, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+64850, K)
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
	an = Fn410(m, U)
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
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 84486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+84436, 5098, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 84486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+84436, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+84486, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+84486, K)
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
	an = Fn410(m, U)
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
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 66724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+66677, 5304, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 66724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+66677, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+66724, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+66724, K)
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
	an = Fn410(m, U)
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
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 41940
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+41887, 5408, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 41940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+41887, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+41940, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+41940, K)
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
	an = Fn410(m, U)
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
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 71047
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+71002, 5442, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 71047
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+71002, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+71047, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+71047, K)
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
	an = Fn410(m, U)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 92882
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+92837, 5495, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 92882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+92837, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+92882, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+92882, K)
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
	an = Fn410(m, U)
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
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 14495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 30434
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+123345, b)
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
	Fn388(m, a5+14451, 5514, a5+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 14495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+123345, b+32)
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
	Fn388(m, aQ+14451, l, aQ+2422)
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
	bd = Fn524(m, l3, Z, b+64, P, b+80, l2, x, bc+14495, P)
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
	a8 = Fn524(m, l3, Z, b+64, K, b+80, l2, x, a7+14495, K)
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
	an = Fn410(m, U)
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
func Fn3692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	bF = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 47716
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, A+123345, b)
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
	Fn3437(m, bd+47603, 647, bd+1025)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 47716
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30434
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, K+123345, b+32)
	a = m.M
	goto e
c:
	ar = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	if as < 1 {
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bv != 60 {
		goto u
	}
	at = m.G1
	au = as + -1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[27]))) = au
	d = *(*int32)(unsafe.Add(a, uint32(at+926020+au<<2)+2420))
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
	bz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	bA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	aF = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	D = Fn3643(m, bz, by+2110, bA, c, aF, aF, bB)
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
	w = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[25])))
	an = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < an {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = an + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	bp = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[25])))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	bq = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[25])))
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ap + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	br = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[25])))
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
	bh = Fn3632(m, l3, l1+l2<<2, b+64, b+96, l2, S, bg+47716)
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
	o = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[25])))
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
	q = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[25])))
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
	s = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[25])))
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
	u = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[25])))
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
	Fn3437(m, aI+47603, 647, aI+1025)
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
func Fn4256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	b0 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 103078
	by = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	as = r + 6331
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
	au = r + 30434
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = au
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, r+123345, b)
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
	Fn3995(m, ax+101549, 282, ax+2329)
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
	Fn3995(m, bg+101549, f, bg+2329)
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
	aO = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[36])))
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
	bo = Fn4207(m, l3, l1+l2<<2, b+56, b+72, l2, S, bn+103078)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 123923
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, E+123345, b+32)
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
	as = r + 7301
	goto D
E:
	at = 1
	goto F
G:
	au = r + 123923
	goto H
I:
	aB = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[34])))
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[35])))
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
	h = Fn3987(m, o, J, K)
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
	aE = Fn3998(m, Z)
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
	bP = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[34])))
	ac = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[37])))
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
	q = Fn3987(m, p, L, N)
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
	aW = Fn3998(m, ac)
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
	a6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[38])))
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
func Fn4732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4420(m, l0)
	a = m.M
	goto c
a:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bO == 0 {
		goto b
	}
	a5 = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, a5+70611, c, a5+2647)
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
	aK = 425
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[42])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[43])))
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
	aV = 426
	if q == 0 {
		c = aV
		goto a
	}
	aW = Fn4677(m, l0, q, b+12)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[44])))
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
	p = Fn4403(m, o, at, au)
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
	aA = 424
	if p == 0 {
		c = aA
		goto a
	}
	aB = Fn4677(m, l0, p, b+12)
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
	c = 429
	goto a
P:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i != 0 {
		goto Q
	}
	bq = m.G1
	br = m.G6
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.Env.PyErr_SetString(m, bs, bq+54851)
	a = m.M
	c = 429
	goto a
B:
	if l2 != 0 {
		goto d
	}
	c = 426
	goto a
A:
	if l2 != 0 {
		goto o
	}
	c = 424
	goto a
z:
	a9 = m.G5
	if l2 == a9 {
		goto R
	}
	J = 411
	if l2 == 0 {
		c = J
		goto a
	}
	ba = m.G1
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+78268)
	a = m.M
	c = J
	goto a
R:
	bd = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[39])))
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
	r = 423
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
	bl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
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
	c = 424
	goto a
u:
	U = Fn4410(m, x)
	a = m.M
	if U != 0 {
		h = U
		goto h
	}
	c = 424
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
	s = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[41])))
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
	z = 429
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[42])))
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
	ah = Fn4677(m, l0, n, b+12)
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
func Fn4738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4420(m, l0)
	a = m.M
	goto c
a:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bO == 0 {
		goto b
	}
	a5 = m.G1
	Fn4678(m)
	a = m.M
	Fn4407(m, a5+28607, c, a5+2647)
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
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[47])))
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
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[43])))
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
	aW = Fn4677(m, l0, q, b+12)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[44])))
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
	p = Fn4403(m, o, at, au)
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
	aB = Fn4677(m, l0, p, b+12)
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
	m.Env.PyErr_SetString(m, bs, bq+54851)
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
	m.Env.PyErr_SetString(m, bc, ba+78268)
	a = m.M
	c = J
	goto a
R:
	bd = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[39])))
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
	bl = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[46])))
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
	U = Fn4410(m, x)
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
	s = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[41])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[47])))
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
	ah = Fn4677(m, l0, n, b+12)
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
func Fn7539(m *base.Module) int32 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	E = Fn7556(m, b+92, b+96, al, am, an, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))) = E
	if E == 0 {
		goto a
	}
	n = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	as = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	F = Fn7556(m, b+88, b+96, aq, ar, as, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	G = Fn7556(m, b+84, b+96, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67]))) = G
	if G == 0 {
		goto a
	}
	o = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58])))
	H = Fn7556(m, b+80, b+96, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[72])))
	I = Fn7556(m, b+76, b+96, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73]))) = I
	if I == 0 {
		goto a
	}
	p = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	J = Fn7556(m, b+72, b+96, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77]))) = J
	if J == 0 {
		goto a
	}
	q = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52])))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[79])))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[80])))
	K = Fn7556(m, b+68, b+96, aU, aV, aW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[81]))) = K
	if K == 0 {
		goto a
	}
	h = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	L = Fn7556(m, b+64, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))) = L
	if L == 0 {
		goto a
	}
	r = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	N = Fn7556(m, b+60, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[89]))) = N
	if N == 0 {
		goto a
	}
	i = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[94])))
	O = Fn7556(m, b+56, b+96, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95]))) = O
	if O == 0 {
		goto a
	}
	s = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[75])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	P = Fn7556(m, b+52, b+96, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98]))) = P
	if P == 0 {
		goto a
	}
	t = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	Q = Fn7556(m, b+48, b+96, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	cm = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cm
	br = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	R = Fn7556(m, b+44, b+96, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108]))) = R
	if R == 0 {
		goto a
	}
	u = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52])))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	S = Fn7556(m, b+40, b+96, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112]))) = S
	if S == 0 {
		goto a
	}
	v = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52])))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	T = Fn7556(m, b+36, b+96, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115]))) = T
	if T == 0 {
		goto a
	}
	e = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	U = Fn7556(m, b+32, b+96, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	bR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[87])))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[121])))
	V = Fn7556(m, b+28, b+96, bQ, bR, bS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	W = Fn7556(m, b+24, b+96, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[75])))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	X = Fn7556(m, b+20, b+96, b3, b4, b5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[128]))) = X
	if X == 0 {
		goto a
	}
	y = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	Y = Fn7556(m, b+16, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[130]))) = Y
	if Y == 0 {
		goto a
	}
	k = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cn = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = cn
	cc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	cf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	cg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	Z = Fn7556(m, b+12, b+96, ce, cf, cg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))) = Z
	if Z == 0 {
		goto a
	}
	z = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[110])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111])))
	aa = Fn7556(m, b+8, b+96, cj, ck, cl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[134]))) = aa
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
func Fn8125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bL = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30434
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, u+123345, b)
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
	Fn7957(m, ba+44993, 100, ba+1478)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 45021
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30434
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, D+123345, b+32)
	a = m.M
	goto e
c:
	ap = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[139])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[140])))
	if aq < 1 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bz != 60 {
		goto u
	}
	ar = m.G1
	as = aq + -1
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[140]))) = as
	d = *(*int32)(unsafe.Add(a, uint32(ar+956708+as<<2)+1412))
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
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	w = Fn8128(m, bD, bC+5012, bE, c, bF, bG, bH)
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
	be = Fn8126(m, l3, l1+l2<<2, b+64, b+96, l2, K, bd+45021)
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
	Fn7957(m, aF+44993, 100, aF+1478)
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
func Fn9164(m *base.Module, l0 int32) {
	a := m.M
	var bd, be, bf, bg, bh, bi, bj, b, P, Q, c, R, S, d, T, U int32
	var e, V, W, f, X, Y, g, Z, aa, h, ab, ac, i, ad, ae, j int32
	var af, ag, k, ah, ai, l, aj, ak, n, al, am, o, an, ao, p, ap int32
	var aq, q, ar, as, r, at, au, s, av, aw, t, ax, ay, u, az, aA int32
	var v, aB, aC, w, aD, aE, x, aF, aG, y, aH, aI, z, aJ, aK, A int32
	var aL, aM, B, aN, aO, C, aP, aQ, D, aR, aS, E, aT, aU, F, aV int32
	var aW, G, aX, aY, H, aZ, a0, I, a1, a2, J, a3, a4, K, a5, a6 int32
	var L, a7, a8, N, a9, ba, bk, bb, O, bl, bc, bm int32
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+196))
	if be == 0 {
		goto a
	}
	bf = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if bf != 0 {
		goto a
	}
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+24))
	if bi != bg+5583 {
		goto a
	}
	bj = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if bj != 0 {
		goto M
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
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
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto f
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	if Y != 0 {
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
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto g
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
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
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto h
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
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
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto i
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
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
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto j
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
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
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto k
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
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
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto l
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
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
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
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
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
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
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto o
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if K == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
J:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if L == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if N == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		goto L
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	bk = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[146])))
	if 7 < O {
		goto N
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	if bl != 168 {
		goto N
	}
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[146]))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(bc+963908+O<<2)+uint32(_consts[147]))) = l0
	return
M:
	return
N:
	bm = *(*int32)(unsafe.Add(a, uint32(bb)+160))
	m.T0[bm].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto M
}
func Fn9446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, r, bc, J, K, Z, L, aa, N, ab, O, bd, be, ac, bf int32
	var ad, bg, ae, j, af, bh, ag, bi, ah, k, ai, bj, aj, bk, ak, l int32
	var bl, P, bm, Q, bn, R, al, S, am, T, an, bo, i, bp, ao, bq int32
	var ap, br, s, t, bs, bt, bu, f, g, h, aq, u, U, V, W, ar int32
	var bv, as, at, d, bw, bx, au, av, aw, ax, c, ay, az, aA, aB, aC int32
	var aD, by, n, bz, bA, bB, bC, bD, v, aE, aF, o, aG, aH, aI, aJ int32
	var aK, aL, e, w, aM, aN, x, aO, aP, y, aQ, aR, z, aS, aT, A int32
	var aU, aV, B, aW, aX, X, C, bE, bF, bG, D, aY, aZ, E, a0, a1 int32
	var F, a2, a3, G, a4, a5, H, a6, a7, I, a8, a9, ba, p int32
	var Y, bH, bI, bJ, q int64
	_, _, _ = bu, bw, bG
	bb = m.G0
	b = bb - 128
	m.G0 = b
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	r = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bH = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bJ
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 17891
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, t+123345, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto f
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	ba = m.G1
	Fn8947(m, ba+17857, 1685, ba+967)
	a = m.M
	p = 0
c:
	m.G0 = b + 128
	return p
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if D == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aZ
	if aZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 17891
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, C+123345, b+32)
	a = m.M
	goto e
a:
	aq = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[152])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	W = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[153])))
	if ar < 1 {
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bv != 40 {
		goto v
	}
	as = m.G1
	at = ar + -1
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[153]))) = at
	d = *(*int32)(unsafe.Add(a, uint32(as+963908+at<<2)+uint32(_consts[154])))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(d))) = q
	bw = m.Env.PyObject_Init(m, d, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < az {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = az + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
G:
	by = m.G2
	n = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[158])))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	v = Fn9271(m, bz, by+5635, bA, c, bB, bC, bD)
	a = m.M
	if v == 0 {
		o = c
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		e = v
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF == 0 {
		aK = v
		aL = c
		goto w
	}
	e = v
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto o
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto p
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto p
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto q
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if B == 0 {
		p = e
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		p = e
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		p = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	p = e
	goto c
r:
	if l2 != 3 {
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	bo = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	if i < 1073741824 {
		goto K
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
L:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
x:
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	f = s
	g = s
	h = s
	goto a
s:
	O = 0
	bd = m.G1
	be = Fn9245(m, l3, l1+l2<<2, b+64, O, b+96, l2, J, bd+17891, O)
	a = m.M
	if be < O {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		j = ac
		goto M
	}
	bf = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ad {
		goto N
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	j = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != 0 {
		k = af
		goto O
	}
	bh = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ag {
		goto P
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = ag + 1
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	k = ah
O:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai != 0 {
		l = ai
		goto Q
	}
	bj = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < aj {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = aj + 1
R:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	l = ak
Q:
	if 2 < uint32(l2) {
		f = l
		g = j
		h = k
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bl != 0 {
		goto S
	}
	X = l2
	goto k
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto t
y:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto u
S:
	P = l2 + 1
	if P == 3 {
		f = l
		g = j
		h = k
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bm == 0 {
		X = P
		goto k
	}
	Q = l2 + 2
	if Q == 3 {
		f = l
		g = j
		h = k
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+Q<<2)))
	if bn == 0 {
		X = Q
		goto k
	}
	f = l
	g = j
	h = k
	goto a
W:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	if 1073741821 < i {
		goto x
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = i + 3
	goto x
K:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	if i != 1073741823 {
		goto W
	}
	goto L
w:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	e = aK
	goto d
l:
	aG = m.G1
	Fn8947(m, aG+17857, 1685, aG+967)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		e = 0
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	aJ = 0
	if aI != 0 {
		e = aJ
		goto d
	}
	aK = aJ
	aL = o
	goto w
v:
	bx = *(*int32)(unsafe.Add(a, uint32(u)+152))
	au = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if au != 0 {
		c = au
		goto A
	}
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		o = av
		goto l
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	o = ax
	goto l
}
func Fn11050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, a7, b, S, T, h, U, a8, F, G, V, H, W, X, Y, a9 int32
	var ba, Z, I, J, aa, bb, ab, ac, K, q, r, bc, bd, be, bf, ad int32
	var L, ae, N, af, z, bg, bh, bi, bj, ag, O, i, bk, ah, bl, bm int32
	var f, bn, ai, bo, aj, bp, bq, e, ak, al, l, am, an, c, ao, ap int32
	var d, br, aq, bs, ar, bt, bu, n, bv, bw, bx, as, at, by, au, P int32
	var bz, bA, av, bB, bC, bD, bE, aw, A, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, g, j, k, aK, aL, t, u, aM, aN, o int32
	var p, aO, aP, aQ, aR, aS, Q, aT, v, w, aU, aV, s, B, aW, aX int32
	var aY, aZ, x, C, bF, bG, bH, D, a0, a1, E, a2, a3, a4, a5, a6 int32
	var y int32
	var bI int64
	_, _ = bi, bH
	R = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = 2
	if S < l2 {
		goto A
	}
	T = S
B:
	h = m.Env.PyTuple_FromArray(m, l1+8, T+-2)
	a = m.M
	if h == 0 {
		y = R
		goto b
	}
	U = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bI = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bI
	if l3 == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto m
	}
	if F == 0 {
		goto l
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
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
C:
	X = 2
	if l2 < X {
		goto G
	}
	Y = X
H:
	a9 = m.G1
	ba = Fn10947(m, l3, l1+l2<<2, b+56, b+72, Y, F, a9+49160)
	a = m.M
	if ba < 0 {
		goto m
	}
	if 1 < l2 {
		goto c
	}
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto I
	}
	I = b + 72 + l2<<2
	J = l2
	aa = Z
J:
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if bb == 0 {
		x = J
		goto d
	}
	ab = J + 1
	ac = aa + -1
	if ac != 0 {
		I = I + 4
		J = ab
		aa = ac
		goto J
	}
	K = ab
I:
	if uint32(l2+1) < 3 {
		goto c
	}
	q = b + 72 + K<<2
	r = K
K:
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if bc == 0 {
		x = r
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bd != 0 {
		goto L
	}
	x = r + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 49160
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 30434
	bF = m.G10
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, C+123345, b+32)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	a6 = m.G1
	Fn10781(m, a6+49072, 936, a6+933)
	a = m.M
	y = R
b:
	m.G0 = b + 80
	return y
A:
	T = l2
	goto B
M:
	x = r + 2
	goto d
N:
	x = r + 3
	goto d
c:
	bj = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[162])))
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ah == 0 {
		goto O
	}
	bl = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, i, ag)
	a = m.M
	f = bl
P:
	if f == 0 {
		goto f
	}
	bn = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[163])))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if aj == 0 {
		goto Q
	}
	bp = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	e = bp
R:
	if e == 0 {
		aI = f
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto p
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	l = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if l != 0 {
		goto S
	}
	am = 0
	t = am
	u = am
q:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		o = t
		p = u
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		o = t
		p = u
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = t
	p = u
h:
	if p == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	if o == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aS = m.G1
	Fn10781(m, aS+49072, 937, aS+933)
	a = m.M
	Q = 0
	aT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aT == Q {
		s = Q
		goto j
	}
	v = aT
	w = Q
r:
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		s = w
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		s = w
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	s = w
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto k
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aY {
		y = s
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		y = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	y = s
	goto b
l:
	if l2 < 2 {
		goto T
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto c
G:
	Y = l2
	goto H
L:
	be = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if be == 0 {
		goto M
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bf == 0 {
		goto N
	}
	ad = r + 4
	if ad != 2 {
		q = q + 16
		r = ad
		goto K
	}
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 49160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30434
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, z+123345, b)
	a = m.M
	goto e
O:
	bm = m.Env.PyObject_GetAttr(m, i, ag)
	a = m.M
	f = bm
	goto P
Q:
	bq = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	e = bq
	goto R
a:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if e == 0 {
		o = j
		p = k
		goto h
	}
	t = j
	u = k
	goto q
o:
	aJ = 0
	g = aI
	j = aJ
	k = aJ
	goto a
S:
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = O
	c = m.Env.PyNumber_Add(m, l, h)
	a = m.M
	if c == 0 {
		aI = l
		goto o
	}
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
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		t = 0
		u = c
		goto q
	}
	br = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[164])))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if ar == 0 {
		goto X
	}
	bt = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, i, aq)
	a = m.M
	n = bt
Y:
	if n != 0 {
		goto Z
	}
	g = d
	j = 0
	k = c
	goto a
X:
	bu = m.Env.PyObject_GetAttr(m, i, aq)
	a = m.M
	n = bu
	goto Y
Z:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[165])))
	bx = m.Env.PyDict_SetItem(m, d, bw, n)
	a = m.M
	if bx < 0 {
		g = d
		j = n
		k = c
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(by)+64))
	if au == 0 {
		goto aa
	}
	P = 0
	bz = m.G1
	bA = m.Env.Py_EnterRecursiveCall(m, bz+19374)
	a = m.M
	if bA != 0 {
		g = d
		j = P
		k = c
		goto a
	}
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, e, c, d)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if av != 0 {
		A = av
		goto v
	}
	bB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bB != 0 {
		g = d
		j = P
		k = c
		goto a
	}
	bC = m.G1
	bD = m.G12
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	m.Env.PyErr_SetString(m, bE, bC+55649)
	a = m.M
	g = d
	j = P
	k = c
	goto a
v:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto z
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	aF = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		v = i
		w = aF
		goto r
	}
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	v = i
	w = aH
	goto r
aa:
	aw = m.Env.PyObject_Call(m, e, c, d)
	a = m.M
	if aw != 0 {
		A = aw
		goto v
	}
	g = d
	j = 0
	k = c
	goto a
}
func Fn12798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bR = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 82782
	bu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	an = o + 6331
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
	ap = o + 30434
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, o+123345, b)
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
	Fn12714(m, au+82775, 384, au+3029)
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
	Fn12714(m, a7+82775, l, a7+3029)
	a = m.M
	r = 0
	goto p
j:
	bB = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[171])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[169])))
	Q = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[170])))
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
	bg = Fn12760(m, l3, l1+l2<<2, b+80, b+64, l2, G, bf+82782)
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
	t = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[168])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 82782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 123923
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, u+123345, b+32)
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
	x = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[168])))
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
	an = o + 7301
	goto F
G:
	ao = 1
	goto H
I:
	ap = o + 123923
	goto J
s:
	aw = Fn12720(m, Q)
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
	bF = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[169])))
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[170])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[172])))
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
	aE = Fn12720(m, R)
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
	n = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[173])))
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
func Fn13430(m *base.Module) int32 {
	a := m.M
	var ae, b, C, c, h, af, ag, ah, ai, aj, ak, al, D, n, am, an int32
	var ao, ap, aq, ar, E, q, as, at, au, av, aw, F, i, ax, ay, az int32
	var aA, aB, aC, aD, G, o, aE, aF, aG, aH, aI, aJ, H, p, aK, aL int32
	var aM, aN, aO, aP, I, e, aQ, aR, aS, aT, aU, aV, aW, aX, aY, J int32
	var r, aZ, a0, a1, a2, a3, K, s, a4, a5, a6, a7, a8, L, t, a9 int32
	var ba, bb, bc, bd, N, u, be, bf, bg, bh, bi, O, j, bj, bk, bl int32
	var bm, bn, bo, bp, P, v, bq, br, bs, bt, bu, Q, w, bv, bw, bx int32
	var by, bz, R, x, bA, bB, bC, bD, bE, S, y, bF, bG, bH, bI, bJ int32
	var T, k, bK, bL, bM, bN, bO, bP, bQ, U, l, bR, bS, bT, bU, bV int32
	var bW, bX, V, d, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, W, g int32
	var b8, b9, ca, cb, cc, cd, ce, cf, X, f, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, Y, Z, aa, A, ab, B, ac, ad, z int32
	ae = m.G0
	b = ae - 128
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		z = C
		goto b
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	al = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	D = Fn13447(m, b+92, b+96, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181]))) = D
	if D == 0 {
		goto a
	}
	n = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178])))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[184])))
	ar = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[185])))
	E = Fn13447(m, b+88, b+96, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[186]))) = E
	if E == 0 {
		goto a
	}
	q = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[178])))
	av = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190])))
	F = Fn13447(m, b+84, b+96, au, av, aw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191]))) = F
	if F == 0 {
		goto a
	}
	i = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[178])))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[195])))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	G = Fn13447(m, b+80, b+96, aB, aC, aD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197]))) = G
	if G == 0 {
		goto a
	}
	o = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	H = Fn13447(m, b+76, b+96, aH, aI, aJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201]))) = H
	if H == 0 {
		goto a
	}
	p = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	I = Fn13447(m, b+72, b+96, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205]))) = I
	if I == 0 {
		goto a
	}
	e = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	J = Fn13447(m, b+68, b+96, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212]))) = J
	if J == 0 {
		goto a
	}
	r = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[178])))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[214])))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	K = Fn13447(m, b+64, b+96, a1, a2, a3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[216]))) = K
	if K == 0 {
		goto a
	}
	s = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[218])))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[219])))
	L = Fn13447(m, b+60, b+96, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[220]))) = L
	if L == 0 {
		goto a
	}
	t = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[178])))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[222])))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[223])))
	N = Fn13447(m, b+56, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[224]))) = N
	if N == 0 {
		goto a
	}
	u = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[178])))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226])))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227])))
	O = Fn13447(m, b+52, b+96, bg, bh, bi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	P = Fn13447(m, b+48, b+96, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234]))) = P
	if P == 0 {
		goto a
	}
	v = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[178])))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[187])))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	Q = Fn13447(m, b+44, b+96, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[237]))) = Q
	if Q == 0 {
		goto a
	}
	w = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178])))
	by = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[193])))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[239])))
	R = Fn13447(m, b+40, b+96, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240]))) = R
	if R == 0 {
		goto a
	}
	x = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[242])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[243])))
	S = Fn13447(m, b+36, b+96, bC, bD, bE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[244]))) = S
	if S == 0 {
		goto a
	}
	y = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[178])))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[246])))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[247])))
	T = Fn13447(m, b+32, b+96, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[248]))) = T
	if T == 0 {
		goto a
	}
	k = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[252])))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	U = Fn13447(m, b+28, b+96, bO, bP, bQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[254]))) = U
	if U == 0 {
		goto a
	}
	l = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257])))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258])))
	V = Fn13447(m, b+24, b+96, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[259]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[264])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[265])))
	W = Fn13447(m, b+20, b+96, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[266]))) = W
	if W == 0 {
		goto a
	}
	g = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	X = Fn13447(m, b+16, b+96, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270]))) = X
	if X == 0 {
		goto a
	}
	f = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	Y = Fn13447(m, b+12, b+96, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275]))) = Y
	if Y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		z = 0
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	A = 0
	if aa == A {
		ad = A
		goto c
	}
	z = A
b:
	m.G0 = b + 128
	return z
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = ad
	goto b
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		z = C
		goto b
	}
	B = -1
	ac = ab + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		z = B
		goto b
	}
	ad = B
	goto c
}
func Fn13744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bg, b, bh, J, K, ac, bi, bj, l, A, bk, bl, bm, B, ad int32
	var c, ae, n, bn, L, o, bo, af, N, C, bp, bq, br, ag, ah, ai int32
	var O, aj, bs, w, f, g, bt, ak, bu, al, bv, bw, q, D, bx, by int32
	var bz, P, am, E, an, ao, ap, aq, ar, as, Q, R, bA, h, bB, at int32
	var bC, au, bD, bE, d, av, aw, bF, ax, bG, ay, bH, bI, r, bJ, bK int32
	var S, T, az, aA, aB, aC, x, aD, aE, U, p, aF, aG, aH, aI, bL int32
	var aJ, bM, aK, bN, bO, aL, aM, aN, aO, bP, aP, bQ, aQ, bR, bS, V int32
	var W, aR, aS, X, aT, aU, Y, aV, aW, aX, aY, aZ, Z, aa, s, t int32
	var u, v, F, a0, a1, i, j, k, y, G, a2, a3, H, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, e, I, bd, be, bf, z int32
	var bT int64
	_, _ = bm, br
	ab = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	bh = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bT
	if l3 == ab {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 66800
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 123923
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+123345, b)
	a = m.M
a:
	bf = m.G1
	Fn13657(m, bf+66733, 156, bf+1762)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
o:
	bt = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[277])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if al == 0 {
		goto B
	}
	bv = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	q = bv
C:
	if q != 0 {
		goto D
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	bx = m.G4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn13732(m, n, by)
	a = m.M
	if bz != 0 {
		goto E
	}
	Fn13734(m, n, f, w, g)
	a = m.M
	P = 0
	i = P
	j = P
	k = P
	y = 159
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	if k == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	if j == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if i == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	bc = m.G1
	Fn13657(m, bc+66733, y, bc+1762)
	a = m.M
	e = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == 0 {
		z = e
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		z = e
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		z = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	z = e
	goto c
F:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ai + 1
G:
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
H:
	bs = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	w = o
	f = O
	g = bs
	goto o
I:
	if l == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
j:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(n)+92))
	L = bn
J:
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	if o == 0 {
		goto K
	}
	bo = m.G5
	if o != bo {
		goto F
	}
K:
	af = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if af != 0 {
		L = af
		goto J
	}
	N = 0
	w = N
	f = N
	g = N
	goto o
m:
	if l2 != 1 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	c = B
	goto j
n:
	bi = m.G1
	bj = Fn13703(m, l3, l1+l2<<2, b+56, b+52, l2, J, bi+66800)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj < 0 {
		goto I
	}
	if l2 != 0 {
		c = l
		goto j
	}
	if l != 0 {
		c = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 66800
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 123923
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, A+123345, b+32)
	a = m.M
	goto a
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	goto n
B:
	bw = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	q = bw
	goto C
E:
	Q = m.G1
	Fn13657(m, Q+66733, 159, Q+1762)
	a = m.M
	Fn13733(m, n, b+76, b+72, b+68)
	a = m.M
	R = 161
	bA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[278])))
	h = Fn13645(m, bA)
	a = m.M
	if h != 0 {
		goto N
	}
	Z = 0
	aa = D
p:
	s = Z
	t = 0
	u = aa
	v = R
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn13734(m, n, f, w, g)
	a = m.M
	if F == 0 {
		i = s
		j = t
		k = u
		y = v
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		i = s
		j = t
		k = u
		y = v
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		i = s
		j = t
		k = u
		y = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	i = s
	j = t
	k = u
	y = v
	goto d
D:
	am = *(*int32)(unsafe.Add(a, uint32(n)+92))
	E = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = w
	if E == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		e = q
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		e = q
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		e = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = q
	goto b
N:
	bB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[279])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if au == 0 {
		goto O
	}
	bD = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	d = bD
P:
	if d != 0 {
		goto Q
	}
	s = 0
	t = h
	u = D
	v = R
	goto q
O:
	bE = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	d = bE
	goto P
Q:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bF = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[280])))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ay == 0 {
		goto R
	}
	bH = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	r = bH
S:
	if r == 0 {
		Z = d
		aa = D
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bK = m.G43
	if bJ == bK {
		goto T
	}
	x = d
	aD = b + 60
	aE = -2147483647
	U = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	p = Fn13652(m, x, aD, aE)
	a = m.M
	Fn13634(m, U)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if p != 0 {
		goto V
	}
	aX = 0
	aY = R
W:
	aZ = 0
	s = aX
	t = aZ
	u = aZ
	v = aY
	goto q
R:
	bI = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	r = bI
	goto S
T:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
X:
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
Y:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	x = S
	aD = b + 56
	aE = 2
	U = T
	goto U
V:
	bL = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[277])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if aK == 0 {
		goto Z
	}
	bN = m.T0[aK].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, p)
	a = m.M
	aL = bN
aa:
	aM = 0
	if aL < aM {
		Z = aM
		aa = p
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bP = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[277])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aQ == 0 {
		goto ab
	}
	bR = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	V = bR
ac:
	if V != 0 {
		goto ad
	}
	aX = 0
	aY = 162
	goto W
Z:
	bO = m.Env.PyObject_SetAttr(m, c, aJ, p)
	a = m.M
	aL = bO
	goto aa
ab:
	bS = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	V = bS
	goto ac
ad:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aR = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	Fn13734(m, n, f, w, g)
	a = m.M
	e = V
	goto b
}
