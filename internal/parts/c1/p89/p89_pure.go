//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p88"
	"unsafe"
)

func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, a0, b, d, O, P, h, Q, R, S, a1, D, E, T, F, U int32
	var V, W, a2, a3, X, G, H, Y, a4, Z, aa, I, q, r, a5, a6 int32
	var a7, a8, ab, J, ac, K, ad, u, a9, ba, bb, j, bc, bd, be, v int32
	var ae, L, af, ag, w, N, bf, bg, bh, ah, ai, bi, bj, g, aj, ak int32
	var bk, al, bl, am, bm, bn, c, an, ao, k, ap, e, aq, ar, f, bo int32
	var as, bp, bq, at, br, bs, bt, bu, au, x, av, aw, ax, ay, az, aA int32
	var i, l, aB, aC, y, aD, aE, aF, aG, aH, bv, n, s, aI, aJ, z int32
	var aK, aL, aM, aN, aO, aP, aQ, t, A, bw, bx, by, B, aR, aS, C int32
	var aT, aU, aV, aW, aX, aY, aZ, o int32
	var bz int64
	_, _ = bb, by
	p = 0
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == p {
		o = p
		goto a
	}
	O = 2
	if O < l2 {
		goto z
	}
	P = O
A:
	h = m.Env.PyTuple_FromArray(m, l1+8, P+-2)
	a = m.M
	if h != 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		o = p
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R == 0 {
		aQ = p
		goto m
	}
	o = p
a:
	m.G0 = b + 80
	return o
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aT {
		goto g
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aU
	if aU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	aZ = m.G1
	Fn1203(m, aZ+47154, 41, aZ+3265)
	a = m.M
	o = p
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 47189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 24961
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, A+94797, b+32)
	a = m.M
	goto h
C:
	t = r + 2
	goto c
D:
	t = r + 3
	goto c
m:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = aQ
	goto a
B:
	S = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bz = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bz
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto h
	}
	if D == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
F:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
E:
	V = 2
	if l2 < V {
		goto I
	}
	W = V
J:
	a2 = m.G1
	a3 = Fn1289(m, l3, l1+l2<<2, b+64, d, b+56, W, D, a2+47189, 1)
	a = m.M
	if a3 < 0 {
		goto h
	}
	if 1 < l2 {
		goto f
	}
	X = (2 - l2) & 3
	if X == 0 {
		I = l2
		goto K
	}
	G = b + 56 + l2<<2
	H = l2
	Y = X
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a4 == 0 {
		t = H
		goto c
	}
	Z = H + 1
	aa = Y + -1
	if aa != 0 {
		G = G + 4
		H = Z
		Y = aa
		goto L
	}
	I = Z
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = b + 56 + I<<2
	r = I
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a5 == 0 {
		t = r
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if a6 != 0 {
		goto N
	}
	t = r + 1
	goto c
z:
	P = l2
	goto A
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto O
	}
	bc = m.G1
	bd = m.G6
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	m.Env.PyErr_SetString(m, be, bc+45664)
	a = m.M
d:
	aH = m.G1
	Fn1203(m, aH+47154, 62, aH+3265)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = bv
	s = 0
i:
	if n == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		o = s
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		o = s
		goto a
	}
	aQ = s
	goto m
p:
	if l2 < 2 {
		goto P
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto f
I:
	W = l2
	goto J
N:
	a7 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if a8 == 0 {
		goto D
	}
	ab = r + 4
	if ab != 2 {
		q = q + 16
		r = ab
		goto M
	}
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 47189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+94797, b)
	a = m.M
	goto b
O:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
S:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	af = b + 68
	ag = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[2])))
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[3])))
	if N != bf {
		goto T
	}
	ah = 24
U:
	ai = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	if ai == 0 {
		goto r
	}
	bi = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, af, -2147483646, 0)
	a = m.M
	g = bi
V:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if g == 0 {
		goto d
	}
	bk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4])))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if am == 0 {
		goto W
	}
	bm = m.T0[am].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	c = bm
X:
	if c != 0 {
		goto Y
	}
	i = g
	l = 0
e:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if l == 0 {
		goto l
	}
	y = l
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if c == 0 {
		goto d
	}
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto d
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto d
r:
	bj = m.Env.PyObject_VectorcallDict(m, w, af, int32(-2147483646), int32(0))
	a = m.M
	g = bj
	goto V
T:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(N)+85)))
	if bg&8 == 0 {
		goto r
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)+28))
	ah = bh
	goto U
W:
	bn = m.Env.PyObject_GetAttr(m, g, al)
	a = m.M
	c = bn
	goto X
Y:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	k = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if k == 0 {
		goto aa
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	e = m.Env.PyNumber_Add(m, k, h)
	a = m.M
	if e == 0 {
		i = k
		l = 0
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	f = m.Env.PyDict_Copy(m, d)
	a = m.M
	if f == 0 {
		y = e
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bo)+64))
	if as == 0 {
		goto ac
	}
	bp = m.G1
	bq = m.Env.Py_EnterRecursiveCall(m, bp+12646)
	a = m.M
	if bq != 0 {
		i = f
		l = e
		goto e
	}
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, e, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if at != 0 {
		x = at
		goto w
	}
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br != 0 {
		i = f
		l = e
		goto e
	}
	bs = m.G1
	bt = m.G14
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	m.Env.PyErr_SetString(m, bu, bs+45831)
	a = m.M
	i = f
	l = e
	goto e
w:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		n = v
		s = x
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		n = v
		s = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = v
	s = x
	goto i
ac:
	au = m.Env.PyObject_Call(m, c, e, f)
	a = m.M
	if au == 0 {
		i = f
		l = e
		goto e
	}
	x = au
	goto w
}
func Fn2110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a3, b, a4, F, G, T, a5, a6, o, y, a7, a8, a9, z, U int32
	var A, V, ba, H, bb, r, W, B, bc, bd, be, X, Y, Z, bf, bg int32
	var bh, aa, k, bi, bj, I, J, ab, ac, ad, ae, p, af, s, ag, ah int32
	var c, ai, aj, ak, al, K, bk, am, bl, L, bm, t, an, ao, bn, bo int32
	var bp, ap, n, C, aq, D, ar, as, bq, N, br, u, at, au, bs, bt int32
	var bu, av, l, bv, bw, O, P, aw, ax, ay, az, v, aA, q, aB, aC int32
	var d, aD, aE, aF, aG, bx, by, bz, bA, aH, aI, aJ, aK, aL, Q, aM int32
	var aN, aO, aP, aQ, bB, R, bC, w, aR, aS, bD, bE, bF, aT, aU, e int32
	var f, g, aV, h, i, j, aW, aX, aY, aZ, E, a0, a1, a2, x int32
	var bG int64
	_, _ = a9, be
	S = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	a4 = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	if l3 == S {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 55114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 95378
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, B+94797, b)
	a = m.M
c:
	a2 = m.G1
	Fn1806(m, a2+55087, 329, a2+2056)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
b:
	if i == 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto e
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if j == 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto f
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if E == 0 {
		x = h
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		x = h
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		x = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = h
	goto d
a:
	aV = m.G1
	Fn1806(m, aV+55087, g, aV+2056)
	a = m.M
	h = 0
	i = e
	j = f
	goto b
n:
	aU = 0
	e = aU
	f = aU
	g = 330
	goto a
g:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bj = m.G21
	if bi == bj {
		goto B
	}
	p = 0
	af = b + 60
	s = k
	ag = -2147483647
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	ah = 0
	c = Fn1802(m, s, af, ag, ah)
	a = m.M
	if p == ah {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto o
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = al
	if al != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	K = 0
	if c != 0 {
		goto D
	}
	e = 0
	f = K
	g = 330
	goto a
E:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto F
	}
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, Z, bg)
	a = m.M
	if bh == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
F:
	aa = Fn1813(m, H)
	a = m.M
	if aa == 0 {
		goto n
	}
	k = aa
	goto g
G:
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
i:
	V = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[6])))
	H = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	bb = *(*int32)(unsafe.Add(a, uint32(H)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, ba, H, bb)
	a = m.M
	if r == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < W {
		k = r
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = W + 1
	k = r
	goto g
l:
	if l2 != 1 {
		goto A
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	A = z
	goto i
m:
	a5 = m.G1
	a6 = Fn2072(m, l3, l1+l2<<2, b+56, b+52, l2, F, a5+55114)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < 0 {
		goto G
	}
	if l2 != 0 {
		A = o
		goto i
	}
	if o != 0 {
		A = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 55114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 95378
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, y+94797, b+32)
	a = m.M
	goto c
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto m
B:
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
J:
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
K:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	p = J
	af = b + 56
	s = I
	ag = 2
	goto C
D:
	bk = m.G5
	if c == bk {
		goto q
	}
	am = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[6])))
	L = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[8])))
	bm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bl, L, bm)
	a = m.M
	if t == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		n = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	n = t
r:
	C = 0
	aq = m.Env.PySequence_Contains(m, n, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if aq < C {
		goto M
	}
	if 1073741823 < D {
		goto s
	}
	ar = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if aq != 1 {
		goto q
	}
	as = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[6])))
	N = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[9])))
	br = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bq, N, br)
	a = m.M
	if u == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		l = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	l = u
t:
	bv = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bw = m.G21
	if bv == bw {
		goto O
	}
	v = l
	aA = b + 60
	q = 0
	aB = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aC = 0
	d = Fn1802(m, v, aA, aB, aC)
	a = m.M
	if q == aC {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if d == 0 {
		goto k
	}
	bx = m.G12
	if d == bx {
		goto v
	}
	by = m.G11
	if d == by {
		goto v
	}
	bz = m.G5
	if d != bz {
		goto Q
	}
v:
	bA = m.G12
	aN = base.B2i32(d == bA)
R:
	if aN == 0 {
		goto S
	}
	aO = 0
	aP = Fn2111(m, d, aO, aO)
	a = m.M
	if aP != 0 {
		h = aP
		i = c
		j = d
		goto b
	}
	e = c
	f = d
	g = 334
	goto a
k:
	e = c
	f = 0
	g = 332
	goto a
M:
	Q = 331
	if 1073741823 < D {
		e = c
		f = C
		g = Q
		goto a
	}
	aM = D + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	if aM != 0 {
		e = c
		f = C
		g = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = c
	f = C
	g = Q
	goto a
q:
	aI = 0
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		h = aJ
		i = c
		j = aI
		goto b
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	h = aL
	i = c
	j = aI
	goto b
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto w
	}
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ao, bo)
	a = m.M
	if bp != 0 {
		goto T
	}
	e = c
	f = K
	g = 331
	goto a
w:
	ap = Fn1813(m, L)
	a = m.M
	if ap != 0 {
		n = ap
		goto r
	}
	e = c
	f = K
	g = 331
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
N:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto U
	}
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, au, bt)
	a = m.M
	if bu == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	av = Fn1813(m, N)
	a = m.M
	if av == 0 {
		goto k
	}
	l = av
	goto t
O:
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
V:
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ax {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
W:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	v = O
	aA = b + 56
	q = P
	aB = 2
	goto P
Q:
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aH {
		aN = aH
		goto R
	}
	e = c
	f = d
	g = 333
	goto a
S:
	aQ = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[6])))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[10])))
	bC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bB, R, bC)
	a = m.M
	if w == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		h = w
		i = c
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
	h = w
	i = c
	j = d
	goto b
X:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto y
	}
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aS, bE)
	a = m.M
	if bF != 0 {
		goto Y
	}
	e = c
	f = d
	g = 335
	goto a
y:
	aT = Fn1813(m, R)
	a = m.M
	if aT != 0 {
		h = aT
		i = c
		j = d
		goto b
	}
	e = c
	f = d
	g = 335
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
}
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, C, aV, D, E, P, F, Q, aW, aX, R, aY, S, aZ, T int32
	var k, U, a0, V, a1, W, l, a2, G, a3, H, X, I, Y, a4, n int32
	var a5, Z, a6, J, o, a7, a8, a9, p, i, e, ba, bb, bc, q, aa int32
	var bd, ab, ac, r, K, be, bf, bg, ad, ae, bh, bi, c, af, ag, g int32
	var L, ah, N, bj, f, ai, bk, bl, s, aj, ak, al, am, an, ao, ap int32
	var aq, bm, ar, bn, as, bo, bp, at, au, av, aw, O, ax, ay, az, d int32
	var aA, h, t, aB, aC, u, aD, aE, v, aF, aG, w, aH, aI, aJ, x int32
	var bq, br, bs, y, aK, aL, z, aM, aN, A, aO, aP, B, aQ, aR, aS int32
	var j int32
	var aT, bt, bu int64
	_, _ = a9, bs
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	C = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bt = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, o+94797, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aS = m.G1
	Fn2452(m, aS+70871, 213, aS+1773)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, x+94797, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto z
	}
	ba = m.G1
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+45664)
	a = m.M
	d = 220
a:
	aA = m.G1
	Fn2452(m, aA+70871, d, aA+1773)
	a = m.M
	h = 0
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = h
	goto c
l:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	a4 = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(a4)))
	if n < 1073741824 {
		goto C
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
q:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	p = J
	i = J
	goto d
m:
	aW = m.G1
	aX = Fn2492(m, l3, l1+l2<<2, b+64, b+96, l2, D, aW+74495)
	a = m.M
	if aX < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		k = R
		goto D
	}
	aY = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < S {
		goto E
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S + 1
E:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	k = T
D:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		l = U
		goto F
	}
	a0 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < V {
		goto G
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = V + 1
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	l = W
F:
	if 1 < uint32(l2) {
		p = l
		i = k
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a2 == 0 {
		aJ = l2
		goto o
	}
	G = l2 + 1
	if G == 2 {
		p = l
		i = k
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if a3 == 0 {
		aJ = G
		goto o
	}
	p = l
	i = k
	goto d
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto n
C:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if n == 1073741823 {
		goto q
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = n + 2
	goto q
z:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
J:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = b + 68
	ac = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[14])))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15])))
	if K != be {
		goto K
	}
	ad = 24
L:
	ae = *(*int32)(unsafe.Add(a, uint32(r+ad)))
	if ae == 0 {
		goto r
	}
	bh = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, ab, -2147483646, 0)
	a = m.M
	c = bh
M:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	g = 220
	if c == 0 {
		d = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		N = L
		goto N
	}
	ah = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	N = ah
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bj = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	if f == 0 {
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
P:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[17])))
	s = m.Env.PyObject_VectorcallMethod(m, bl, b+64, int32(-2147483646), f)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if s == 0 {
		d = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[18])))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if as == 0 {
		goto Q
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, q, ar, i)
	a = m.M
	at = bo
R:
	if 0 <= at {
		goto S
	}
	d = 221
	goto a
r:
	bi = m.Env.PyObject_VectorcallDict(m, r, ab, int32(-2147483646), int32(0))
	a = m.M
	c = bi
	goto M
K:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ad = bg
	goto L
O:
	if 1073741823 < N {
		d = g
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		ay = O
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = g
		goto a
	}
	ay = ax
T:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = g
	goto a
Q:
	bp = m.Env.PyObject_SetAttr(m, q, ar, i)
	a = m.M
	at = bp
	goto R
S:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		h = au
		goto p
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	h = aw
	goto p
}
func Fn2509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, C, aV, D, E, P, F, Q, aW, aX, R, aY, S, aZ, T int32
	var k, U, a0, V, a1, W, l, a2, G, a3, H, X, I, Y, a4, n int32
	var a5, Z, a6, J, o, a7, a8, a9, p, i, e, ba, bb, bc, q, aa int32
	var bd, ab, ac, r, K, be, bf, bg, ad, ae, bh, bi, c, af, ag, g int32
	var L, ah, N, bj, f, ai, bk, bl, s, aj, ak, al, am, an, ao, ap int32
	var aq, bm, ar, bn, as, bo, bp, at, au, av, aw, O, ax, ay, az, d int32
	var aA, h, t, aB, aC, u, aD, aE, v, aF, aG, w, aH, aI, aJ, x int32
	var bq, br, bs, y, aK, aL, z, aM, aN, A, aO, aP, B, aQ, aR, aS int32
	var j int32
	var aT, bt, bu int64
	_, _ = a9, bs
	aU = m.G0
	b = aU - 112
	m.G0 = b
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aT
	C = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aV
	bt = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
	if l3 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, o+94797, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aS = m.G1
	Fn2452(m, aS+70922, 235, aS+1773)
	a = m.M
	j = 0
c:
	m.G0 = b + 112
	return j
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 24961
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, x+94797, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto z
	}
	ba = m.G1
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+45664)
	a = m.M
	d = 242
a:
	aA = m.G1
	Fn2452(m, aA+70922, d, aA+1773)
	a = m.M
	h = 0
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		j = h
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		j = h
		goto c
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = h
	goto c
l:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	a4 = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(a4)))
	if n < 1073741824 {
		goto C
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
q:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	p = J
	i = J
	goto d
m:
	aW = m.G1
	aX = Fn2492(m, l3, l1+l2<<2, b+64, b+96, l2, D, aW+74495)
	a = m.M
	if aX < 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if R != 0 {
		k = R
		goto D
	}
	aY = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < S {
		goto E
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = S + 1
E:
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	k = T
D:
	U = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if U != 0 {
		l = U
		goto F
	}
	a0 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < V {
		goto G
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = V + 1
G:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	l = W
F:
	if 1 < uint32(l2) {
		p = l
		i = k
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a2 == 0 {
		aJ = l2
		goto o
	}
	G = l2 + 1
	if G == 2 {
		p = l
		i = k
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+96+G<<2)))
	if a3 == 0 {
		aJ = G
		goto o
	}
	p = l
	i = k
	goto d
n:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	goto m
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = E
	goto n
C:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = n + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if n == 1073741823 {
		goto q
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = n + 2
	goto q
z:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + 1
J:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ab = b + 68
	ac = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[14])))
	K = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15])))
	if K != be {
		goto K
	}
	ad = 24
L:
	ae = *(*int32)(unsafe.Add(a, uint32(r+ad)))
	if ae == 0 {
		goto r
	}
	bh = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, ab, -2147483646, 0)
	a = m.M
	c = bh
M:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	g = 242
	if c == 0 {
		d = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		N = L
		goto N
	}
	ah = L + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	N = ah
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bj = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[16])))
	if f == 0 {
		goto O
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
P:
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[17])))
	s = m.Env.PyObject_VectorcallMethod(m, bl, b+64, int32(-2147483646), f)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto t
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if s == 0 {
		d = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bm = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[18])))
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if as == 0 {
		goto Q
	}
	bo = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, q, ar, i)
	a = m.M
	at = bo
R:
	if 0 <= at {
		goto S
	}
	d = 243
	goto a
r:
	bi = m.Env.PyObject_VectorcallDict(m, r, ab, int32(-2147483646), int32(0))
	a = m.M
	c = bi
	goto M
K:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bf&8 == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ad = bg
	goto L
O:
	if 1073741823 < N {
		d = g
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		ay = O
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		d = g
		goto a
	}
	ay = ax
T:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		d = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = g
	goto a
Q:
	bp = m.Env.PyObject_SetAttr(m, q, ar, i)
	a = m.M
	at = bp
	goto R
S:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		h = au
		goto p
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	h = aw
	goto p
}
func Fn3498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, b, ap, aq, B, ar, as, at, au, C, c, D, av, d, aw, ax int32
	var ay, az, E, aA, F, p, G, q, r, H, I, s, J, aB, h, K int32
	var t, u, L, aC, N, v, f, aD, aE, aF, l, w, O, x, P, aG int32
	var Q, y, R, aH, S, i, z, aI, A, aJ, T, U, V, n, W, X int32
	var aK, Y, aL, Z, aM, aN, aO, aa, aP, aQ, aR, j, ab, ac, aS, ad int32
	var ae, o, af, ag, g, ah, ai, aT, aj, ak, al, k, am, an, e int32
	_ = aR
	ao = m.G0
	b = ao - 32
	m.G0 = b
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aq)
	if ap == 0 {
		goto o
	}
	B = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = m.G24
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if as == ar {
		goto p
	}
	C = 49784
q:
	m.Env.PyErr_SetString(m, au, B+C)
	a = m.M
	e = 0
a:
	m.G0 = b + 32
	return e
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
r:
	av = m.G26
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if l1 == d {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if -1 < ax {
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if ay&64 == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if -1 < E {
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aA&64 == 0 {
		goto i
	}
	F = 1
	if l1 == d {
		h = F
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if p == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= G {
		goto u
	}
	K = 0
v:
	A = K
j:
	if A == 0 {
		goto w
	}
s:
	aJ = Fn3504(m, c)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto k
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = V
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == V {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if 0 <= aJ {
		goto f
	}
x:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	am = Fn3493(m, l0, k, b, k)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(k)
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if am != 1 {
		goto y
	}
	e = an
	goto a
p:
	C = 49812
	goto q
f:
	Fn3505(m, l1, l2, l3, 0)
	a = m.M
	goto x
w:
	aK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[19])))
	if Y != aL {
		goto z
	}
	Z = Fn3498(m, c, l1, l2, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	g = Z
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto l
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if g == 0 {
		goto A
	}
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aT)
	e = g
	goto a
g:
	aI = m.Env.PyErr_GivenExceptionMatches(m, l1, d)
	a = m.M
	A = aI
	goto j
i:
	if E&67108864 == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= t {
		goto B
	}
	z = 0
m:
	A = z
	goto j
b:
	K = h
	goto v
t:
	s = l1
C:
	if s == 0 {
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if J != d {
		s = J
		goto C
	}
	h = F
	goto b
u:
	q = p + 16
	r = G + -1
E:
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	I = base.B2i32(H == d)
	if H == d {
		h = I
		goto b
	}
	if r != 0 {
		q = q + 4
		r = r + -1
		goto E
	}
	h = I
	goto b
D:
	aB = m.G18
	h = base.B2i32(d == aB)
	goto b
B:
	u = d + 16
	L = t
F:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if l1 == aC {
		goto G
	}
	N = L + -1
	if N != 0 {
		u = u + 4
		L = N
		goto F
	}
	v = 0
H:
	f = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < aE {
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aF&64 == 0 {
		goto c
	}
	l = 1
	if l1 == f {
		i = l
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	if w == 0 {
		goto I
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if O < 1 {
		goto c
	}
	x = w + 16
	P = O
J:
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if aG == f {
		i = l
		goto d
	}
	Q = P + -1
	if Q == 0 {
		goto c
	}
	x = x + 4
	P = Q
	goto J
G:
	z = 1
	goto m
d:
	z = i
	goto m
K:
	i = 0
	goto d
c:
	S = v + 1
	if S != t {
		v = S
		goto H
	}
	goto K
I:
	y = l1
L:
	if y == 0 {
		goto M
	}
	R = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if R != f {
		y = R
		goto L
	}
	i = l
	goto d
M:
	aH = m.G18
	if f == aH {
		i = l
		goto d
	}
	goto c
N:
	Fn3494(m, l0)
	a = m.M
	goto f
z:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[20])))
	if Y == aN {
		aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
		aa = Fn3498(m, aO, l1, l2, l3)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
		g = aa
		goto e
	}
	aP = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[21])))
	aR = m.Env.PyObject_GetOptionalAttr(m, c, aQ, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto O
	}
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
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto N
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ad)
	e = ad
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	if l2 != 0 {
		goto P
	}
	ae = 1
Q:
	o = Fn3477(m, j, b|4, ae+base.B2i32(l3 != 0)|-2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		g = o
		goto e
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		g = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = o
	goto e
P:
	ae = 2
	goto Q
A:
	aj = 0
	ak = Fn3492(m, l0, b+28)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 1 {
		e = al
		goto a
	}
	Fn3496(m, ak, al, 0)
	a = m.M
	e = aj
	goto a
y:
	Fn3496(m, am, an, 0)
	a = m.M
	e = k
	goto a
}
func Fn3593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aX, b, aY, H, I, X, aZ, a0, p, x, a1, a2, a3, y, Y int32
	var l, a4, Z, a5, aa, a6, z, a7, a8, a9, ab, ac, ba, g, bb, bc int32
	var bd, be, ad, ae, af, ag, ah, d, bf, ai, bg, aj, bh, bi, f, q int32
	var J, bj, ak, al, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, A int32
	var bv, B, K, am, c, an, L, t, u, bw, ao, ap, aq, N, bx, e int32
	var r, ar, as, by, C, D, O, h, P, at, bz, au, av, Q, bA, v int32
	var R, aw, bB, ax, ay, bC, az, E, F, S, aA, bD, aB, aC, bE, aD int32
	var bF, bG, bH, aE, aF, aG, bI, bJ, bK, aH, T, U, V, aI, aJ, aK int32
	var bL, bM, bN, aL, aM, i, j, n, k, aN, aO, aP, aQ, aR, aS, s int32
	var aT, o, G, aU, aV, aW, w int32
	var bO int64
	_, _ = a3, a9
	W = 0
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	aY = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	if l3 == W {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 17006
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 95378
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, z+94797, b)
	a = m.M
a:
	aW = m.G1
	Fn3473(m, aW+16974, 199, aW+2666)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
q:
	if g != 0 {
		goto B
	}
	s = 200
b:
	aT = m.G1
	Fn3473(m, aT+16974, s, aT+2666)
	a = m.M
	o = 0
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		w = o
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		w = o
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		w = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = o
	goto d
C:
	ba = m.Env.PyObject_GetAttr(m, l, Z)
	a = m.M
	g = ba
	goto q
D:
	if p == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
h:
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[23])))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+72))
	if aa == 0 {
		goto C
	}
	a6 = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l, Z)
	a = m.M
	g = a6
	goto q
o:
	if l2 != 1 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Y {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Y + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	l = y
	goto h
p:
	aZ = m.G1
	a0 = Fn3578(m, l3, l1+l2<<2, b+64, b+76, l2, H, aZ+17006)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a0 < 0 {
		goto D
	}
	if l2 != 0 {
		l = p
		goto h
	}
	if p != 0 {
		l = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 17006
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 95378
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, x+94797, b+32)
	a = m.M
	goto a
z:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto p
B:
	bb = m.G12
	if g == bb {
		goto r
	}
	bc = m.G11
	if g == bc {
		goto r
	}
	bd = m.G5
	if g != bd {
		goto G
	}
r:
	be = m.G12
	af = base.B2i32(g == be)
H:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	d = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		goto I
	}
	if d != 0 {
		goto J
	}
	s = 201
	goto b
c:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if j == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		s = k
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		s = k
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		s = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = k
	goto b
f:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aK = 0
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[24])))
	bN = m.Env.PyDict_SetItem(m, d, bM, e)
	a = m.M
	if bN < aK {
		i = aK
		j = e
		n = d
		k = q
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		o = d
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		o = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = d
	goto e
j:
	i = 0
	j = T
	n = U
	k = V
	goto c
G:
	ad = 0
	ae = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ad <= ae {
		af = ae
		goto H
	}
	T = ad
	U = g
	V = 200
	goto j
v:
	T = 0
	U = d
	V = aH
	goto j
I:
	if d != 0 {
		goto K
	}
	s = 202
	goto b
J:
	bf = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[23])))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if aj == 0 {
		goto L
	}
	bh = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l, ai)
	a = m.M
	f = bh
M:
	q = 201
	if f == 0 {
		aH = q
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bj = m.G20
	if J != bj {
		goto N
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak <= 1073741823 {
		goto O
	}
	c = f
k:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[26])))
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[27])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = bw + 14
	ap = an<<25>>31 + int32(uint32(an)>>2)&7
	aq = 4
	if ap < aq {
		goto P
	}
	N = aq
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(L+201680+N<<2)))
	e = m.Env.PyUnicode_New(m, ao, bx)
	a = m.M
	if e != 0 {
		goto R
	}
	i = c
	j = 0
	n = d
	k = q
	goto c
L:
	bi = m.Env.PyObject_GetAttr(m, l, ai)
	a = m.M
	f = bi
	goto M
w:
	if 1073741823 < K {
		c = B
		goto k
	}
	am = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		c = B
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = B
	goto k
N:
	bk = m.G34
	if J != bk {
		goto S
	}
	bl = m.G34
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+44))
	bn = m.T0[bm].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = bn
x:
	if A == 0 {
		T = f
		U = d
		V = q
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	B = A
	K = bv
	goto w
O:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	B = f
	K = al
	goto w
S:
	bo = m.G33
	if J == bo {
		bp = m.G33
		bq = *(*int32)(unsafe.Add(a, uint32(bp)+44))
		br = m.T0[bq].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		A = br
		goto x
	}
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[28])))
	bu = m.Env.PyObject_Format(m, f, bt)
	a = m.M
	A = bu
	goto x
R:
	r = N >> 1
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ar&32 == 0 {
		goto T
	}
	if ar&64 != 0 {
		goto U
	}
	as = 28
V:
	C = e + as
W:
	D = int32(base.Ui32(int32(2147483647)) >> (uint(r) % 32))
	if D < ao {
		goto g
	}
	O = int32(1) << (uint(r) % 32)
	h = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if h == 0 {
		goto l
	}
	if D < h {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if P&32 == 0 {
		goto X
	}
	if P&64 != 0 {
		goto Y
	}
	at = 28
Z:
	au = u + at
aa:
	if int32(uint32(P)>>2)&7 != O {
		goto ab
	}
	av = h << (uint(r) % 32)
	if av == 0 {
		goto l
	}
	base.MemoryCopy(m, C, au, av)
l:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		E = h
		goto y
	}
	if D-v < h {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if R&32 == 0 {
		goto ac
	}
	if R&64 != 0 {
		goto ad
	}
	aw = 28
ae:
	ax = c + aw
af:
	if int32(uint32(R)>>2)&7 == O {
		goto ag
	}
	ay = 0
	bC = m.Env.PyUnicode_CopyCharacters(m, e, h, c, ay, v)
	a = m.M
	if ay <= bC {
		goto m
	}
n:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aE <= 1073741823 {
		goto ah
	}
	i = c
	j = 0
	n = d
	k = q
	goto c
P:
	N = ap
	goto Q
T:
	by = *(*int32)(unsafe.Add(a, uint32(e)+28))
	C = by
	goto W
U:
	as = 20
	goto V
g:
	bF = m.G1
	bG = m.G28
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+50295)
	a = m.M
	goto n
X:
	bz = *(*int32)(unsafe.Add(a, uint32(u)+28))
	au = bz
	goto aa
Y:
	at = 20
	goto Z
ab:
	Q = 0
	bA = m.Env.PyUnicode_CopyCharacters(m, e, Q, u, Q, h)
	a = m.M
	if bA < Q {
		goto n
	}
	goto l
y:
	F = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if F == 0 {
		goto f
	}
	if D-F < E {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if S&32 == 0 {
		goto ai
	}
	if S&64 != 0 {
		goto aj
	}
	aA = 28
ak:
	aB = t + aA
al:
	if int32(uint32(S)>>2)&7 == O {
		goto am
	}
	aC = 0
	bE = m.Env.PyUnicode_CopyCharacters(m, e, E, t, aC, F)
	a = m.M
	if bE < aC {
		goto n
	}
	goto f
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = bB
	goto af
ad:
	aw = 20
	goto ae
m:
	E = v + h
	goto y
ag:
	az = v << (uint(r) % 32)
	if az == 0 {
		goto m
	}
	base.MemoryCopy(m, int32(int64(C)+int64(h<<(uint(r)%32))), ax, az)
	goto m
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aB = bD
	goto al
aj:
	aA = 20
	goto ak
am:
	aD = F << (uint(r) % 32)
	if aD == 0 {
		goto f
	}
	base.MemoryCopy(m, int32(int64(C)+int64(E<<(uint(r)%32))), aB, aD)
	goto f
ah:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		i = c
		j = 0
		n = d
		k = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	j = 0
	n = d
	k = q
	goto c
K:
	aG = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[24])))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[25])))
	bK = m.Env.PyDict_SetItem(m, d, bI, bJ)
	a = m.M
	if -1 < bK {
		o = d
		goto e
	}
	aH = 202
	goto v
}
func Fn4105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, K, aY, A, L, aZ, a0, N, a1, O, a2, P, Q, R, S int32
	var a3, a4, a5, a6, a7, B, a8, a9, ba, bb, u, T, U, V, bc, C int32
	var bd, p, W, X, be, bf, bg, Y, g, bh, bi, D, E, Z, aa, ab int32
	var ac, ad, ae, q, n, F, c, af, ag, ah, ai, bj, bk, aj, bl, ak int32
	var bm, bn, o, al, am, bo, an, bp, G, bq, r, ao, ap, br, bs, bt int32
	var aq, ar, bu, H, bv, s, as, at, bw, bx, by, au, v, bz, bA, bB int32
	var h, bC, bD, I, J, av, aw, ax, ay, az, i, f, aA, bE, l, aB int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, w, aL, aM, d, e, aN, j int32
	var k, aO, aP, x, aQ, aR, y, aS, aT, z, aU, aV, aW, t int32
	var bF int64
	_, _, _ = a7, bb, bB
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bF = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto b
	}
	if A == 0 {
		goto l
	}
	if l2 != 0 {
		goto m
	}
	L = 0
	aZ = m.G1
	a0 = Fn4094(m, l3, l1+l2<<2, b+64, b+56, L, A, aZ+42908)
	a = m.M
	if a0 < L {
		goto y
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N != 0 {
		Q = N
		goto z
	}
	a1 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < O {
		goto A
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = O + 1
A:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	Q = P
z:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R != 0 {
		goto B
	}
	S = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S + 42908
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, S+84514, b+48)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
e:
	aW = m.G1
	Fn4018(m, aW+42885, 197, aW+2956)
	a = m.M
	t = 0
d:
	m.G0 = b + 80
	return t
c:
	if j == 0 {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		t = k
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		t = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = k
	goto d
a:
	aN = m.G1
	Fn4018(m, aN+42885, e, aN+2956)
	a = m.M
	j = d
	k = 0
	goto c
h:
	d = 0
	e = 200
	goto a
i:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bD = m.G21
	if bC == bD {
		goto C
	}
	az = b + 64 | 4
	i = h
	f = 0
	aA = -2147483648
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	bE = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[32])))
	if l == 0 {
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aB + 1
F:
	aC = m.Env.PyObject_Vectorcall(m, i, az, aA, l)
	a = m.M
	if f == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if aC != 0 {
		j = c
		k = aC
		goto c
	}
	d = c
	e = 203
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v + 42908
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v + 24961
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, v+94797, b+16)
	a = m.M
	goto b
B:
	V = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	C = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, C, bd)
	a = m.M
	if p == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < W {
		g = p
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W + 1
	g = p
p:
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G21
	if bh == bi {
		goto H
	}
	ad = -2147483648
	ae = b + 68
	q = g
	n = 0
I:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c = Fn4012(m, q, ae, ad, F)
	a = m.M
	if n == F {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto k
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if c == 0 {
		goto h
	}
	bj = m.G5
	if c == bj {
		goto r
	}
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[35])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ak == 0 {
		goto J
	}
	bm = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	o = bm
K:
	if o != 0 {
		goto L
	}
	d = c
	e = 201
	goto a
y:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
l:
	if l2 != 0 {
		goto m
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 42908
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	a9 = m.G10
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, B+84514, b)
	a = m.M
	goto b
G:
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X == 0 {
		goto M
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, X, bf)
	a = m.M
	if bg == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Y = Fn4020(m, C)
	a = m.M
	if Y == 0 {
		goto h
	}
	g = Y
	goto p
H:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Z + 1
N:
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
O:
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto s
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ad = 1
	ae = b + 64
	q = D
	n = E
	goto I
P:
	ar = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[33])))
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[36])))
	bv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bu, H, bv)
	a = m.M
	if s == 0 {
		goto Q
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		h = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	h = s
	goto i
r:
	an = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[33])))
	G = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[37])))
	bq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bp, G, bq)
	a = m.M
	if r == 0 {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		j = c
		k = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
	j = c
	k = r
	goto c
J:
	bn = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	o = bn
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	bo = m.G5
	if o != bo {
		goto P
	}
	goto r
R:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto u
	}
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_GivenExceptionMatches(m, ap, bs)
	a = m.M
	if bt != 0 {
		goto S
	}
	d = c
	e = 202
	goto a
u:
	aq = Fn4020(m, G)
	a = m.M
	if aq != 0 {
		j = c
		k = aq
		goto c
	}
	d = c
	e = 202
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Q:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto v
	}
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, at, bx)
	a = m.M
	if by != 0 {
		goto T
	}
	d = c
	e = 203
	goto a
v:
	au = Fn4020(m, H)
	a = m.M
	if au != 0 {
		h = au
		goto i
	}
	d = c
	e = 203
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
C:
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = av + 1
U:
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aw + 1
V:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	az = b + 64
	i = I
	f = J
	aA = 1
	goto D
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	w = 203
	if f == 0 {
		d = c
		e = w
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		d = c
		e = w
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		d = c
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = w
	goto a
}
func Fn4283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aS, b, aT, E, F, S, aU, aV, j, y, aW, aX, aY, z, T int32
	var k, U, V, h, A, aZ, a0, a1, W, X, Y, Z, c, a2, a3, l int32
	var aa, ab, ac, ad, ae, a4, a5, q, a6, af, ag, a7, ah, G, a8, ai int32
	var a9, ba, d, bb, t, bc, bd, H, be, bf, bg, aj, f, bh, bi, bj int32
	var bk, bl, I, ak, al, bm, u, am, an, bn, ao, J, bo, ap, bp, bq int32
	var e, br, v, bs, bt, K, bu, bv, bw, aq, g, bx, by, bz, bA, bB int32
	var L, ar, as, bC, w, at, au, av, aw, ax, ay, bD, bE, bF, bG, az int32
	var bH, bI, aA, N, aB, aC, aD, O, aE, aF, aG, aH, i, r, aI, aJ int32
	var aK, n, o, aL, P, Q, B, C, aM, aN, s, p, aO, aP, D, aQ int32
	var aR, x int32
	var bJ int64
	_, _ = aY, a1
	R = 0
	aS = m.G0
	b = aS - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aT = m.G1
	bJ = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == R {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 45940
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 95378
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, A+94797, b)
	a = m.M
b:
	aK = m.G1
	Fn4144(m, aK+45916, 85, aK+2989)
	a = m.M
	x = 0
d:
	m.G0 = b + 64
	return x
e:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		x = p
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		x = p
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		x = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = p
	goto d
o:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		s = B
		p = C
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		s = B
		p = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = B
	p = C
	goto e
p:
	if h == 0 {
		s = P
		p = Q
		goto e
	}
	B = P
	C = Q
	goto o
a:
	aL = m.G1
	Fn4144(m, aL+45916, o, aL+2989)
	a = m.M
	P = n
	Q = V
	goto p
E:
	Y = m.G5
	if k == Y {
		O = Y
		goto j
	}
	Z = b + 60
	c = k
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a2 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[39])))
	l = Fn4143(m, a3, Z, -2147483647)
	a = m.M
	if l != 0 {
		goto G
	}
	n = c
	o = 89
	goto a
H:
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = U + 1
I:
	V = 0
	h = m.Env.PySet_New(m, V)
	a = m.M
	if h != 0 {
		goto E
	}
	n = k
	o = 88
	goto a
l:
	if l2 != 1 {
		goto D
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	k = z
	goto k
m:
	aU = m.G1
	aV = Fn4275(m, l3, l1+l2<<2, b+56, b+52, l2, E, aU+45940)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aV < 0 {
		goto H
	}
	if l2 != 0 {
		k = j
		goto k
	}
	if j != 0 {
		k = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 45940
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 95378
	aW = m.G10
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, y+94797, b+32)
	a = m.M
	goto b
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto m
c:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	n = c
	o = r
	goto a
j:
	aE = m.G11
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		aH = aE
		goto L
	}
	aG = m.G11
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	aH = aG
L:
	P = O
	Q = aH
	goto p
M:
	O = aD
	goto j
G:
	aa = m.Env.PySet_Contains(m, h, l)
	a = m.M
	if -1 < aa {
		ac = aa
		goto r
	}
	ab = Fn4284(m, h, l)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto r
	}
	i = l
	r = 89
	goto c
r:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto s
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if ac != 0 {
		O = c
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[39])))
	q = Fn4143(m, a5, Z, -2147483647)
	a = m.M
	if q == 0 {
		n = c
		o = 90
		goto a
	}
	a6 = m.Env.PySet_Add(m, h, q)
	a = m.M
	if a6 == -1 {
		i = q
		r = 90
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < af {
		goto t
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ag
	if ag != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	a7 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[40])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ai == 0 {
		goto N
	}
	a9 = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, G, ah)
	a = m.M
	d = a9
O:
	if d != 0 {
		goto P
	}
	n = c
	o = 92
	goto a
N:
	ba = m.Env.PyObject_GetAttr(m, G, ah)
	a = m.M
	d = ba
	goto O
P:
	bb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[41])))
	bc = m.G5
	if t != bc {
		goto Q
	}
	bd = m.G5
	if d != bd {
		goto f
	}
	u = 1
g:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	bn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[42])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ap == 0 {
		goto R
	}
	bp = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, J, ao)
	a = m.M
	e = bp
S:
	if e != 0 {
		goto T
	}
	n = c
	o = 93
	goto a
U:
	bm = m.Env.PyUnicode_Equal(m, d, t)
	a = m.M
	u = base.B2i32(bm != 0)
	goto g
f:
	aj = 92
	f = m.Env.PyObject_RichCompare(m, d, t, int32(2))
	a = m.M
	if f == 0 {
		i = d
		r = aj
		goto c
	}
	bh = m.G12
	if f == bh {
		goto w
	}
	bi = m.G11
	if f == bi {
		goto w
	}
	bj = m.G5
	if f != bj {
		goto V
	}
w:
	bk = m.G12
	I = base.B2i32(f == bk)
W:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if I < 0 {
		i = d
		r = aj
		goto c
	}
	u = I
	goto g
Q:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	be = m.G33
	if H == be {
		goto f
	}
	bf = m.G34
	if H != bf {
		goto X
	}
	if d != t {
		goto f
	}
	u = 1
	goto g
X:
	bg = m.G20
	if H != bg {
		goto f
	}
	if d != t {
		goto U
	}
	u = 1
	goto g
V:
	bl = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	I = bl
	goto W
v:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[43])))
	bF = m.Env.PyObject_GetOptionalAttr(m, c, bE, b+56)
	a = m.M
	if bF != 0 {
		goto Y
	}
	bG = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < az {
		goto Z
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = az + 1
Z:
	bI = m.G5
	N = bI
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	aD = m.G5
	if N != aD {
		c = N
		goto F
	}
	goto M
R:
	bq = m.Env.PyObject_GetAttr(m, J, ao)
	a = m.M
	e = bq
	goto S
T:
	br = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[44])))
	bs = m.G5
	if v != bs {
		goto ab
	}
	bt = m.G5
	if e != bt {
		goto h
	}
	w = 1
i:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if w == 0 {
		goto v
	}
	av = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		ay = av
		goto ac
	}
	ax = m.G12
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	ay = ax
ac:
	B = c
	C = ay
	goto o
ad:
	bC = m.Env.PyUnicode_Equal(m, e, v)
	a = m.M
	w = base.B2i32(bC != 0)
	goto i
h:
	aq = 93
	g = m.Env.PyObject_RichCompare(m, e, v, int32(2))
	a = m.M
	if g == 0 {
		i = e
		r = aq
		goto c
	}
	bx = m.G12
	if g == bx {
		goto A
	}
	by = m.G11
	if g == by {
		goto A
	}
	bz = m.G5
	if g != bz {
		goto ae
	}
A:
	bA = m.G12
	L = base.B2i32(g == bA)
af:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if L < 0 {
		i = e
		r = aq
		goto c
	}
	w = L
	goto i
ab:
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G33
	if K == bu {
		goto h
	}
	bv = m.G34
	if K != bv {
		goto ag
	}
	if e != v {
		goto h
	}
	w = 1
	goto i
ag:
	bw = m.G20
	if K != bw {
		goto h
	}
	if e != v {
		goto ad
	}
	w = 1
	goto i
ae:
	bB = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	L = bB
	goto af
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA != 0 {
		N = aA
		goto aa
	}
	n = c
	o = 96
	goto a
}
func Fn4650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, aZ, b, a0, C, D, Q, a1, a2, i, u, a3, a4, a5, v, R int32
	var h, S, a6, E, a7, p, T, w, a8, a9, ba, U, V, W, bb, bc int32
	var bd, X, Y, d, be, Z, bf, aa, bg, bh, f, x, ab, bi, bj, F int32
	var G, ac, ad, ae, af, q, ag, l, ah, H, j, ai, aj, ak, al, bk int32
	var am, bl, an, bm, bn, ao, ap, aq, ar, bo, I, bp, r, as, at, bq int32
	var br, bs, au, av, aw, e, bt, ax, bu, ay, bv, bw, g, y, az, bx int32
	var by, J, K, aA, aB, aC, aD, s, aE, n, aF, L, k, aG, aH, aI int32
	var aJ, bz, aK, bA, aL, bB, bC, aM, aN, aO, aP, aQ, aR, aS, aT, z int32
	var A, aU, aV, N, O, c, aW, o, B, aX, aY, t int32
	var bD int64
	_, _ = a5, ba
	P = 0
	aZ = m.G0
	b = aZ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	a0 = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bD
	if l3 == P {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto b
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 95378
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, w+94797, b)
	a = m.M
b:
	Y = m.G1
	Fn4470(m, Y+69864, 98, Y+1187)
	a = m.M
	t = 0
c:
	m.G0 = b + 64
	return t
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		t = o
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		t = o
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		t = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = o
	goto c
a:
	aW = m.G1
	Fn4470(m, aW+69864, c, aW+1187)
	a = m.M
	o = 0
	goto d
e:
	be = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[48])))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if aa == 0 {
		goto z
	}
	bg = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, d, Z)
	a = m.M
	f = bg
A:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto B
	}
	if 1073741823 < x {
		goto m
	}
	ab = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bj = m.G21
	if bi == bj {
		goto C
	}
	q = f
	ag = b + 60
	l = 0
	ah = -2147483648
D:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	j = Fn4463(m, q, ag, ah, H)
	a = m.M
	if l == H {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
f:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto n
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if j != 0 {
		goto E
	}
	c = 99
	goto a
F:
	W = m.Env.PyErr_Occurred(m)
	a = m.M
	if W == 0 {
		goto o
	}
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, W, bc)
	a = m.M
	if bd != 0 {
		goto G
	}
	c = 99
	goto a
H:
	if i == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
g:
	S = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[46])))
	E = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[47])))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, a6, E, a7)
	a = m.M
	if p == 0 {
		goto F
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		d = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = T + 1
	d = p
	goto e
k:
	if l2 != 1 {
		goto y
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < R {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	h = v
	goto g
l:
	a1 = m.G1
	a2 = Fn4623(m, l3, l1+l2<<2, b+56, b+52, l2, C, a1+74495)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a2 < 0 {
		goto H
	}
	if l2 != 0 {
		h = i
		goto g
	}
	if i != 0 {
		h = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 95378
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, u+94797, b+32)
	a = m.M
	goto b
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	goto l
o:
	X = Fn4473(m, E)
	a = m.M
	if X != 0 {
		d = X
		goto e
	}
	c = 99
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
z:
	bh = m.Env.PyObject_GetAttr(m, d, Z)
	a = m.M
	f = bh
	goto A
h:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = N
	goto a
p:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		c = z
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		c = z
		goto a
	}
	N = z
	O = A
	goto h
i:
	bt = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[50])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ay == 0 {
		goto K
	}
	bv = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	g = bv
L:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto M
	}
	if 1073741823 < y {
		goto q
	}
	az = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	by = m.G21
	if bx == by {
		goto N
	}
	s = g
	aE = b + 60
	n = 0
	aF = -2147483648
O:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	k = Fn4463(m, s, aE, aF, L)
	a = m.M
	if n == L {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if k != 0 {
		goto P
	}
	c = 100
	goto a
B:
	if x <= 1073741823 {
		goto Q
	}
	c = 99
	goto a
C:
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
S:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto s
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	q = F
	ag = b + 56
	l = G
	ah = 1
	goto D
E:
	bk = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[49])))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if an == 0 {
		goto T
	}
	bm = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, h, am, j)
	a = m.M
	ao = bm
U:
	if 0 <= ao {
		goto V
	}
	z = 99
	A = j
	goto p
T:
	bn = m.Env.PyObject_SetAttr(m, h, am, j)
	a = m.M
	ao = bn
	goto U
V:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	ar = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[46])))
	I = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[47])))
	bp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bo, I, bp)
	a = m.M
	if r == 0 {
		goto W
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		e = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	e = r
	goto i
W:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto u
	}
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, at, br)
	a = m.M
	if bs != 0 {
		goto X
	}
	c = 100
	goto a
u:
	au = Fn4473(m, I)
	a = m.M
	if au != 0 {
		e = au
		goto i
	}
	c = 100
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Q:
	av = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	aw = 99
	if av != 0 {
		c = aw
		goto a
	}
	N = aw
	O = d
	goto h
K:
	bw = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	g = bw
	goto L
M:
	if y <= 1073741823 {
		goto Y
	}
	c = 100
	goto a
N:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aA + 1
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aB + 1
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	s = J
	aE = b + 56
	n = K
	aF = 1
	goto O
P:
	bz = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[51])))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bA)+76))
	if aL == 0 {
		goto ab
	}
	bB = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, h, aK, k)
	a = m.M
	aM = bB
ac:
	if 0 <= aM {
		goto ad
	}
	z = 100
	A = k
	goto p
ab:
	bC = m.Env.PyObject_SetAttr(m, h, aK, k)
	a = m.M
	aM = bC
	goto ac
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		o = aP
		goto d
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	o = aR
	goto d
Y:
	aS = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	aT = 100
	if aS == 0 {
		N = aT
		O = e
		goto h
	}
	c = aT
	goto a
}
func Fn5033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, bm, b, g, bn, ad, ae, P, d, af, ag, bo, bp, bq, I, ah int32
	var c, br, ai, z, aj, bs, bt, bu, ak, bv, bw, al, bx, by, Q, J int32
	var am, an, ao, bz, ap, bA, bB, bC, aq, ar, bD, bE, bF, bG, bH, bI int32
	var bJ, R, as, bK, e, bL, bM, bN, at, au, av, aw, bO, A, S, ax int32
	var ay, t, bP, u, az, aA, j, aB, bQ, bR, v, T, aC, aD, aE, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, aF, aG, b0, k, aH, aI, f, b1, b2 int32
	var b3, aJ, aK, aL, aM, b4, B, U, aN, aO, w, b5, l, aP, aQ, b6 int32
	var n, C, aR, K, aS, aT, aU, D, b7, V, aV, aW, W, X, aX, aY int32
	var b8, aZ, Y, L, a0, x, a1, b9, ca, o, a2, a3, cb, Z, cc, aa int32
	var a4, a5, N, a6, a7, E, F, G, p, q, r, s, a8, a9, ba, bb int32
	var y, h, i, O, bc, bd, be, bf, bg, bh, ab, cd, bi, H, bj int32
	var ce, cf, bk, bl int64
	var cg float64
	_, _, _ = bq, bC, bF
	ac = 0
	bm = m.G0
	b = bm - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bn != 0 {
		bj = ac
		goto z
	}
	ad = 581
	ae = 0
	if l2 != 0 {
		goto A
	}
	y = ad
	h = ae
	i = 0
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if O == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	ab = 0
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cd == ab {
		H = ab
		goto d
	}
	bi = m.G1
	Fn5036(m)
	a = m.M
	Fn4859(m, bi+31976, y, bi+1878)
	a = m.M
	H = ab
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4870(m, l0)
	a = m.M
	bj = H
z:
	m.G0 = b + 48
	return bj
A:
	P = 0
	d = m.Env.PyList_New(m, P)
	a = m.M
	if d == P {
		y = ad
		h = ae
		i = P
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if af != 0 {
		goto B
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 85806
	bo = m.G37
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, ag+9457, b)
	a = m.M
	a6 = 582
	a7 = 0
C:
	E = a6
	F = 0
	G = a7
e:
	p = E
	q = 0
	r = F
	s = G
k:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if s == 0 {
		y = p
		h = q
		i = r
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		y = p
		h = q
		i = r
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		y = p
		h = q
		i = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	y = p
	h = q
	i = r
	goto b
B:
	I = 582
	ah = 0
	c = m.Env.PyObject_GetIter(m, af)
	a = m.M
	if c == 0 {
		E = I
		F = ah
		G = 0
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(br)+112))
	if ai == 0 {
		E = I
		F = ah
		G = c
		goto e
	}
D:
	z = m.T0[ai].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	if z != 0 {
		goto E
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto q
	}
	bs = m.G25
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn4866(m, aj, bt)
	a = m.M
	if bu != 0 {
		goto F
	}
	a6 = I
	a7 = c
	goto C
a:
	E = 581
	F = 0
	G = c
	goto e
G:
	p = 581
	q = a1
	r = o
	s = c
	goto k
r:
	b1 = m.G5
	if f != b1 {
		goto H
	}
	l = 2147483647
l:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto s
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	C = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if l < C {
		goto I
	}
	aR = C
J:
	if l < 0 {
		goto K
	}
	K = aR
L:
	aS = C + u
	aT = 0
	if aT < aS {
		goto M
	}
	aU = aT
N:
	if u < 0 {
		goto O
	}
	D = u
P:
	if D < K {
		goto Q
	}
	b7 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[52])))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= aV {
		W = V
		goto t
	}
	L = V
	a0 = aV
R:
	*(*int32)(unsafe.Add(a, uint32(L))) = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	x = L
u:
	a1 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	o = m.Env.PyNumber_Add(m, ca, x)
	a = m.M
	if o != 0 {
		goto S
	}
	p = 581
	q = a1
	r = 0
	s = c
	goto k
q:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		H = d
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		H = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = d
	goto d
F:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
E:
	ak = m.G5
	if z == ak {
		Q = ak
		goto v
	}
	bv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bw = m.G34
	if bv == bw {
		Q = z
		goto v
	}
	al = 0
	bx = Fn5026(m, b+44)
	a = m.M
	if bx < al {
		E = I
		F = al
		G = c
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Q = by
v:
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	if J == 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if bz == 0 {
		ap = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap + 40192
		bA = m.G16
		bB = *(*int32)(unsafe.Add(a, uint32(bA)))
		bC = m.Env.PyErr_Format(m, bB, ap+55760, b+16)
		a = m.M
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if aq == 0 {
		ar = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 50821
		bD = m.G16
		bE = *(*int32)(unsafe.Add(a, uint32(bD)))
		bF = m.Env.PyErr_Format(m, bE, ar+55760, b+32)
		a = m.M
		goto a
	}
	bG = m.G5
	if aq == bG {
		bH = m.G1
		bI = m.G10
		bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
		m.Env.PyErr_SetString(m, bJ, bH+58113)
		a = m.M
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		e = R
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
	bK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = bK
T:
	bL = m.G5
	if e != bL {
		goto U
	}
	u = 0
n:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	j = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bQ = m.G34
	bR = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[53])))
	if aB != bQ {
		goto V
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if T&1 == 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	f = v
	goto r
U:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+87)))
	if bN&1 == 0 {
		goto Y
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = int32(uint32(at) >> 3)
	switch au {
	case 0:
		u = au
		goto n
	case 1:
		goto Z
	default:
	}
	bO = m.Env.PyLong_AsSsize_t(m, e)
	a = m.M
	t = bO
f:
	if t != -1 {
		u = t
		goto n
	}
aa:
	bP = m.Env.PyErr_Occurred(m)
	a = m.M
	if bP == 0 {
		goto ab
	}
	p = 581
	q = e
	r = 0
	s = c
	goto k
Y:
	A = m.Env.PyNumber_Index(m, e)
	a = m.M
	if A == 0 {
		goto aa
	}
	S = Fn5029(m, A)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		t = S
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		t = S
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = S
	goto f
Z:
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at&2 != 0 {
		goto ac
	}
	aw = av
ad:
	t = aw
	goto f
ac:
	aw = 0 - av
	goto ad
ab:
	u = -1
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if k != 0 {
		f = k
		goto r
	}
	goto a
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aD != 0 {
		goto af
	}
	aG = aF
ag:
	b0 = m.Env.PyLong_FromLong(m, aG+3)
	a = m.M
	k = b0
	goto c
V:
	bX = m.G33
	if aB != bX {
		goto ah
	}
	cg = *(*float64)(unsafe.Add(a, uint32(j)+8))
	bY = m.Env.PyFloat_FromDouble(m, base.F64_add(cg, float64(3)))
	a = m.M
	k = bY
	goto c
W:
	aD = T & 2
	aE = int32(uint32(T) >> 3)
	if aE == 1 {
		goto ae
	}
	if aE != 2 {
		goto ai
	}
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	cf = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	bk = ce<<30 | cf
	if aD != 0 {
		goto aj
	}
	bl = bk
ak:
	bS = m.Env.PyLong_FromLongLong(m, bl+3)
	a = m.M
	k = bS
	goto c
ai:
	bT = m.G34
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+48))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, j, v)
	a = m.M
	k = bW
	goto c
aj:
	bl = 0 - bk
	goto ak
ah:
	bZ = m.Env.PyNumber_Add(m, j, v)
	a = m.M
	k = bZ
	goto c
af:
	aG = 0 - aF
	goto ag
H:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2)+87)))
	if b3&1 == 0 {
		goto al
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = int32(uint32(aJ) >> 3)
	switch aK {
	case 0:
		l = aK
		goto l
	case 1:
		goto am
	default:
	}
	b4 = m.Env.PyLong_AsSsize_t(m, f)
	a = m.M
	w = b4
g:
	if w != -1 {
		l = w
		goto l
	}
an:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 != 0 {
		goto a
	}
	l = -1
	goto l
al:
	B = m.Env.PyNumber_Index(m, f)
	a = m.M
	if B == 0 {
		goto an
	}
	U = Fn5029(m, B)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		w = U
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		w = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = U
	goto g
am:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aJ&2 != 0 {
		goto ao
	}
	aM = aL
ap:
	w = aM
	goto g
ao:
	aM = 0 - aL
	goto ap
x:
	X = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aX = int32(uint32(X)>>2) & 7
	if X&32 == 0 {
		goto aq
	}
	if X&64 != 0 {
		goto ar
	}
	aY = 28
as:
	aZ = n + aY
at:
	Y = m.Env.PyUnicode_FromKindAndData(m, aX, aZ+aX*D, K-D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Y
	if Y == 0 {
		goto a
	}
	x = Y
	goto u
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W
	x = W
	goto u
Q:
	if K != C {
		goto x
	}
	if D != 0 {
		goto x
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if aW < 1073741824 {
		L = n
		a0 = aW
		goto R
	}
	W = n
	goto t
I:
	aR = l
	goto J
K:
	K = C + l
	goto L
M:
	aU = aS
	goto N
O:
	D = aU
	goto P
aq:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	aZ = b8
	goto at
ar:
	aY = 20
	goto as
S:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb <= Z {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z + 1
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cc+Z<<2))) = o
	N = 0
o:
	if N == 0 {
		goto D
	}
	goto G
au:
	aa = m.Env.PyList_Append(m, d, o)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		N = aa
		goto o
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		N = aa
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	N = aa
	goto o
}
func Fn5384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aT, b, aU, D, E, P, F, aV, aW, h, v, aX, aY, aZ, w int32
	var Q, x, R, n, a0, G, a1, o, S, y, a2, a3, a4, T, U, V int32
	var a5, a6, a7, W, c, a8, a9, ba, bb, X, bc, H, bd, p, Y, Z int32
	var be, bf, bg, aa, j, bh, bi, I, J, ab, ac, ad, ae, af, q, k int32
	var ag, bj, bk, e, ah, ai, aj, ak, al, am, z, r, an, bl, bm, bn int32
	var bo, f, bp, ao, bq, ap, br, bs, aq, A, ar, as, bt, K, bu, s int32
	var at, au, bv, bw, bx, av, aw, ax, d, by, bz, L, N, ay, az, aA int32
	var aB, l, t, aC, aD, aE, aF, aG, aH, aI, i, aJ, B, aK, aL, aM int32
	var bA, bB, bC, bD, aN, aO, aP, g, C, aQ, aR, aS, u int32
	var bE int64
	_, _, _ = aZ, a4, bD
	O = 0
	aT = m.G0
	b = aT - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	aU = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	if l3 == O {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 42050
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 95378
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, y+94797, b+16)
	a = m.M
b:
	aS = m.G1
	Fn5134(m, aS+42030, 597, aS+2003)
	a = m.M
	u = 0
d:
	m.G0 = b + 112
	return u
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		u = g
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		u = g
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		u = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = g
	goto d
e:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aP = m.G1
	Fn5134(m, aP+42030, 598, aP+2003)
	a = m.M
	g = 0
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	bA = m.G1
	bB = m.G16
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, bA+55760, b)
	a = m.M
	goto e
p:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		g = B
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		g = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = B
	goto c
a:
	aJ = m.G1
	Fn5134(m, aJ+42030, i, aJ+2003)
	a = m.M
	B = 0
	goto p
f:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G21
	if by == bz {
		goto A
	}
	l = 0
	t = d
	aC = b + 84
	aD = -2147483646
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	aE = Fn5122(m, t, aC, aD)
	a = m.M
	if l == 0 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto g
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if aE != 0 {
		B = aE
		goto p
	}
	i = 600
	goto a
h:
	ax = m.G1
	Fn5134(m, ax+42030, 598, ax+2003)
	a = m.M
	g = 0
	goto c
i:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if a9 != 0 {
		goto C
	}
	aM = a8 + 51155
	goto o
D:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto E
	}
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_GivenExceptionMatches(m, V, a6)
	a = m.M
	if a7 == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
E:
	W = Fn5132(m, G)
	a = m.M
	if W == 0 {
		goto h
	}
	c = W
	goto i
F:
	if h == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
j:
	R = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[55])))
	G = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a0, G, a1)
	a = m.M
	if o == 0 {
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < S {
		c = o
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = S + 1
	c = o
	goto i
l:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < Q {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = Q + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	x = w
	goto j
m:
	F = 0
	aV = m.G1
	aW = Fn5294(m, l3, l1+l2<<2, b+80, F, b+76, l2, D, aV+42050, F)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aW < F {
		goto F
	}
	if l2 != 0 {
		x = h
		goto j
	}
	if h != 0 {
		x = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v + 42050
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v + 95378
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, v+94797, b+48)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto m
C:
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bb == 0 {
		aM = ba + 64134
		goto o
	}
	X = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[55])))
	H = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[57])))
	bd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bc, H, bd)
	a = m.M
	if p == 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		j = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
	j = p
r:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G21
	if bh == bi {
		goto J
	}
	af = b + 80 | 4
	q = c
	k = 0
	ag = -2147483644
K:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	e = Fn5122(m, q, af, ag)
	a = m.M
	if k == 0 {
		goto k
	}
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
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if e == 0 {
		goto h
	}
	z = 599
	r = m.G1
	an = 0
	bl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58])))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[59])))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[55])))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60])))
	f = Fn5118(m, r+716424, an, bl, n, bm, bn, bo)
	a = m.M
	if f == an {
		i = z
		goto a
	}
	bp = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[61])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if ap == 0 {
		goto L
	}
	br = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, e, ao, f)
	a = m.M
	aq = br
M:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if aq < 0 {
		goto N
	}
	if 1073741823 < A {
		goto u
	}
	ar = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	as = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[55])))
	K = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[62])))
	bu = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bt, K, bu)
	a = m.M
	if s == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		d = s
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = at + 1
	d = s
	goto f
I:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto P
	}
	be = m.G15
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_GivenExceptionMatches(m, Z, bf)
	a = m.M
	if bg == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aa = Fn5132(m, H)
	a = m.M
	if aa == 0 {
		goto e
	}
	j = aa
	goto r
J:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
R:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	af = b + 80
	q = I
	k = J
	ag = 5
	goto K
L:
	bs = m.Env.PyObject_SetAttr(m, e, ao, f)
	a = m.M
	aq = bs
	goto M
N:
	if 1073741823 < A {
		i = z
		goto a
	}
	aw = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		i = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = z
	goto a
O:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto w
	}
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, au, bw)
	a = m.M
	if bx != 0 {
		goto S
	}
	i = 600
	goto a
w:
	av = Fn5132(m, K)
	a = m.M
	if av != 0 {
		d = av
		goto f
	}
	i = 600
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
A:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
T:
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
U:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	l = N
	t = L
	aC = b + 80
	aD = 3
	goto B
}
func Fn5681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, a3, b, A, B, C, R, D, S, E, T, F, U, G, V, a4 int32
	var a5, W, a6, X, a7, Y, g, Z, a8, aa, a9, ab, h, ba, H, bb int32
	var I, bc, l, ac, ad, n, ae, J, K, L, af, N, ag, O, ah, bd int32
	var ai, be, aj, P, bf, ak, bg, al, i, bh, am, an, bi, bj, bk, d int32
	var e, bl, ao, ap, aq, c, bm, ar, bn, bo, as, at, bp, au, bq, av int32
	var br, bs, aw, bt, ax, bu, ay, bv, bw, az, bx, aA, by, aB, bz, bA int32
	var aC, aD, aE, aF, o, aG, f, p, aH, aI, q, aJ, aK, r, aL, aM int32
	var s, aN, aO, t, aP, aQ, Q, u, bB, bC, bD, v, aR, aS, w, aT int32
	var aU, x, aV, aW, y, aX, aY, z, aZ, a0, a1, j int32
	var a2, bE, bF, bG int64
	_, _, _ = bh, bk, bD
	k = 0
	a3 = m.G0
	b = a3 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a2
	A = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == k {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	bh = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	am = i + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 3 {
		goto B
	}
	an = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, i+94797, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto g
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	a1 = m.G1
	Fn5477(m, a1+73364, 347, a1+3391)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 24961
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, u+94797, b+32)
	a = m.M
	goto d
a:
	bl = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bm)+76))
	if ar == 0 {
		goto D
	}
	bn = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, aq)
	a = m.M
	as = bn
E:
	at = 0
	if at <= as {
		goto F
	}
	o = 348
j:
	aG = m.G1
	Fn5477(m, aG+73364, o, aG+3391)
	a = m.M
	f = at
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		j = f
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		j = f
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	if aQ != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = f
	goto c
o:
	switch l2 + -3 {
	case 0:
		J = k
		K = 0
		goto v
	case 1:
		ad = k
		goto w
	case 2:
		goto G
	default:
		goto y
	}
p:
	a4 = m.G1
	a5 = Fn5627(m, l3, l1+l2<<2, b+64, b+96, l2, B, a4+74495)
	a = m.M
	if a5 < 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if W != 0 {
		g = W
		goto H
	}
	a6 = m.G11
	X = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < X {
		goto I
	}
	a7 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a7))) = X + 1
I:
	Y = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	g = Y
H:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z != 0 {
		h = Z
		goto J
	}
	a8 = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aa {
		goto K
	}
	a9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(a9))) = aa + 1
K:
	ab = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	h = ab
J:
	if 2 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ba != 0 {
		goto L
	}
	Q = l2
	goto i
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto q
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto r
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto s
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	goto t
L:
	H = l2 + 1
	if H == 3 {
		d = h
		e = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+H<<2)))
	if bb == 0 {
		Q = H
		goto i
	}
	I = l2 + 2
	if I == 3 {
		d = h
		e = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+I<<2)))
	if bc == 0 {
		Q = I
		goto i
	}
	d = h
	e = g
	goto a
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	if K != 0 {
		P = K
		goto U
	}
	bd = m.G11
	ai = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ai {
		goto V
	}
	be = m.G11
	*(*int32)(unsafe.Add(a, uint32(be))) = ai + 1
V:
	aj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	P = aj
U:
	if J != 0 {
		d = J
		e = P
		goto a
	}
	bf = m.G11
	ak = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ak {
		goto W
	}
	bg = m.G11
	*(*int32)(unsafe.Add(a, uint32(bg))) = ak + 1
W:
	al = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	d = al
	e = P
	goto a
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	J = ad
	K = n
	goto v
G:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	ad = l
	goto w
z:
	am = i + 7675
	goto A
B:
	an = 3
	goto C
D:
	bo = m.Env.PyObject_SetAttr(m, c, ao, aq)
	a = m.M
	as = bo
	goto E
F:
	bp = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[67])))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if av == 0 {
		goto Z
	}
	br = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, c, au, ap)
	a = m.M
	aw = br
aa:
	if 0 <= aw {
		goto ab
	}
	o = 349
	goto j
Z:
	bs = m.Env.PyObject_SetAttr(m, c, au, ap)
	a = m.M
	aw = bs
	goto aa
ab:
	bt = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[68])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+76))
	if ay == 0 {
		goto ac
	}
	bv = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, c, ax, e)
	a = m.M
	az = bv
ad:
	if 0 <= az {
		goto ae
	}
	o = 350
	goto j
ac:
	bw = m.Env.PyObject_SetAttr(m, c, ax, e)
	a = m.M
	az = bw
	goto ad
ae:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[69])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+76))
	if aB == 0 {
		goto af
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, c, aA, d)
	a = m.M
	aC = bz
ag:
	if 0 <= aC {
		goto ah
	}
	o = 351
	goto j
af:
	bA = m.Env.PyObject_SetAttr(m, c, aA, d)
	a = m.M
	aC = bA
	goto ag
ah:
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		f = aD
		goto u
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	f = aF
	goto u
}
func Fn6423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, L, aW, N, z, A, O, B, P, C, aX, aY, Q, p, R int32
	var D, aZ, q, a0, a1, a2, r, S, T, s, U, E, t, V, u, W int32
	var F, a3, i, j, a4, a5, d, a6, X, a7, a8, a9, k, ba, Y, Z int32
	var aa, bb, bc, bd, v, ab, ac, ad, ae, be, w, af, ag, ah, l, ai int32
	var aj, ak, bf, G, bg, n, al, am, bh, bi, bj, an, e, bk, ao, bl int32
	var ap, bm, bn, c, x, aq, H, ar, I, bo, h, as, bp, bq, f, at int32
	var au, av, aw, ax, ay, az, br, bs, aA, aB, J, aC, aD, aE, K, aF int32
	var aG, aH, aI, aJ, aK, y, aL, aM, aN, aO, aP, aQ, g, aR, aS, aT int32
	var aU, o int32
	var bt int64
	_, _, _, _ = a2, a9, ba, bd
	aV = m.G0
	b = aV - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	L = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	bt = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 22050
	ba = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	Y = k + 7248
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	if l2 < 1 {
		goto C
	}
	Z = 2
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Z
	if l2 < 1 {
		goto E
	}
	aa = k + 24961
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, k+94797, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ab {
		goto f
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ac
	if ac != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	ad = m.G1
	Fn6298(m, ad+22038, 244, ad+1266)
	a = m.M
	o = 0
d:
	m.G0 = b + 96
	return o
b:
	if j == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if i == 0 {
		o = g
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		o = g
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = g
	goto d
m:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aQ = m.G1
	Fn6298(m, aQ+22038, 255, aQ+1266)
	a = m.M
	g = 0
	goto b
G:
	aN = m.G1
	Fn6298(m, aN+22038, 255, aN+1266)
	a = m.M
	g = 0
	goto b
H:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < ae {
		goto I
	}
	be = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[76])))
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < af {
		l = w
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
	l = w
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ak = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[73])))
	G = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[74])))
	bg = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bf, G, bg)
	a = m.M
	if n == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		e = n
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	e = n
q:
	bk = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[75])))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ap == 0 {
		goto K
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, e, ao)
	a = m.M
	c = bm
L:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto M
	}
	if 1073741823 < x {
		goto r
	}
	aq = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		I = H
		goto N
	}
	ar = H + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	I = ar
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bo = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[77])))
	if h == 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
P:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[78])))
	f = m.Env.PyObject_VectorcallMethod(m, bq, b+72, int32(-2147483647), h)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if f == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	aA = m.Env.PyObject_VectorcallMethod(m, bs, b+72, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto h
	}
	J = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		aD = J
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto h
	}
	aD = aC
R:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	if aA == 0 {
		goto a
	}
	y = aA
S:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		g = y
		goto b
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aM
	if aM != 0 {
		g = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = y
	goto b
v:
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[72])))
	d = m.Env.PyBytes_Join(m, a5, j)
	a = m.M
	if d == 0 {
		goto G
	}
	a6 = m.G5
	if d != a6 {
		goto H
	}
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 60250
	a7 = m.G4
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, X+95018, b+32)
	a = m.M
	goto m
i:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = F
	j = a3
	goto v
j:
	switch l2 + -1 {
	case 0:
		E = 0
		goto w
	case 1:
		goto T
	default:
		goto z
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
k:
	C = 0
	aX = m.G1
	aY = Fn6398(m, l3, l1+l2<<2, b+72, C, b+88, l2, z, aX+22050, C)
	a = m.M
	if aY < C {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q != 0 {
		D = Q
		goto U
	}
	p = *(*int32)(unsafe.Add(a, uint32(N)+8))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < R {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = R + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	D = p
U:
	if l2 != 0 {
		F = D
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ != 0 {
		F = D
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 22050
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 95378
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+94797, b+48)
	a = m.M
	goto e
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	goto k
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	goto l
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	if E != 0 {
		i = E
		j = t
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(N)+8))
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	F = u
	goto i
T:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	E = s
	goto w
A:
	Y = k + 7675
	goto B
C:
	Z = 1
	goto D
E:
	aa = k + 95378
	goto F
I:
	ag = 0
	ah = m.Env.PyUnicode_DecodeLatin1(m, d+16, ae, ag)
	a = m.M
	if ah == ag {
		goto m
	}
	l = ah
	goto o
a:
	aK = m.G1
	Fn6298(m, aK+22038, 256, aK+1266)
	a = m.M
	y = 0
	goto S
J:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto ab
	}
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_GivenExceptionMatches(m, am, bi)
	a = m.M
	if bj == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	an = Fn6301(m, G)
	a = m.M
	if an == 0 {
		goto a
	}
	e = an
	goto q
K:
	bn = m.Env.PyObject_GetAttr(m, e, ao)
	a = m.M
	c = bn
	goto L
x:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto a
M:
	if 1073741823 < x {
		goto a
	}
	aI = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto a
	}
	aJ = e
	goto x
O:
	if 1073741823 < I {
		goto a
	}
	K = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		aG = K
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF
ac:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH == 0 {
		aJ = c
		goto x
	}
	goto a
	goto a
}
func Fn6424(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, a6, b, S, T, B, C, U, D, V, E, a7, a8, W, p, X int32
	var F, Y, a9, Z, ba, aa, G, bb, q, bc, bd, be, r, ab, ac, s int32
	var ad, H, I, ae, t, af, ag, bf, ah, bg, ai, J, K, aj, bh, bi int32
	var L, bj, i, ak, f, bk, al, am, an, bl, bm, bn, u, ao, ap, v int32
	var aq, ar, as, at, bo, bp, bq, au, c, br, bs, N, O, av, aw, ax int32
	var ay, j, g, az, aA, aB, k, aC, aD, aE, aF, aG, bt, P, bu, l int32
	var aH, aI, bv, bw, bx, aJ, d, by, bz, Q, R, aK, aL, aM, aN, h int32
	var aO, n, aP, aQ, aR, aS, aT, aU, aV, aW, w, aX, aY, aZ, e, x int32
	var a0, a1, y, a2, a3, z, a4, a5, o int32
	var bA, bB int64
	_, _, _ = be, bk, bn
	A = 0
	a6 = m.G0
	b = a6 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == A {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 17044
	bk = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	al = f + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 1 {
		goto B
	}
	am = 2
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	if l2 < 1 {
		goto D
	}
	an = f + 24961
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = an
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, f+94797, b)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto e
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	as = m.G1
	Fn6298(m, as+17032, 258, as+1266)
	a = m.M
	o = 0
b:
	m.G0 = b + 96
	return o
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		o = e
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		o = e
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = e
	goto b
i:
	aZ = m.G1
	Fn6298(m, aZ+17032, 261, aZ+1266)
	a = m.M
	e = 0
	goto c
j:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = m.G21
	if br == bs {
		goto F
	}
	j = c
	g = 0
	az = b + 68
	aA = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	aB = 0
	k = Fn6282(m, j, az, aA, aB)
	a = m.M
	if g == aB {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto q
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if k == 0 {
		goto i
	}
	aG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[73])))
	P = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[83])))
	bu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bt, P, bu)
	a = m.M
	if l == 0 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		d = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aH + 1
	d = l
r:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = m.G21
	if by == bz {
		goto I
	}
	h = 0
	aO = b + 68
	n = d
	aP = -2147483646
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	aQ = 0
	aR = Fn6282(m, n, aO, aP, aQ)
	a = m.M
	if h == aQ {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if aR != 0 {
		w = aR
		goto K
	}
t:
	aW = m.G1
	Fn6298(m, aW+17032, 262, aW+1266)
	a = m.M
	w = 0
K:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		e = w
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		e = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = w
	goto c
L:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto M
	}
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, at, bp)
	a = m.M
	if bq == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	au = Fn6301(m, L)
	a = m.M
	if au == 0 {
		goto i
	}
	c = au
	goto j
m:
	aj = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bi = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[73])))
	L = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[82])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bi, L, bj)
	a = m.M
	if i == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		c = i
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ak + 1
	c = i
	goto j
n:
	switch l2 + -1 {
	case 0:
		H = A
		goto u
	case 1:
		goto N
	default:
		goto y
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
o:
	E = 0
	a7 = m.G1
	a8 = Fn6398(m, l3, l1+l2<<2, b+64, E, b+80, l2, B, a7+17044, E)
	a = m.M
	if a8 < E {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W != 0 {
		F = W
		goto O
	}
	p = *(*int32)(unsafe.Add(a, uint32(T)+8))
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	F = p
O:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y != 0 {
		G = Y
		goto Q
	}
	a9 = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Z {
		goto R
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = Z + 1
R:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	G = aa
Q:
	if l2 != 0 {
		J = G
		K = F
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bb != 0 {
		J = G
		K = F
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 17044
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 95378
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, q+94797, b+32)
	a = m.M
	goto d
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	goto o
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	goto p
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	if H != 0 {
		ag = H
		goto V
	}
	t = *(*int32)(unsafe.Add(a, uint32(T)+8))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = af + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	ag = t
V:
	bf = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ah {
		goto X
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = ah + 1
X:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	J = ai
	K = ag
	goto m
N:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	H = s
	goto u
z:
	al = f + 7675
	goto A
B:
	am = 1
	goto C
D:
	an = f + 95378
	goto E
F:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
Z:
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	j = N
	g = O
	az = b + 64
	aA = 3
	goto G
H:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ab
	}
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, aI, bw)
	a = m.M
	if bx == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aJ = Fn6301(m, P)
	a = m.M
	if aJ == 0 {
		goto t
	}
	d = aJ
	goto r
I:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aK {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aK + 1
ac:
	aL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aL {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aL + 1
ad:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	h = R
	aO = b + 64
	n = Q
	aP = 3
	goto J
}
func Fn7288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bj, b, d, bk, bl, aa, bm, bn, bo, q, ab, bp, bq, br, z, bs int32
	var bt, ac, ad, A, bu, ae, af, B, ag, ah, ai, bv, r, N, o, bw int32
	var aj, bx, O, ak, P, al, am, Q, R, an, w, S, ao, ap, by, bz int32
	var bA, x, aq, ar, as, at, au, av, e, aw, ax, C, ay, az, bB, aA int32
	var aB, bC, bD, bE, bF, f, aC, D, bG, bH, c, aD, T, aE, aF, aG int32
	var aH, bI, s, aI, bJ, bK, bL, aJ, aK, bM, bN, aL, g, aM, aN, E int32
	var aO, aP, bO, bP, y, aQ, U, aR, aS, aT, bQ, bR, t, aU, bS, bT int32
	var h, aV, aW, aX, aY, aZ, a0, a1, a2, a3, V, bU, bV, a4, a5, W int32
	var a6, a7, a8, F, G, a9, j, k, l, n, H, I, J, K, ba, bb int32
	var u, v, i, bc, X, bd, be, bf, bg, bh, p, Y, bW, bi, L, Z int32
	_, _, _ = br, bE, bL
	bj = m.G0
	b = bj - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bk {
	case 0:
		goto y
	case 1:
		goto z
	default:
		Z = 0
	}
m:
	m.G0 = b + 48
	return Z
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7019(m, l0)
	a = m.M
	Z = L
	goto m
a:
	Y = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW == Y {
		L = Y
		goto c
	}
	bi = m.G1
	Fn7208(m)
	a = m.M
	Fn7008(m, bi+31976, p, bi+4278)
	a = m.M
	L = Y
	goto c
d:
	if i == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto e
	}
	X = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	if X != 0 {
		be = X
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto e
	}
	be = bd
A:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if u == 0 {
		p = v
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		p = v
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		p = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = v
	goto a
n:
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		u = H
		v = I
		i = K
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		u = H
		v = I
		i = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = H
	v = I
	i = K
	goto d
b:
	if l == 0 {
		u = j
		v = k
		i = n
		goto d
	}
	H = j
	I = k
	J = l
	K = n
	goto n
f:
	a9 = 0
	j = a9
	k = F
	l = G
	n = a9
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	if C == 0 {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if aA != 0 {
		goto B
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB + 34037
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, aB+55760, b+16)
	a = m.M
	F = 653
	G = e
	goto f
g:
	aq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		L = as
		goto c
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	L = au
	goto c
q:
	ao = m.T0[S].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if ao != 0 {
		av = an
		e = w
		aw = ao
		ax = S
		goto o
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		x = w
		goto g
	}
	by = m.G25
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn7031(m, ap, bz)
	a = m.M
	if bA != 0 {
		goto C
	}
	F = 657
	G = w
	goto f
i:
	bw = m.G30
	aj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if N != bw {
		goto D
	}
	if aj <= r {
		x = o
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bx+r<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if ak < 1073741824 {
		am = ak
		Q = O
		goto r
	}
	R = O
s:
	av = r + 1
	e = o
	aw = R
	ax = 0
	goto o
z:
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ag
	if l2 != 0 {
		goto E
	}
	j = ag
	k = 656
	l = B
	n = 0
	goto b
y:
	bl = m.G5
	if l2 == bl {
		goto F
	}
	aa = 656
	if l2 == 0 {
		p = aa
		goto a
	}
	bm = m.G1
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.Env.PyErr_SetString(m, bo, bm+32934)
	a = m.M
	p = aa
	goto a
F:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q == 0 {
		ab = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = ab + 85806
		bp = m.G37
		bq = *(*int32)(unsafe.Add(a, uint32(bp)))
		br = m.Env.PyErr_Format(m, bq, ab+9457, b)
		a = m.M
		p = 657
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bs = m.G30
	if z == bs {
		goto G
	}
	bt = m.G31
	if z != bt {
		goto H
	}
G:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		r = ac
		N = z
		o = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
	r = ac
	N = z
	o = q
	goto i
H:
	A = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if A == 0 {
		p = 657
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if ae != 0 {
		an = -1
		w = A
		S = ae
		goto q
	}
	af = 0
	H = af
	I = 657
	J = A
	K = af
	goto n
E:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ai != 0 {
		an = ah
		w = B
		S = ai
		goto q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)+4))
	r = ah
	N = bv
	o = B
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
	R = Q
	goto s
D:
	if aj <= r {
		x = o
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(o+r<<2+16)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		R = P
		goto s
	}
	am = al
	Q = P
	goto r
C:
	m.Env.PyErr_Clear(m)
	a = m.M
	x = w
	goto g
B:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = m.Env.PyNumber_TrueDivide(m, aA, bF)
	a = m.M
	if f == 0 {
		F = 653
		G = e
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aC + 1
I:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bH, b+36, int32(-2147483647), D)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto j
	}
	T = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		aF = T
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE
J:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		j = D
		k = 654
		l = e
		n = 0
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aH + 1
K:
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if s == 0 {
		aI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 51033
		bJ = m.G16
		bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
		bL = m.Env.PyErr_Format(m, bK, aI+55760, b+32)
		a = m.M
		j = D
		k = 655
		l = e
		n = c
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ + 1
L:
	aK = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	aL = 0
	g = m.Env.PyObject_VectorcallMethod(m, bN, b+36, int32(-2147483646), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	E = 655
	if g == 0 {
		j = aL
		k = E
		l = e
		n = c
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aO + 1
M:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	y = m.Env.PyObject_VectorcallMethod(m, bP, b+36, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto k
	}
	U = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = U
	if U != 0 {
		aS = U
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR
N:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if y == 0 {
		j = 0
		k = E
		l = e
		n = c
		goto b
	}
	bQ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	bR = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[87])))
	if t == 0 {
		j = y
		k = E
		l = e
		n = c
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aU + 1
O:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[88])))
	h = m.Env.PyObject_VectorcallMethod(m, bT, b+36, int32(-2147483646), t)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto v
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto x
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if h == 0 {
		F = E
		G = e
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
P:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	a4 = m.Env.PyObject_VectorcallMethod(m, bV, b+36, int32(-2147483647), V)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto l
	}
	W = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	if W != 0 {
		a7 = W
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6
Q:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if a4 == 0 {
		j = 0
		k = 656
		l = e
		n = V
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = e
	Fn7030(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Z = a4
	goto m
}
func Fn7351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aU, b, aV, C, D, O, E, aW, aX, g, v, aY, aZ, a0, w int32
	var P, k, Q, a1, F, a2, l, R, x, a3, a4, a5, S, T, U, a6 int32
	var a7, a8, V, d, W, a9, G, ba, n, X, Y, bb, bc, bd, Z, c int32
	var be, aa, bf, ab, bg, bh, h, bi, bj, H, I, ac, ad, ae, af, o int32
	var i, ag, ah, ai, p, aj, ak, al, am, an, ao, ap, aq, y, J, bk int32
	var bl, bm, ar, as, bn, bo, e, at, au, av, aw, q, z, ax, r, ay int32
	var bp, bq, br, bs, j, az, aA, A, K, bt, bu, bv, aB, aC, bw, bx int32
	var L, aD, aE, aF, aG, aH, s, aI, aJ, aK, aL, t, aM, aN, aO, aP int32
	var aQ, f, B, aR, aS, aT, u int32
	var by int64
	_, _ = a0, a5
	N = 0
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	aV = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == N {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 64015
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 95378
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, x+94797, b)
	a = m.M
a:
	aT = m.G1
	Fn7008(m, aT+63996, 1200, aT+4278)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		u = f
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		u = f
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		u = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = f
	goto c
d:
	f = 0
	goto b
m:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if t == 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	aQ = m.G1
	Fn7008(m, aQ+63996, 1201, aQ+4278)
	a = m.M
	goto d
f:
	t = 0
	goto m
o:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if j == 0 {
		f = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		f = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		f = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = s
	goto b
q:
	aH = m.G1
	Fn7008(m, aH+63996, aG, aH+4278)
	a = m.M
	s = 0
	goto o
g:
	aF = m.G1
	Fn7008(m, aF+63996, 1201, aF+4278)
	a = m.M
	goto d
h:
	W = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[91])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[93])))
	ba = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a9, G, ba)
	a = m.M
	if n == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < X {
		c = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = X + 1
	c = n
r:
	be = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[94])))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ab == 0 {
		goto E
	}
	bg = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, k, aa)
	a = m.M
	h = bg
F:
	if h == 0 {
		t = c
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G21
	if bi == bj {
		goto G
	}
	o = c
	i = 0
	ag = b + 68
	ah = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	ai = 0
	p = Fn7000(m, o, ag, ah, ai)
	a = m.M
	if i == ai {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto i
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto s
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = b + 68
	aq = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[95])))
	J = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[96])))
	if J != bk {
		goto I
	}
	ar = 24
J:
	as = *(*int32)(unsafe.Add(a, uint32(y+ar)))
	if as == 0 {
		goto u
	}
	bn = m.T0[as].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, ap, -2147483646, 0)
	a = m.M
	e = bn
K:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if e == 0 {
		goto g
	}
	q = m.Env.PySet_New(m, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		goto L
	}
	if 1073741823 < z {
		goto x
	}
	ax = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	r = m.G1
	ay = 0
	bp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	br = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	j = Fn6999(m, r+746208, ay, bp, ay, bq, br, bs)
	a = m.M
	if j != 0 {
		goto M
	}
	aG = 1203
	goto q
N:
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U == 0 {
		goto O
	}
	a6 = m.G15
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, U, a7)
	a = m.M
	if a8 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	V = Fn7015(m, F)
	a = m.M
	if V == 0 {
		goto g
	}
	d = V
	goto h
P:
	if g == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
j:
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[92])))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, a1, F, a2)
	a = m.M
	if l == 0 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		d = l
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = R + 1
	d = l
	goto h
k:
	if l2 != 1 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	k = w
	goto j
l:
	E = 0
	aW = m.G1
	aX = Fn7196(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aW+64015, E)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX < E {
		goto P
	}
	if l2 != 0 {
		k = g
		goto j
	}
	if g != 0 {
		k = g
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 64015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 95378
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, v+94797, b+32)
	a = m.M
	goto a
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto S
	}
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Y, bc)
	a = m.M
	if bd == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	Z = Fn7015(m, G)
	a = m.M
	if Z == 0 {
		goto f
	}
	c = Z
	goto r
E:
	bh = m.Env.PyObject_GetAttr(m, k, aa)
	a = m.M
	h = bh
	goto F
G:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
T:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
U:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto y
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	o = H
	i = I
	ag = b + 64
	ah = 2
	goto H
u:
	bo = m.Env.PyObject_VectorcallDict(m, y, ap, int32(-2147483646), int32(0))
	a = m.M
	e = bo
	goto K
I:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bl&8 == 0 {
		goto u
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ar = bm
	goto J
L:
	if 1073741823 < z {
		goto z
	}
	aD = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aE = m.G1
	Fn7008(m, aE+63996, 1201, aE+4278)
	a = m.M
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	az = b + 68
	aA = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[100])))
	K = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[96])))
	if K != bt {
		goto V
	}
	aB = 24
W:
	aC = *(*int32)(unsafe.Add(a, uint32(A+aB)))
	if aC == 0 {
		goto A
	}
	bw = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, az, -2147483646, 0)
	a = m.M
	L = bw
X:
	if L != 0 {
		s = L
		goto o
	}
	aG = 1206
	goto q
A:
	bx = m.Env.PyObject_VectorcallDict(m, A, az, int32(-2147483646), int32(0))
	a = m.M
	L = bx
	goto X
V:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if bu&8 == 0 {
		goto A
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)+28))
	aB = bv
	goto W
}
func Fn7703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, aW, b, aX, H, I, S, J, aY, aZ, l, B, a0, a1, a2, C int32
	var T, s, U, D, V, a3, W, X, t, a4, E, a5, a6, a7, Y, Z int32
	var a8, aa, ab, ac, ad, ae, af, c, ag, ah, a9, K, ba, u, ai, aj int32
	var bb, bc, bd, ak, h, be, al, bf, am, bg, bh, i, F, an, bi, bj int32
	var L, N, ao, ap, aq, ar, o, v, as, at, bk, g, au, av, aw, ax int32
	var p, f, ay, bl, bm, bn, az, bo, bp, bq, w, br, bs, bt, bu, q int32
	var x, bv, bw, O, P, aA, aB, aC, aD, aE, y, r, aF, j, aG, aH int32
	var aI, aJ, aK, aL, z, aM, aN, aO, aP, Q, aQ, d, e, aR, k, n int32
	var aS, aT, G, aU, aV, A int32
	var bx int64
	_, _, _ = a2, a4, a7
	R = 0
	aW = m.G0
	b = aW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	aX = m.G1
	bx = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bx
	if l3 == R {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 49146
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 95378
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, E+94797, b)
	a = m.M
b:
	af = m.G1
	Fn7631(m, af+49116, 122, af+1963)
	a = m.M
	A = 0
d:
	m.G0 = b + 64
	return A
c:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		A = k
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aU {
		A = k
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aV
	if aV != 0 {
		A = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = k
	goto d
a:
	aR = m.G1
	Fn7631(m, aR+49116, d, aR+1963)
	a = m.M
	k = 0
	n = e
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
z:
	ah = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[104])))
	K = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[105])))
	ba = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, a9, K, ba)
	a = m.M
	if u == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ai {
		h = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ai + 1
	h = u
n:
	be = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[106])))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if am == 0 {
		goto B
	}
	bg = m.T0[am].(func(*base.Module, int32, int32) int32)(m, h, al)
	a = m.M
	i = bg
C:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto D
	}
	if 1073741823 < F {
		goto o
	}
	an = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = m.G21
	if bi == bj {
		goto E
	}
	o = 0
	v = i
	as = b + 60
	at = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	g = Fn7630(m, v, as, at)
	a = m.M
	if o == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto f
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	p = 131
	if g == 0 {
		d = p
		e = c
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto e
	}
	ay = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[107])))
	bm = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	bn = m.Env.PyDict_SetItem(m, f, bl, bm)
	a = m.M
	if bn < 0 {
		goto e
	}
	az = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[109])))
	bp = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[108])))
	bq = m.Env.PyDict_SetItem(m, f, bo, bp)
	a = m.M
	if bq < 0 {
		goto e
	}
	w = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111])))
	bt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	bu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112])))
	q = Fn7628(m, w+751584, br, c, bs, bt, bu)
	a = m.M
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = f
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	if x == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = m.G21
	if bv == bw {
		goto G
	}
	aE = b + 60
	y = g
	r = 0
	aF = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	j = Fn7630(m, y, aE, aF)
	a = m.M
	if r == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if j == 0 {
		d = p
		e = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= z {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	if z == 1073741823 {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		k = j
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = j
	n = c
	goto c
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+152))
	aa = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if aa != 0 {
		c = aa
		goto m
	}
	ab = 122
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		d = ab
		e = ac
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	d = ab
	e = ae
	goto a
I:
	if l == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Y {
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Z
	if Z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	U = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[102])))
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[103])))
	if V < 1 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if a3 != 12 {
		goto s
	}
	W = m.G1
	X = V + -1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103]))) = X
	t = *(*int32)(unsafe.Add(a, uint32(W+895124+X<<2)+516))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	a4 = m.Env.PyObject_Init(m, t, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	c = t
	goto m
j:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	s = C
	goto i
k:
	J = 0
	aY = m.G1
	aZ = Fn7692(m, l3, l1+l2<<2, b+56, J, b+52, l2, H, aY+49146, J)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aZ < J {
		goto I
	}
	if l2 != 0 {
		s = l
		goto i
	}
	if l != 0 {
		s = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 49146
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 95378
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, B+94797, b+32)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto k
A:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto t
	}
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, aj, bc)
	a = m.M
	if bd != 0 {
		goto L
	}
	d = 131
	e = c
	goto a
t:
	ak = Fn7638(m, K)
	a = m.M
	if ak != 0 {
		h = ak
		goto n
	}
	d = 131
	e = c
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
B:
	bh = m.Env.PyObject_GetAttr(m, h, al)
	a = m.M
	i = bh
	goto C
D:
	Q = 131
	if 1073741823 < F {
		d = Q
		e = c
		goto a
	}
	aQ = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		d = Q
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = Q
	e = c
	goto a
E:
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
M:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ap {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + 1
N:
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	o = N
	v = L
	as = b + 56
	at = 2
	goto F
e:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if f == 0 {
		d = p
		e = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		d = p
		e = c
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		d = p
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = p
	e = c
	goto a
G:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
O:
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
P:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aE = b + 56
	y = O
	r = P
	aF = 2
	goto H
}
func Fn7827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a3, b, Y, a4, Z, I, J, aa, K, ab, a5, a6, ac, s, ad, L int32
	var a7, t, a8, a9, ba, u, ae, af, v, ag, N, w, ah, x, ai, O int32
	var bb, e, P, y, bc, bd, be, Q, n, bf, aj, ak, al, bg, bh, bi int32
	var z, am, an, ao, bj, ap, bk, f, aq, o, ar, as, k, bl, R, l int32
	var bm, at, S, au, T, av, bn, g, p, h, q, U, bo, bp, bq, aw int32
	var A, ax, ay, az, aA, aB, aC, aD, i, aE, aF, aG, aH, V, aI, aJ int32
	var W, aK, aL, X, aM, aN, aO, aP, B, C, D, aQ, aR, j, d, E int32
	var aS, aT, F, aU, aV, aW, aX, aY, c, G, aZ, a0, H, a1, a2, r int32
	var br int64
	_, _, _ = ba, bf, bi
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a4
	br = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = br
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 58182
	bf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto B
	}
	aj = n + 7248
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 1 {
		goto D
	}
	ak = 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	if l2 < 1 {
		goto F
	}
	al = n + 24961
G:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, n+94797, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	ao = m.G1
	Fn7722(m, ao+58152, 24, ao+1923)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		r = c
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		r = c
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a2
	if a2 != 0 {
		r = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = c
	goto d
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if E == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aY = m.G1
	Fn7722(m, aY+58152, j, aY+1923)
	a = m.M
	c = 0
	goto a
H:
	bj = m.G5
	if P == bj {
		goto q
	}
	ap = 0
	bk = m.Env.PyObject_IsInstance(m, e, P)
	a = m.M
	switch bk + 1 {
	case 0:
		j = 68
		d = ap
		goto b
	case 1:
		goto q
	default:
	}
	f = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	if f != 0 {
		goto I
	}
	j = 69
	d = ap
	goto b
r:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	bc = m.G5
	if e != bc {
		goto H
	}
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[115])))
	Q = m.Env.PyObject_GetIter(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	if Q != 0 {
		c = Q
		goto a
	}
	j = 66
	d = y
	goto b
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	e = bb
	P = O
	goto r
n:
	switch l2 + -1 {
	case 0:
		N = 0
		goto s
	case 1:
		goto J
	default:
		goto A
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
o:
	a5 = m.G1
	a6 = Fn7817(m, l3, l1+l2<<2, b+64, b+80, l2, I, a5+58182)
	a = m.M
	if a6 < 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac != 0 {
		L = ac
		goto K
	}
	s = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	L = s
K:
	if l2 != 0 {
		O = L
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a7 != 0 {
		O = L
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 58182
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, t+94797, b+32)
	a = m.M
	goto e
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	goto o
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto p
s:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ah {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ah + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	if N != 0 {
		e = w
		P = N
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ai {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ai + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	O = x
	goto k
J:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	N = v
	goto s
B:
	aj = n + 7675
	goto C
D:
	ak = 1
	goto E
F:
	al = n + 95378
	goto G
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		j = B
		d = C
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		j = B
		d = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = B
	d = C
	goto b
q:
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(k)+92))
	R = bl
R:
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	if l == 0 {
		goto S
	}
	bm = m.G5
	if l != bm {
		goto T
	}
S:
	at = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if at != 0 {
		R = at
		goto R
	}
	S = 0
	g = S
	p = S
	h = S
U:
	q = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if q != 0 {
		goto V
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = Fn7828(m, k, bp)
	a = m.M
	if bq != 0 {
		goto W
	}
	Fn7829(m, k, g, p, h)
	a = m.M
	j = 72
	d = U
	goto b
I:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	o = m.Env.PyObject_GetIter(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	if o == 0 {
		B = 69
		C = 0
		D = f
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		c = o
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = o
	goto a
T:
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
Y:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
Z:
	bn = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	g = T
	p = l
	h = bn
	goto U
W:
	aD = m.G1
	Fn7722(m, aD+58152, 72, aD+1923)
	a = m.M
	Fn7826(m, k, b+92, b+64, b+88)
	a = m.M
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		goto u
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	aF = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if aF == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
w:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
x:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	Fn7829(m, k, g, p, h)
	a = m.M
	c = aF
	goto a
V:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = p
	if A == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	if g == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if h == 0 {
		c = q
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		c = q
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = q
	goto a
u:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn7829(m, k, g, p, h)
	a = m.M
	aP = 74
	if aO == 0 {
		j = aP
		d = i
		goto b
	}
	B = aP
	C = i
	D = aO
	goto t
}
func Fn8479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, Q, aV, q, R, G, S, H, T, aW, aX, I, U, J, V int32
	var r, aY, aZ, a0, a1, a2, W, K, L, X, a3, Y, Z, N, h, i int32
	var a4, a5, a6, a7, aa, f, a8, a9, ba, s, ab, ac, ad, ae, t, O int32
	var bb, bc, bd, af, ag, be, bf, d, ah, ai, aj, ak, bg, bh, al, c int32
	var am, P, an, ao, ap, bi, u, aq, bj, bk, bl, bm, ar, as, at, au int32
	var av, bn, aw, bo, ax, bp, bq, e, br, bs, bt, bu, ay, bv, bw, az int32
	var j, v, aA, aB, aC, aD, w, k, aE, aF, aG, aH, l, n, aI, x int32
	var y, z, A, aJ, aK, g, B, aL, aM, C, aN, aO, o, D, bx, by int32
	var bz, E, aP, aQ, F, aR, aS, aT, p int32
	var bA int64
	_, _ = a0, bz
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bA = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto m
	}
	R = l1 + l2<<2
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
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24961
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, r+94797, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	aT = m.G1
	Fn8063(m, aT+78915, 2009, aT+1558)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24961
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, D+94797, b+32)
	a = m.M
	goto c
z:
	o = h + 2
	goto a
A:
	o = h + 3
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto B
	}
	a8 = m.G1
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+45664)
	a = m.M
	l = 0
	n = 2010
g:
	aI = m.G1
	Fn8063(m, aI+78915, n, aI+1558)
	a = m.M
	x = 0
	y = l
o:
	if y == 0 {
		g = x
		goto j
	}
	z = x
	A = y
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		g = z
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		g = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = z
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		p = g
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		p = g
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		p = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = g
	goto e
p:
	W = (2 - l2) & 3
	if W == 0 {
		N = l2
		goto D
	}
	K = l2
	L = b + 56 + l2<<2
	X = W
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a3 == 0 {
		o = K
		goto a
	}
	Y = K + 1
	Z = X + -1
	if Z != 0 {
		K = Y
		L = L + 4
		X = Z
		goto E
	}
	N = Y
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = N
	i = b + 56 + N<<2
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a4 == 0 {
		o = h
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a5 != 0 {
		goto G
	}
	o = h + 1
	goto a
w:
	a1 = m.G1
	a2 = Fn8248(m, l3, R, b+64, b+56, l2, q, a1+79267)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aW = m.G1
	aX = Fn8248(m, l3, R, b+64, b+56, l2, q, aW+79267)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto n
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a6 == 0 {
		goto z
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a7 == 0 {
		goto A
	}
	aa = h + 4
	if aa != 2 {
		h = aa
		i = i + 16
		goto F
	}
	goto f
B:
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + 1
L:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[118])))
	O = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[119])))
	if O != bb {
		goto M
	}
	af = 24
N:
	ag = *(*int32)(unsafe.Add(a, uint32(t+af)))
	if ag == 0 {
		goto q
	}
	be = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, ad, -2147483646, 0)
	a = m.M
	d = be
O:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aj = 2010
	if d != 0 {
		goto P
	}
	l = 0
	n = aj
	goto g
q:
	bf = m.Env.PyObject_VectorcallDict(m, t, ad, int32(-2147483646), int32(0))
	a = m.M
	d = bf
	goto O
M:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bc&8 == 0 {
		goto q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)+28))
	af = bd
	goto N
P:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	al = 0
	c = m.Env.PyObject_VectorcallMethod(m, bh, b+64, int32(-2147483646), al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto l
	}
	P = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		ao = P
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto l
	}
	ao = an
R:
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if c == 0 {
		l = al
		n = aj
		goto g
	}
	bi = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[121])))
	if c != u {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
T:
	z = u
	A = c
	goto C
S:
	bj = m.G12
	if c == bj {
		goto s
	}
	bk = m.G11
	if c == bk {
		goto s
	}
	bl = m.G5
	if c != bl {
		goto U
	}
s:
	bm = m.G12
	as = base.B2i32(c == bm)
V:
	if as != 0 {
		goto W
	}
	at = m.G11
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < au {
		w = at
		goto h
	}
	av = m.G11
	*(*int32)(unsafe.Add(a, uint32(av))) = au + 1
	x = av
	y = c
	goto o
U:
	ar = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ar {
		as = ar
		goto V
	}
	l = c
	n = 2013
	goto g
b:
	l = c
	n = 2015
	goto g
t:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
h:
	x = w
	y = c
	goto o
W:
	bn = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[122])))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ax == 0 {
		goto X
	}
	bp = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, s, aw)
	a = m.M
	e = bp
Y:
	if e == 0 {
		goto b
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[122])))
	bt = m.Env.PyObject_GetOptionalAttr(m, ac, bs, b+64)
	a = m.M
	if bt != 0 {
		goto Z
	}
	bu = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ay {
		goto aa
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ay + 1
aa:
	bw = m.G5
	j = bw
ab:
	v = Fn8350(m, e, j)
	a = m.M
	if v == 0 {
		k = j
		goto t
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		w = v
		goto h
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		w = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	w = v
	goto h
X:
	bq = m.Env.PyObject_GetAttr(m, s, aw)
	a = m.M
	e = bq
	goto Y
Z:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az != 0 {
		j = az
		goto ab
	}
	k = 0
	goto t
}
func Fn9006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bg, b, bh, af, R, S, ag, bi, bj, j, T, ah, U, ai, k int32
	var bk, aj, ak, bl, bm, bn, al, am, V, an, W, z, q, ao, ap, bo int32
	var c, aq, bp, ar, bq, br, bs, bt, as, at, bu, bv, au, bw, av, aw int32
	var ax, ay, i, az, aA, bx, by, X, Y, aB, aC, bz, A, B, r, Z int32
	var aa, h, aD, aE, aF, aG, C, e, f, bA, l, aH, aI, aJ, D, aK int32
	var aL, aM, aN, aO, bB, bC, bD, bE, bF, bG, bH, d, ab, bI, s, bJ int32
	var bK, ac, bL, bM, bN, g, bO, bP, bQ, bR, bS, ad, aP, aQ, bT, t int32
	var aR, aS, aT, bU, aU, aV, aW, aX, aY, u, E, F, G, aZ, a0, a1 int32
	var a2, v, w, x, a3, H, I, J, K, a4, a5, L, N, O, P, a6 int32
	var a7, a8, n, o, p, a9, ba, bb, bc, Q, bd, be, bf, y int32
	var bV int64
	_, _, _ = bn, bs, bF
	ae = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	bh = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ae {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R <= -1 {
		goto a
	}
	if R == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 22882
	bk = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	if -1 < l2 {
		goto E
	}
	aj = k + 7675
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if -1 < l2 {
		goto G
	}
	ak = k + 24961
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, k+94797, b)
	a = m.M
a:
	bf = m.G1
	Fn8838(m, bf+22861, 1951, bf+3178)
	a = m.M
	y = 0
b:
	m.G0 = b + 80
	return y
r:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	bo = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[124])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bp = m.G5
	if c != bp {
		goto J
	}
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 18391
	bq = m.G4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, ar+95018, b+32)
	a = m.M
	bt = m.G5
	as = 0
	H = bt
	I = as
	J = as
	K = 1952
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		L = I
		N = J
		O = K
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		L = I
		N = J
		O = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	L = I
	N = J
	O = K
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	a8 = m.G1
	Fn8838(m, a8+22861, O, a8+3178)
	a = m.M
	n = 0
	o = L
	p = N
s:
	if p == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		y = n
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bd {
		y = n
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	if be != 0 {
		y = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = n
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ao = q
	goto r
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
	q = z
	goto c
L:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= an {
		q = V
		goto c
	}
	W = an
	z = V
	goto l
M:
	if j == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
p:
	switch l2 {
	case 0:
		goto N
	case 1:
		goto L
	default:
		goto D
	}
q:
	bi = m.G1
	bj = Fn8934(m, l3, l1+l2<<2, b+56, b+64, l2, R, bi+22882)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj < 0 {
		goto M
	}
	if j != 0 {
		ao = j
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if ah < 1073741824 {
		W = ah
		z = T
		goto l
	}
	q = T
	goto c
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto q
N:
	U = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if ai < 1073741824 {
		W = ai
		z = U
		goto l
	}
	q = U
	goto c
E:
	aj = k + 7248
	goto F
G:
	ak = k + 95378
	goto H
J:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G9
	bv = m.G1
	if at == bu {
		goto P
	}
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[125])))
	bw = m.G32
	if at != bw {
		goto Q
	}
P:
	av = m.Env.PyDict_Size(m, c)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw <= 1073741823 {
		goto R
	}
	r = c
	Z = 1
	aa = av
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	if r != 0 {
		h = r
		aD = Z
		aE = aa
		goto u
	}
	a1 = 0
	a2 = 1952
S:
	v = 0
	w = a1
	x = a2
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == 0 {
		L = v
		N = w
		O = x
		goto h
	}
	H = a3
	I = v
	J = w
	K = x
	goto K
u:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	e = C
	f = C
w:
	bA = Fn9003(m, h, aE, b+76, b+68, b+72, aD)
	a = m.M
	switch bA + 1 {
	case 0:
		E = e
		F = f
		G = 1952
		goto T
	case 1:
		goto U
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == aJ {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	if aN == 0 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if aO != 0 {
		goto W
	}
V:
	bB = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = m.G1
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, bC+58379, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	u = 1953
d:
	E = D
	F = l
	G = u
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		v = E
		w = F
		x = G
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		v = E
		w = F
		x = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = E
	w = F
	x = G
	goto m
x:
	h = i
	aD = ay
	aE = 0
	goto u
Q:
	if au == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ay = 0
	i = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483647), ay)
	a = m.M
	if i != 0 {
		goto Y
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	a1 = az
	a2 = 1952
	goto S
R:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + ax
	r = c
	Z = ax
	aa = av
	goto t
e:
	r = A
	Z = 0
	aa = B
	goto t
X:
	bz = m.Env.PyObject_GetIter(m, c)
	a = m.M
	A = bz
	B = 0
	goto e
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bx = m.G31
	if aA == bx {
		goto x
	}
	by = m.G30
	if aA == by {
		goto x
	}
	X = m.Env.PyObject_GetIter(m, i)
	a = m.M
	Y = 0
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		A = X
		B = Y
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		A = X
		B = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = X
	B = Y
	goto e
U:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		n = aW
		o = e
		p = f
		goto s
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	n = aY
	o = e
	p = f
	goto s
Z:
	u = 1954
	goto d
W:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[126])))
	d = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, l, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ab = 1953
	if d == 0 {
		u = ab
		goto d
	}
	bI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[127])))
	bJ = m.G5
	if s != bJ {
		goto aa
	}
	bK = m.G5
	if d != bK {
		goto f
	}
	t = 1
g:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	if t == aT {
		e = D
		f = l
		goto w
	}
	bU = m.Env.PyObject_SetItem(m, ao, l, D)
	a = m.M
	if 0 <= bU {
		e = D
		f = l
		goto w
	}
	goto Z
ab:
	bT = m.Env.PyUnicode_Equal(m, d, s)
	a = m.M
	t = base.B2i32(bT != 0)
	goto g
f:
	g = m.Env.PyObject_RichCompare(m, d, s, int32(2))
	a = m.M
	if g == 0 {
		u = ab
		goto d
	}
	bO = m.G12
	if g == bO {
		goto A
	}
	bP = m.G11
	if g == bP {
		goto A
	}
	bQ = m.G5
	if g != bQ {
		goto ac
	}
A:
	bR = m.G12
	ad = base.B2i32(g == bR)
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if ad < 0 {
		u = ab
		goto d
	}
	t = ad
	goto g
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G33
	if ac == bL {
		goto f
	}
	bM = m.G34
	if ac != bM {
		goto ae
	}
	if d != s {
		goto f
	}
	t = 1
	goto g
ae:
	bN = m.G20
	if ac != bN {
		goto f
	}
	if d != s {
		goto ab
	}
	t = 1
	goto g
ac:
	bS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ad = bS
	goto ad
}
func Fn9554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, u, Q, B, R, C, S, aT, aU, D, T, E, U int32
	var v, aV, aW, aX, aY, aZ, V, F, G, W, a0, X, Y, H, i, j int32
	var a1, a2, a3, a4, Z, aa, a5, a6, a7, I, a8, n, ab, ac, a9, ba int32
	var bb, ad, e, bc, bd, J, K, ae, af, ag, ah, o, ai, k, aj, c int32
	var ak, al, am, an, be, bf, bg, bh, ao, ap, h, aq, ar, bi, L, bj int32
	var p, as, at, bk, bl, bm, au, av, aw, f, bn, bo, N, O, ax, ay int32
	var az, aA, q, aB, aC, l, g, aD, aE, aF, aG, r, aH, d, w, aI int32
	var aJ, x, aK, aL, s, y, bp, bq, br, z, aM, aN, A, aO, aP, aQ int32
	var t int32
	var bs int64
	_, _ = aX, br
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto l
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 34106
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24961
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+94797, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aQ = m.G1
	Fn9497(m, aQ+34084, 116, aQ+4169)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 34106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+94797, b+32)
	a = m.M
	goto d
z:
	s = i + 2
	goto c
A:
	s = i + 3
	goto c
g:
	aa = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[130])))
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[131])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a7, I, a8)
	a = m.M
	if n == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		e = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	e = n
n:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G21
	if bc == bd {
		goto C
	}
	o = e
	ai = b + 60
	k = 0
	aj = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn9492(m, o, ai, aj)
	a = m.M
	if k == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if c == 0 {
		goto a
	}
	be = m.G12
	if c == be {
		goto p
	}
	bf = m.G11
	if c == bf {
		goto p
	}
	bg = m.G5
	if c != bg {
		goto E
	}
p:
	bh = m.G12
	ap = base.B2i32(c == bh)
F:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == 0 {
		goto G
	}
	if 1073741823 < h {
		goto q
	}
	aq = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ar = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[130])))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[132])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bi, L, bj)
	a = m.M
	if p == 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		f = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
	f = p
r:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G21
	if bn == bo {
		goto I
	}
	q = f
	aB = -2147483647
	aC = b + 60
	l = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	g = Fn9492(m, q, aC, aB)
	a = m.M
	if l == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if g == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	if r == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		d = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		t = d
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		t = d
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		t = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = d
	goto f
t:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 72 + l2<<2
	W = V
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 == 0 {
		s = F
		goto c
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto L
	}
	H = X
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = H
	j = b + 72 + H<<2
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		s = i
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto N
	}
	s = i + 1
	goto c
w:
	aY = m.G1
	aZ = Fn9536(m, l3, Q, b+56, b+72, l2, u, aY+34106)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto t
l:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aT = m.G1
	aU = Fn9536(m, l3, Q, b+56, b+72, l2, u, aT+34106)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto A
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto M
	}
	goto g
a:
	aH = m.G1
	Fn9497(m, aH+34084, 117, aH+4169)
	a = m.M
	d = 0
	goto b
B:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ac, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn9494(m, I)
	a = m.M
	if ad == 0 {
		goto a
	}
	e = ad
	goto n
C:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
U:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	o = J
	ai = b + 56
	k = K
	aj = 2
	goto D
V:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ao < 0 {
		goto V
	}
	ap = ao
	goto F
G:
	if 1073741823 < h {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
H:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto W
	}
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, at, bl)
	a = m.M
	if bm == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	au = Fn9494(m, L)
	a = m.M
	if au != 0 {
		f = au
		goto r
	}
	goto a
I:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
X:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	q = N
	aB = 2
	aC = b + 56
	l = O
	goto J
}
func Fn10311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, y, aZ, z, A, Q, B, R, C, S, D, T, a0, a1, U int32
	var a2, V, a3, W, n, X, a4, Y, a5, Z, o, a6, E, a7, F, p int32
	var aa, ab, q, ac, G, H, I, ad, J, ae, a8, af, a9, ag, K, ba int32
	var ah, bb, ai, g, bc, aj, ak, bd, be, bf, d, h, i, j, e, bg int32
	var bh, bi, al, am, an, r, L, bj, bk, bl, ao, ap, bm, bn, c, aq int32
	var ar, N, as, O, bo, f, at, bp, bq, au, av, aw, ax, ay, az, aA int32
	var P, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, s, aL, aM, aN int32
	var t, br, bs, bt, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU, aV int32
	var aW, l int32
	var aX, bu, bv int64
	_, _, _ = bc, bf, bt
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65972
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 7248
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+94797, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aW = m.G1
	Fn10200(m, aW+65629, 256, aW+1213)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 65972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+94797, b+32)
	a = m.M
	goto e
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto E
	}
	bg = m.G1
	bh = m.G6
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+45664)
	a = m.M
a:
	aE = m.G1
	Fn10200(m, aE+65629, 262, aE+1213)
	a = m.M
	k = 0
F:
	if j == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		l = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		l = k
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto d
k:
	F = 0
	switch l2 + -2 {
	case 0:
		G = F
		H = F
		goto r
	case 1:
		ab = F
		goto s
	case 2:
		goto G
	default:
		goto z
	}
l:
	a0 = m.G1
	a1 = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+65972)
	a = m.M
	if a1 < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != 0 {
		n = U
		goto H
	}
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < V {
		goto I
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	n = W
H:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		o = X
		goto J
	}
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Y {
		goto K
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	o = Z
J:
	if 1 < uint32(l2) {
		d = n
		h = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		d = n
		h = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if a7 == 0 {
		aN = E
		goto p
	}
	d = n
	h = o
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if G != 0 {
		K = G
		goto R
	}
	a8 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < af {
		goto S
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	K = ag
R:
	if H != 0 {
		d = K
		h = H
		goto b
	}
	ba = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ah {
		goto T
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	d = K
	h = ai
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	G = q
	H = ab
	goto r
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ab = p
	goto s
A:
	aj = g + 7675
	goto B
C:
	ak = 2
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[136])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[137])))
	if L != bj {
		goto X
	}
	ao = 24
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(r+ao)))
	if ap == 0 {
		goto t
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, am, -2147483646, 0)
	a = m.M
	c = bm
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto aa
	}
	as = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	O = as
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[138])))
	if f == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
ac:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[139])))
	au = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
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
	if au == 0 {
		goto a
	}
	k = au
	goto F
t:
	bn = m.Env.PyObject_VectorcallDict(m, r, am, int32(-2147483646), int32(0))
	a = m.M
	c = bn
	goto Z
X:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bk&8 == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ao = bl
	goto Y
ab:
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		aC = P
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB
ad:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, y, aZ, z, A, Q, B, R, C, S, D, T, a0, a1, U int32
	var a2, V, a3, W, n, X, a4, Y, a5, Z, o, a6, E, a7, F, p int32
	var aa, ab, q, ac, G, H, I, ad, J, ae, a8, af, a9, ag, K, ba int32
	var ah, bb, ai, g, bc, aj, ak, bd, be, bf, d, h, i, j, e, bg int32
	var bh, bi, al, am, an, r, L, bj, bk, bl, ao, ap, bm, bn, c, aq int32
	var ar, N, as, O, bo, f, at, bp, bq, au, av, aw, ax, ay, az, aA int32
	var P, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, s, aL, aM, aN int32
	var t, br, bs, bt, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU, aV int32
	var aW, l int32
	var aX, bu, bv int64
	_, _, _ = bc, bf, bt
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65972
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 7248
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+94797, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aW = m.G1
	Fn10200(m, aW+65755, 319, aW+1213)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 65972
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+94797, b+32)
	a = m.M
	goto e
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto E
	}
	bg = m.G1
	bh = m.G6
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+45664)
	a = m.M
a:
	aE = m.G1
	Fn10200(m, aE+65755, 325, aE+1213)
	a = m.M
	k = 0
F:
	if j == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		l = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		l = k
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto d
k:
	F = 0
	switch l2 + -2 {
	case 0:
		G = F
		H = F
		goto r
	case 1:
		ab = F
		goto s
	case 2:
		goto G
	default:
		goto z
	}
l:
	a0 = m.G1
	a1 = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+65972)
	a = m.M
	if a1 < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != 0 {
		n = U
		goto H
	}
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < V {
		goto I
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	n = W
H:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		o = X
		goto J
	}
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Y {
		goto K
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	o = Z
J:
	if 1 < uint32(l2) {
		d = n
		h = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		d = n
		h = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if a7 == 0 {
		aN = E
		goto p
	}
	d = n
	h = o
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if G != 0 {
		K = G
		goto R
	}
	a8 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < af {
		goto S
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	K = ag
R:
	if H != 0 {
		d = K
		h = H
		goto b
	}
	ba = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ah {
		goto T
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	d = K
	h = ai
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	G = q
	H = ab
	goto r
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ab = p
	goto s
A:
	aj = g + 7675
	goto B
C:
	ak = 2
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[136])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[137])))
	if L != bj {
		goto X
	}
	ao = 24
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(r+ao)))
	if ap == 0 {
		goto t
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, am, -2147483646, 0)
	a = m.M
	c = bm
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto aa
	}
	as = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	O = as
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[138])))
	if f == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
ac:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[139])))
	au = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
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
	if au == 0 {
		goto a
	}
	k = au
	goto F
t:
	bn = m.Env.PyObject_VectorcallDict(m, r, am, int32(-2147483646), int32(0))
	a = m.M
	c = bn
	goto Z
X:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bk&8 == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ao = bl
	goto Y
ab:
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		aC = P
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB
ad:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, y, aZ, z, A, Q, B, R, C, S, D, T, a0, a1, U int32
	var a2, V, a3, W, n, X, a4, Y, a5, Z, o, a6, E, a7, F, p int32
	var aa, ab, q, ac, G, H, I, ad, J, ae, a8, af, a9, ag, K, ba int32
	var ah, bb, ai, g, bc, aj, ak, bd, be, bf, d, h, i, j, e, bg int32
	var bh, bi, al, am, an, r, L, bj, bk, bl, ao, ap, bm, bn, c, aq int32
	var ar, N, as, O, bo, f, at, bp, bq, au, av, aw, ax, ay, az, aA int32
	var P, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, s, aL, aM, aN int32
	var t, br, bs, bt, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU, aV int32
	var aW, l int32
	var aX, bu, bv int64
	_, _, _ = bc, bf, bt
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 61410
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 7248
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+94797, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aW = m.G1
	Fn10200(m, aW+61293, 477, aW+1213)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 61410
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+94797, b+32)
	a = m.M
	goto e
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto E
	}
	bg = m.G1
	bh = m.G6
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+45664)
	a = m.M
a:
	aE = m.G1
	Fn10200(m, aE+61293, 483, aE+1213)
	a = m.M
	k = 0
F:
	if j == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		l = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		l = k
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto d
k:
	F = 0
	switch l2 + -2 {
	case 0:
		G = F
		H = F
		goto r
	case 1:
		ab = F
		goto s
	case 2:
		goto G
	default:
		goto z
	}
l:
	a0 = m.G1
	a1 = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+61410)
	a = m.M
	if a1 < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != 0 {
		n = U
		goto H
	}
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < V {
		goto I
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	n = W
H:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		o = X
		goto J
	}
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Y {
		goto K
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	o = Z
J:
	if 1 < uint32(l2) {
		d = n
		h = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		d = n
		h = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if a7 == 0 {
		aN = E
		goto p
	}
	d = n
	h = o
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if G != 0 {
		K = G
		goto R
	}
	a8 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < af {
		goto S
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	K = ag
R:
	if H != 0 {
		d = K
		h = H
		goto b
	}
	ba = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ah {
		goto T
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	d = K
	h = ai
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	G = q
	H = ab
	goto r
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ab = p
	goto s
A:
	aj = g + 7675
	goto B
C:
	ak = 2
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[136])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[137])))
	if L != bj {
		goto X
	}
	ao = 24
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(r+ao)))
	if ap == 0 {
		goto t
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, am, -2147483646, 0)
	a = m.M
	c = bm
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto aa
	}
	as = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	O = as
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[138])))
	if f == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
ac:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[140])))
	au = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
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
	if au == 0 {
		goto a
	}
	k = au
	goto F
t:
	bn = m.Env.PyObject_VectorcallDict(m, r, am, int32(-2147483646), int32(0))
	a = m.M
	c = bn
	goto Z
X:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bk&8 == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ao = bl
	goto Y
ab:
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		aC = P
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB
ad:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, y, aZ, z, A, Q, B, R, C, S, D, T, a0, a1, U int32
	var a2, V, a3, W, n, X, a4, Y, a5, Z, o, a6, E, a7, F, p int32
	var aa, ab, q, ac, G, H, I, ad, J, ae, a8, af, a9, ag, K, ba int32
	var ah, bb, ai, g, bc, aj, ak, bd, be, bf, d, h, i, j, e, bg int32
	var bh, bi, al, am, an, r, L, bj, bk, bl, ao, ap, bm, bn, c, aq int32
	var ar, N, as, O, bo, f, at, bp, bq, au, av, aw, ax, ay, az, aA int32
	var P, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, s, aL, aM, aN int32
	var t, br, bs, bt, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU, aV int32
	var aW, l int32
	var aX, bu, bv int64
	_, _, _ = bc, bf, bt
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11569
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 24961
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 7248
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+94797, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aW = m.G1
	Fn10200(m, aW+11463, 594, aW+1213)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11569
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 24961
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+94797, b+32)
	a = m.M
	goto e
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto E
	}
	bg = m.G1
	bh = m.G6
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+45664)
	a = m.M
a:
	aE = m.G1
	Fn10200(m, aE+11463, 600, aE+1213)
	a = m.M
	k = 0
F:
	if j == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		l = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		l = k
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto d
k:
	F = 0
	switch l2 + -2 {
	case 0:
		G = F
		H = F
		goto r
	case 1:
		ab = F
		goto s
	case 2:
		goto G
	default:
		goto z
	}
l:
	a0 = m.G1
	a1 = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+11569)
	a = m.M
	if a1 < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != 0 {
		n = U
		goto H
	}
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < V {
		goto I
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	n = W
H:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		o = X
		goto J
	}
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Y {
		goto K
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	o = Z
J:
	if 1 < uint32(l2) {
		d = n
		h = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		d = n
		h = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if a7 == 0 {
		aN = E
		goto p
	}
	d = n
	h = o
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if G != 0 {
		K = G
		goto R
	}
	a8 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < af {
		goto S
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	K = ag
R:
	if H != 0 {
		d = K
		h = H
		goto b
	}
	ba = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ah {
		goto T
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	d = K
	h = ai
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	G = q
	H = ab
	goto r
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ab = p
	goto s
A:
	aj = g + 7675
	goto B
C:
	ak = 2
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[136])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[137])))
	if L != bj {
		goto X
	}
	ao = 24
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(r+ao)))
	if ap == 0 {
		goto t
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, am, -2147483646, 0)
	a = m.M
	c = bm
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto aa
	}
	as = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	O = as
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[138])))
	if f == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
ac:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[141])))
	au = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), f)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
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
	if au == 0 {
		goto a
	}
	k = au
	goto F
t:
	bn = m.Env.PyObject_VectorcallDict(m, r, am, int32(-2147483646), int32(0))
	a = m.M
	c = bn
	goto Z
X:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bk&8 == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ao = bl
	goto Y
ab:
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		aC = P
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB
ad:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, a5, b, S, T, B, C, U, D, V, E, W, a6, a7, X, a8 int32
	var Y, a9, Z, F, aa, n, ab, G, ba, o, bb, bc, bd, p, ac, ad int32
	var q, ae, af, r, ag, H, I, J, ah, be, ai, bf, aj, K, s, ak int32
	var t, u, al, bg, bh, L, bi, i, am, f, bj, an, ao, ap, bk, bl int32
	var bm, v, aq, ar, w, as, at, au, av, bn, bo, bp, aw, d, bq, br int32
	var N, O, ax, ay, az, aA, g, j, aB, aC, aD, c, aE, aF, aG, aH int32
	var P, aI, Q, bs, e, aJ, bt, bu, x, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, R, aV, aW, aX, aY, h, y, aZ, a0, z, a1, a2 int32
	var A, a3, a4, k int32
	var bv, bw int64
	_, _, _ = bd, bj, bm
	l = 0
	a5 = m.G0
	b = a5 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == l {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 12537
	bj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	an = f + 7248
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 1 {
		goto C
	}
	ao = 3
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	if l2 < 1 {
		goto E
	}
	ap = f + 24961
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, f+94797, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	au = m.G1
	Fn10423(m, au+12513, 87, au+4088)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		k = h
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		k = h
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		k = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = h
	goto c
a:
	aY = m.G1
	Fn10423(m, aY+12513, 104, aY+4088)
	a = m.M
	h = 0
	goto h
k:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G21
	if bq == br {
		goto G
	}
	g = 0
	j = d
	aB = b + 84
	aC = -2147483648
H:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = Fn10418(m, j, aB, aC)
	a = m.M
	if g == aD {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		Q = P
		goto I
	}
	aI = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	Q = aI
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bs = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[146])))
	if e == 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
K:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[147])))
	x = m.Env.PyObject_VectorcallMethod(m, bu, b+80, int32(-2147483646), e)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if x == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		h = aS
		goto h
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	h = aU
	goto h
L:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto M
	}
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, av, bo)
	a = m.M
	if bp == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aw = Fn10425(m, L)
	a = m.M
	if aw == 0 {
		goto a
	}
	d = aw
	goto k
d:
	al = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[144])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[145])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bh, L, bi)
	a = m.M
	if i == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
	d = i
	goto k
m:
	switch l2 + -1 {
	case 0:
		H = 0
		I = l
		goto v
	case 1:
		af = l
		goto w
	case 2:
		goto N
	default:
		goto z
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	a6 = m.G1
	a7 = Fn10471(m, l3, l1+l2<<2, b+80, b+64, l2, B, a6+12537)
	a = m.M
	if a7 < 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X != 0 {
		F = X
		goto O
	}
	a8 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Y {
		goto P
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = Y + 1
P:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	F = Z
O:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa != 0 {
		G = aa
		goto Q
	}
	n = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	G = n
Q:
	if l2 != 0 {
		t = F
		u = G
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ba != 0 {
		t = F
		u = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 12537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, o+94797, b+32)
	a = m.M
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto n
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto o
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto p
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	if H != 0 {
		K = H
		goto W
	}
	be = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ai {
		goto X
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ai + 1
X:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	K = aj
W:
	if I != 0 {
		t = K
		u = I
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = K
	u = s
	goto d
w:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	H = r
	I = af
	goto v
N:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	af = q
	goto w
A:
	an = f + 7675
	goto B
C:
	ao = 1
	goto D
E:
	ap = f + 95378
	goto F
G:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
ac:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	g = O
	j = N
	aB = b + 80
	aC = 1
	goto H
J:
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		aW = R
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV
ad:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, D, bc, E, F, V, G, W, H, X, I, Y, J, bd, be int32
	var Z, bf, aa, bg, ab, K, ac, bh, ad, bi, ae, L, af, bj, ag, bk int32
	var ah, N, bl, o, bm, bn, bo, p, ai, aj, f, q, ak, al, r, am int32
	var an, ao, s, ap, O, P, Q, R, aq, bp, ar, bq, as, S, br, at int32
	var bs, au, T, bt, av, bu, aw, g, h, i, ax, t, U, ay, bv, az int32
	var aA, d, bw, j, bx, aB, aC, aD, by, bz, bA, u, aE, aF, v, aG int32
	var aH, w, aI, aJ, aK, bB, aL, aM, aN, aO, c, aP, aQ, aR, aS, bC int32
	var x, bD, bE, aT, bF, y, aU, aV, k, aW, aX, aY, aZ, a0, a1, e int32
	var z, a2, a3, A, a4, a5, B, a6, a7, C, a8, a9, l int32
	var ba, bG, bH, n int64
	_, _, _, _ = bo, bw, bx, bA
	bb = m.G0
	b = bb - 112
	m.G0 = b
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	D = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 44559
	bx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = j + 7248
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto B
	}
	aC = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto D
	}
	aD = j + 24961
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, j+94797, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aK = m.G1
	Fn10677(m, aK+44539, 610, aK+4210)
	a = m.M
	l = 0
c:
	m.G0 = b + 112
	return l
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		l = e
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		l = e
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	l = e
	goto c
r:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	e = a1
	goto a
l:
	aW = m.G1
	Fn10677(m, aW+44539, 610, aW+4210)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		e = 0
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	aZ = 0
	if aY != 0 {
		e = aZ
		goto a
	}
	a0 = k
	a1 = aZ
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
I:
	bC = m.G2
	x = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[153])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[154])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[155])))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[156])))
	y = Fn10803(m, bD, bC+5889, bE, c, aT, aT, bF)
	a = m.M
	if y == 0 {
		k = c
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		e = y
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV == 0 {
		a0 = c
		a1 = y
		goto r
	}
	e = y
	goto a
t:
	bB = *(*int32)(unsafe.Add(a, uint32(t)+152))
	aL = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if aL != 0 {
		c = aL
		goto s
	}
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		k = aM
		goto l
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	k = aO
	goto l
d:
	ax = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[151])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[152])))
	if ay < 1 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bv != 44 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[152]))) = aA
	d = *(*int32)(unsafe.Add(a, uint32(az+928212+aA<<2)+1336))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	bw = m.Env.PyObject_Init(m, d, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto s
m:
	f = 0
	switch l2 + -1 {
	case 0:
		O = f
		P = f
		Q = f
		goto u
	case 1:
		an = f
		ao = f
		goto v
	case 2:
		al = f
		goto w
	case 3:
		goto J
	default:
		goto y
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	J = 0
	bd = m.G1
	be = Fn10779(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bd+44559, J)
	a = m.M
	if be < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	bf = m.G11
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < aa {
		goto L
	}
	bg = m.G11
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa + 1
L:
	ab = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	K = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		L = ac
		goto M
	}
	bh = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ad {
		goto N
	}
	bi = m.G12
	*(*int32)(unsafe.Add(a, uint32(bi))) = ad + 1
N:
	ae = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		N = af
		goto O
	}
	bj = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ag {
		goto P
	}
	bk = m.G12
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag + 1
P:
	ah = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
O:
	if l2 != 0 {
		g = L
		h = K
		i = N
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bl != 0 {
		g = L
		h = K
		i = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 44559
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 95378
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, o+94797, b+32)
	a = m.M
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		S = P
		goto V
	}
	bp = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ar {
		goto W
	}
	bq = m.G11
	*(*int32)(unsafe.Add(a, uint32(bq))) = ar + 1
W:
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	S = as
V:
	if O != 0 {
		T = O
		goto X
	}
	br = m.G12
	at = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < at {
		goto Y
	}
	bs = m.G12
	*(*int32)(unsafe.Add(a, uint32(bs))) = at + 1
Y:
	au = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	T = au
X:
	if Q != 0 {
		g = T
		h = S
		i = Q
		goto d
	}
	bt = m.G12
	av = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < av {
		goto Z
	}
	bu = m.G12
	*(*int32)(unsafe.Add(a, uint32(bu))) = av + 1
Z:
	aw = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	g = T
	h = S
	i = aw
	goto d
v:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	O = ao
	P = s
	Q = an
	goto u
w:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	an = al
	ao = r
	goto v
J:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	al = q
	goto w
z:
	aB = j + 7675
	goto A
B:
	aC = 1
	goto C
D:
	aD = j + 95378
	goto E
}
func Fn11563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aX, b, aY, H, I, R, aZ, a0, l, B, a1, a2, a3, C, S int32
	var s, T, D, U, a4, V, W, t, a5, E, a6, a7, a8, X, Y, a9 int32
	var Z, aa, ab, ac, ad, ae, c, af, ag, ba, J, bb, u, ah, ai, bc int32
	var bd, be, aj, h, bf, ak, bg, al, bh, bi, i, F, am, bj, bk, K int32
	var L, an, ao, ap, aq, o, v, ar, as, bl, g, at, au, av, aw, p int32
	var d, ax, bm, bn, bo, ay, bp, bq, br, az, bs, bt, bu, w, aA, bv int32
	var bw, bx, by, q, x, bz, bA, N, O, aB, aC, aD, aE, aF, y, r int32
	var aG, j, aH, aI, aJ, aK, aL, aM, z, aN, aO, aP, aQ, P, aR, e int32
	var f, aS, k, n, aT, aU, G, aV, aW, A int32
	var bB int64
	_, _, _ = a3, a5, a8
	Q = 0
	aX = m.G0
	b = aX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	aY = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
	if l3 == Q {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 37834
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 95378
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, E+94797, b)
	a = m.M
b:
	ae = m.G1
	Fn11441(m, ae+37804, 60, ae+2497)
	a = m.M
	A = 0
e:
	m.G0 = b + 64
	return A
c:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		A = k
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aV {
		A = k
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aW
	if aW != 0 {
		A = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = k
	goto e
a:
	aS = m.G1
	Fn11441(m, aS+37804, e, aS+2497)
	a = m.M
	k = 0
	n = f
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = af + 1
z:
	ag = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[160])))
	J = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[161])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ba, J, bb)
	a = m.M
	if u == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		h = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ah + 1
	h = u
n:
	bf = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[162])))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if al == 0 {
		goto B
	}
	bh = m.T0[al].(func(*base.Module, int32, int32) int32)(m, h, ak)
	a = m.M
	i = bh
C:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto D
	}
	if 1073741823 < F {
		goto o
	}
	am = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G21
	if bj == bk {
		goto E
	}
	o = 0
	v = i
	ar = b + 60
	as = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	g = Fn11433(m, v, ar, as)
	a = m.M
	if o == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto p
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	p = 63
	if g == 0 {
		e = p
		f = c
		goto a
	}
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto d
	}
	ax = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[163])))
	bn = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[164])))
	bo = m.Env.PyDict_SetItem(m, d, bm, bn)
	a = m.M
	if bo < 0 {
		goto d
	}
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[165])))
	bq = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[166])))
	br = m.Env.PyDict_SetItem(m, d, bp, bq)
	a = m.M
	if br < 0 {
		goto d
	}
	az = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[167])))
	bt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[168])))
	bu = m.Env.PyDict_SetItem(m, d, bs, bt)
	a = m.M
	if bu < 0 {
		goto d
	}
	w = m.G1
	aA = 0
	bv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[169])))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[170])))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160])))
	by = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[171])))
	q = Fn11438(m, w+808208, aA, bv, c, bw, bx, by)
	a = m.M
	if q == aA {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = d
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
	if x == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bA = m.G21
	if bz == bA {
		goto G
	}
	aF = b + 60
	y = g
	r = 0
	aG = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	j = Fn11433(m, y, aF, aG)
	a = m.M
	if r == 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto h
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto r
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	if j == 0 {
		e = p
		f = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741824 <= z {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
	if z == 1073741823 {
		k = j
		n = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		k = j
		n = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = j
	n = c
	goto c
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+152))
	Z = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if Z != 0 {
		c = Z
		goto m
	}
	aa = 60
	ab = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ac {
		e = aa
		f = ab
		goto a
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac + 1
	e = aa
	f = ad
	goto a
I:
	if l == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	T = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[158])))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[159])))
	if U < 1 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if a4 != 12 {
		goto s
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[159]))) = W
	t = *(*int32)(unsafe.Add(a, uint32(V+933748+W<<2)+548))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	a5 = m.Env.PyObject_Init(m, t, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	c = t
	goto m
j:
	if l2 != 1 {
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	s = C
	goto i
k:
	aZ = m.G1
	a0 = Fn11549(m, l3, l1+l2<<2, b+56, b+52, l2, H, aZ+37834)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a0 < 0 {
		goto I
	}
	if l2 != 0 {
		s = l
		goto i
	}
	if l != 0 {
		s = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 37834
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 95378
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, B+94797, b+32)
	a = m.M
	goto b
x:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < R {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = R + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto k
A:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto t
	}
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, ai, bd)
	a = m.M
	if be != 0 {
		goto L
	}
	e = 63
	f = c
	goto a
t:
	aj = Fn11444(m, J)
	a = m.M
	if aj != 0 {
		h = aj
		goto n
	}
	e = 63
	f = c
	goto a
L:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
B:
	bi = m.Env.PyObject_GetAttr(m, h, ak)
	a = m.M
	i = bi
	goto C
D:
	P = 63
	if 1073741823 < F {
		e = P
		f = c
		goto a
	}
	aR = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		e = P
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = P
	f = c
	goto a
E:
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
N:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	o = L
	v = K
	ar = b + 56
	as = 2
	goto F
d:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if d == 0 {
		e = p
		f = c
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = p
		f = c
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = p
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
	f = c
	goto a
G:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
O:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
P:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aF = b + 56
	y = N
	r = O
	aG = 2
	goto H
}
func Fn11891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var f, g, aT, aU, aV, aW, ad, c, d, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, ag, a7, l, J, a8, ah, K, ai, aj int32
	var ak, al, n, am, L, N, O, a9, ba, P, an, bb, Q, bc, bd, be int32
	var ao, bf, bg, bh, bi, bj, ap, bk, bl, bm, aq, bn, ar, bo, t, R int32
	var u, bp, bq, br, S, as, bs, v, bt, at, bu, bv, bw, au, bx, by int32
	var bz, bA, bB, bC, bD, av, aw, o, ax, ay, bE, bF, h, az, e, aA int32
	var aB, aC, aD, p, w, bG, bH, bI, x, aE, aF, y, aG, aH, aI, q int32
	var bJ int64
	var bK, bL, i, j float64
	_, _ = aP, bI
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 10152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24961
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+94797, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn11778(m, aI+10143, 27, aI+2537)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 10152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, w+94797, b+32)
	a = m.M
	goto e
w:
	p = f + 2
	goto d
x:
	p = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G33
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G33
	if ae != aY {
		goto z
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.G12
	if base.F64_lt(bL, bK) == 0 {
		goto b
	}
	e = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		q = e
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = e
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = e
	goto g
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = H
	g = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		p = f
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto D
	}
	p = f + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn11892(m, l3, U, b+56, E, b+72, l2, r, aQ+10152, E)
	a = m.M
	if aR < E {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn11892(m, l3, U, b+56, B, b+72, l2, r, aL+10152, B)
	a = m.M
	if aM < B {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto x
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto C
	}
	goto h
k:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
i:
	bF = m.G11
	h = bF
	goto k
q:
	bE = m.G12
	if ay < 0 {
		h = bE
		goto k
	}
	goto i
l:
	if o == 0 {
		goto i
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn11778(m, aw+10143, 29, aw+2537)
	a = m.M
	e = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if av != 0 {
		e = av
		goto a
	}
	goto r
b:
	bD = m.G11
	e = bD
	goto a
y:
	a6 = m.G34
	if k != a6 {
		goto K
	}
	if d == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G34
	if ag != a7 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto M
	}
	n = int32(uint32(l) >> 3)
N:
	if n == 0 {
		goto i
	}
	if n == 1 {
		goto O
	}
	am = n<<2 + 8
	L = d + am
	N = n
	O = c + am
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		o = P
		goto l
	}
	an = -4
	if P == 0 {
		L = L + an
		N = N + -1
		O = O + an
		goto P
	}
	o = P
	goto l
z:
	a0 = m.G34
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G12
	if base.F64_lt(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	e = a2
	goto a
Q:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto R
	}
	a3 = m.G12
	if base.F64_lt(i, float64(0)) == 0 {
		goto b
	}
	e = a3
	goto a
R:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	if 1 < uint32(af) {
		goto b
	}
	a4 = m.G12
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = a4
	goto a
S:
	a5 = m.G12
	if af == 0 {
		e = a5
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
O:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bB - bC
	goto l
K:
	bh = m.G20
	if k != bh {
		goto T
	}
	if d == c {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G20
	if bi != bj {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ap != -1 {
		goto U
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto r
	}
U:
	bl = m.G11
	bm = m.G12
	if ap < 0 {
		goto V
	}
	aq = bl
W:
	e = aq
	goto a
L:
	bb = m.G33
	if ag != bb {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G12
	if base.F64_gt(j, base.F64_convert_i32_s(bc*(1-Q&3))) == 0 {
		goto b
	}
	e = bd
	goto a
M:
	a8 = m.G12
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		h = a8
		goto k
	}
	if uint32(K) < uint32(ai) {
		goto i
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto N
X:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto Y
	}
	be = m.G12
	if base.F64_gt(j, float64(0)) == 0 {
		goto b
	}
	e = be
	goto a
Y:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto Z
	}
	bf = m.G12
	if 1 < uint32(ao) {
		e = bf
		goto a
	}
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
Z:
	if ao == 0 {
		goto b
	}
	bg = m.G12
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bg
	goto a
T:
	bn = m.G35
	if k != bn {
		goto aa
	}
	if d == c {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G35
	if ar != bo {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ac
	}
	u = R
ad:
	if u != 0 {
		goto ae
	}
	bp = m.G12
	if t != 0 {
		goto b
	}
	e = bp
	goto a
V:
	aq = bm
	goto W
aa:
	bw = m.G36
	if k != bw {
		goto c
	}
	if d == c {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G36
	if au != bx {
		goto af
	}
	by = Fn11894(m, d, c)
	a = m.M
	e = by
	goto a
ab:
	bu = m.G36
	if ar != bu {
		goto c
	}
	bv = Fn11893(m, d, c)
	a = m.M
	e = bv
	goto a
ae:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bq - br
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bs = m.Env.Memcmp(m, d+as, c+as, u)
	a = m.M
	v = bs
s:
	bt = m.G12
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if at < 0 {
		e = bt
		goto a
	}
	goto b
ac:
	u = t
	goto ad
ag:
	at = v
	goto ah
af:
	bz = m.G35
	if au != bz {
		goto c
	}
	bA = Fn11895(m, d, c)
	a = m.M
	e = bA
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn11917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var f, g, aT, aU, aV, aW, ad, c, d, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, ag, a7, l, J, ah, K, ai, a8, aj int32
	var ak, al, n, am, L, N, O, a9, ba, P, an, bb, Q, bc, bd, be int32
	var ao, bf, bg, bh, bi, bj, ap, bk, bl, bm, aq, bn, ar, bo, t, R int32
	var u, bp, bq, br, S, as, bs, v, bt, at, bu, bv, bw, au, bx, by int32
	var bz, bA, bB, bC, bD, av, aw, o, ax, ay, bE, bF, h, az, e, aA int32
	var aB, aC, aD, p, w, bG, bH, bI, x, aE, aF, y, aG, aH, aI, q int32
	var bJ int64
	var bK, bL, i, j float64
	_, _ = aP, bI
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 10964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 24961
	aN = m.G10
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+94797, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn11778(m, aI+10955, 47, aI+2537)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 10964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 24961
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, w+94797, b+32)
	a = m.M
	goto e
w:
	p = f + 2
	goto d
x:
	p = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G33
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G33
	if ae != aY {
		goto z
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.G12
	if base.F64_gt(bL, bK) == 0 {
		goto b
	}
	e = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		q = e
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = e
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = e
	goto g
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = H
	g = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		p = f
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto D
	}
	p = f + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn11892(m, l3, U, b+56, E, b+72, l2, r, aQ+10964, E)
	a = m.M
	if aR < E {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn11892(m, l3, U, b+56, B, b+72, l2, r, aL+10964, B)
	a = m.M
	if aM < B {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto x
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto C
	}
	goto h
k:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
i:
	bF = m.G11
	h = bF
	goto k
q:
	bE = m.G12
	if 0 < ay {
		h = bE
		goto k
	}
	goto i
l:
	if o == 0 {
		goto i
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn11778(m, aw+10955, 49, aw+2537)
	a = m.M
	e = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if av != 0 {
		e = av
		goto a
	}
	goto r
b:
	bD = m.G11
	e = bD
	goto a
y:
	a6 = m.G34
	if k != a6 {
		goto K
	}
	if d == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G34
	if ag != a7 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto M
	}
	n = int32(uint32(l) >> 3)
N:
	if n == 0 {
		goto i
	}
	if n == 1 {
		goto O
	}
	am = n<<2 + 8
	L = d + am
	N = n
	O = c + am
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		o = P
		goto l
	}
	an = -4
	if P == 0 {
		L = L + an
		N = N + -1
		O = O + an
		goto P
	}
	o = P
	goto l
z:
	a0 = m.G34
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G12
	if base.F64_gt(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	e = a2
	goto a
Q:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto R
	}
	a3 = m.G12
	if base.F64_gt(i, float64(0)) == 0 {
		goto b
	}
	e = a3
	goto a
R:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	a4 = m.G12
	if 1 < uint32(af) {
		e = a4
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
S:
	if af == 0 {
		goto b
	}
	a5 = m.G12
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = a5
	goto a
O:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bB - bC
	goto l
K:
	bh = m.G20
	if k != bh {
		goto T
	}
	if d == c {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G20
	if bi != bj {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ap != -1 {
		goto U
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto r
	}
U:
	bl = m.G11
	bm = m.G12
	if 0 < ap {
		goto V
	}
	aq = bl
W:
	e = aq
	goto a
L:
	bb = m.G33
	if ag != bb {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G12
	if base.F64_lt(j, base.F64_convert_i32_s(bc*(1-Q&3))) == 0 {
		goto b
	}
	e = bd
	goto a
M:
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		goto i
	}
	a8 = m.G12
	if uint32(K) < uint32(ai) {
		h = a8
		goto k
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto N
X:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto Y
	}
	be = m.G12
	if base.F64_lt(j, float64(0)) == 0 {
		goto b
	}
	e = be
	goto a
Y:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto Z
	}
	if 1 < uint32(ao) {
		goto b
	}
	bf = m.G12
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		e = bf
		goto a
	}
	goto c
Z:
	bg = m.G12
	if ao == 0 {
		e = bg
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
T:
	bn = m.G35
	if k != bn {
		goto aa
	}
	if d == c {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G35
	if ar != bo {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ac
	}
	u = R
ad:
	if u != 0 {
		goto ae
	}
	bp = m.G12
	if t == 0 {
		goto b
	}
	e = bp
	goto a
V:
	aq = bm
	goto W
aa:
	bw = m.G36
	if k != bw {
		goto c
	}
	if d == c {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G36
	if au != bx {
		goto af
	}
	by = Fn11919(m, d, c)
	a = m.M
	e = by
	goto a
ab:
	bu = m.G36
	if ar != bu {
		goto c
	}
	bv = Fn11918(m, d, c)
	a = m.M
	e = bv
	goto a
ae:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bq - br
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bs = m.Env.Memcmp(m, d+as, c+as, u)
	a = m.M
	v = bs
s:
	bt = m.G12
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if 0 < at {
		e = bt
		goto a
	}
	goto b
ac:
	u = t
	goto ad
ag:
	at = v
	goto ah
af:
	bz = m.G35
	if au != bz {
		goto c
	}
	bA = Fn11920(m, d, c)
	a = m.M
	e = bA
	goto a
I:
	ax = 0 - o
	goto J
}
